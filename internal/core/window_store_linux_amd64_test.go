//go:build rehearsal

package core

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// The bundled-document preview owns a separate private home. Never initialize
// over existing data, silently repair an incomplete install or use a live home.
func windowStore(t *testing.T, s Sessions, r TextReference, base string) (intake, string, *sqlitestore.Store) {
	t.Helper()
	dir := os.Getenv("SB_PREVIEW_HOME")
	if dir == "" {
		imp := trialIntake(t, s, r, base, new(library.Registry))
		projects := filepath.Join(base, "destinations")
		trialDestination(t, imp, projects)
		return imp, projects, nil
	}
	lab := filepath.Base(dir) == "switchboard-concepts-lab"
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || (!lab && filepath.Base(dir) != "switchboard-bundled-preview") || len(sql.Drivers()) != 1 {
		t.Fatal("invalid preview configuration")
	}
	initErr := os.Mkdir(dir, 0700)
	if initErr != nil && !os.IsExist(initErr) {
		t.Fatal(initErr)
	}
	root, err := staging.OpenManagedRoot(dir)
	requireReferenceOK(t, err)
	t.Cleanup(func() { root.Close() })
	requireReferenceOK(t, syscall.Flock(int(root.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
	dbPath := filepath.Join(dir, "catalog.db")
	projects := filepath.Join(dir, "projects")
	limits := sqlitestore.Limits{Readers: 2, BusyTimeout: time.Second}
	ctx := context.Background()
	open := sqlitestore.OpenExisting
	if initErr == nil {
		open = sqlitestore.Create
	}
	pool, err := open(ctx, sql.Drivers()[0], dbPath, limits)
	requireReferenceOK(t, err)
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	var memory *sqlitestore.Store
	if lab {
		if initErr == nil {
			requireReferenceOK(t, pool.UpgradeConcepts(ctx))
		}
		memory = pool
	}
	reg, err := library.OpenDurable(ctx, pool)
	requireReferenceOK(t, err)
	if initErr == nil {
		imp := trialIntake(t, s, r, dir, reg)
		trialDestination(t, imp, projects)
		return imp, projects, memory
	}
	private := filepath.Join(dir, "private")
	requireReferenceOK(t, checkPrivateDir(private))
	j, err := journal.Open(filepath.Join(private, "import.jsonl"))
	requireReferenceOK(t, err)
	imp := intake{sessions: s, registry: reg, log: j, source: r, target: projectrecords.Root{ID: "managed", Path: filepath.Join(dir, "Library")}}
	imp.authorize = func(context.Context, TextReference, projectrecords.Root) (map[library.Location]library.Presence, error) {
		return nil, nil
	}
	return imp, projects, memory
}
