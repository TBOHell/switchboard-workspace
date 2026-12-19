//go:build sqlite_trial

package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

// Exit in the writer process without closing the pool or running cleanup.
// A successful return from commit is a failure in both interruption cases.
func TestInterruptedImportWriter(t *testing.T) {
	mode := os.Getenv("SB_TRIAL_IMPORT_STOP")
	if mode != "staged" && mode != "published" {
		t.Skip("child process only")
	}
	base := filepath.Join(os.Getenv("SB_TRIAL_IMPORT_PARENT"), "writer")
	requireReferenceOK(t, os.Mkdir(base, 0700))
	ctx := context.Background()
	s, r, _, _ := referenceFixture(t)
	r.Root.Path = filepath.Join(base, "input")
	r.Source.Declaration.RelativePath = "notes.md"
	requireReferenceOK(t, os.Mkdir(r.Root.Path, 0700))
	requireReferenceOK(t, os.WriteFile(filepath.Join(r.Root.Path, "notes.md"), []byte("original"), 0600))
	pool, err := sqlitestore.Create(ctx, sql.Drivers()[0], filepath.Join(base, "catalog.db"), sqlitestore.Limits{Readers: 1, BusyTimeout: time.Second})
	requireReferenceOK(t, err)
	reg, err := library.OpenDurable(ctx, pool)
	requireReferenceOK(t, err)
	imp := trialIntake(t, s, r, base, reg)
	p, _, err := imp.preview(ctx, library.AssetID{})
	requireReferenceOK(t, err)
	raw, err := json.Marshal(p)
	requireReferenceOK(t, err)
	requireReferenceOK(t, os.WriteFile(filepath.Join(base, "plan.json"), raw, 0600))
	stop := p.Destination
	if mode == "staged" {
		stop = filepath.Join(imp.target.Path, ".pending-"+filepath.Base(filepath.Dir(stop)), "notes.md")
	}
	imp.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
		if _, err := os.Stat(stop); err == nil {
			os.Exit(47)
		}
		return nil, nil
	}
	_, err = imp.commit(ctx, p, p.digest(), false)
	t.Fatalf("missed interruption point: %v", err)
}

func TestInterruptedImport(t *testing.T) {
	if len(sql.Drivers()) != 1 {
		t.Fatal("run with exactly one trial driver")
	}
	for _, mode := range []string{"staged", "published"} {
		t.Run(mode, func(t *testing.T) {
			parent := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			exe, err := os.Executable()
			requireReferenceOK(t, err)
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestInterruptedImportWriter$")
			cmd.Env = append(os.Environ(), "SB_TRIAL_IMPORT_STOP="+mode, "SB_TRIAL_IMPORT_PARENT="+parent, "TMPDIR="+parent, "GOTMPDIR="+parent)
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 47 {
				t.Fatalf("unexpected writer exit %v: %s", err, output)
			}
			base := filepath.Join(parent, "writer")
			raw, err := os.ReadFile(filepath.Join(base, "plan.json"))
			requireReferenceOK(t, err)
			var p importPlan
			requireReferenceOK(t, json.Unmarshal(raw, &p))
			pool, err := sqlitestore.OpenExisting(ctx, sql.Drivers()[0], filepath.Join(base, "catalog.db"), sqlitestore.Limits{Readers: 1, BusyTimeout: time.Second})
			requireReferenceOK(t, err)
			defer pool.Close()
			reg, err := library.OpenDurable(ctx, pool)
			requireReferenceOK(t, err)
			s, r, _, _ := referenceFixture(t)
			r.Root.Path = filepath.Join(base, "input")
			r.Source.Declaration.RelativePath = "notes.md"
			logPath := filepath.Join(base, "private", "import.jsonl")
			j, err := journal.Open(logPath)
			requireReferenceOK(t, err)
			imp := intake{sessions: s, source: r, target: projectrecords.Root{ID: "managed", Path: filepath.Join(base, "Library")}, log: j, registry: reg,
				authorize: func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
					return nil, nil
				}}
			before, err := os.ReadFile(logPath)
			requireReferenceOK(t, err)
			want := "staged"
			if mode == "published" {
				want = "published without registration"
			}
			if state, err := imp.reviewImport(ctx, p.Asset); err != nil || state != want {
				t.Fatal(state, err)
			}
			if _, err := imp.commit(ctx, p, p.digest(), false); !errors.Is(err, errImportReview) {
				t.Fatal("unexpected retry", err)
			}
			if _, ok := reg.Current(p.Project, p.Location); ok {
				t.Fatal("published incomplete asset")
			}
			after, err := os.ReadFile(logPath)
			if err != nil || string(before) != string(after) {
				t.Fatal("journal altered")
			}
			body, err := os.ReadFile(p.Source)
			if err != nil || string(body) != "original" {
				t.Fatal("original altered")
			}
		})
	}
}
