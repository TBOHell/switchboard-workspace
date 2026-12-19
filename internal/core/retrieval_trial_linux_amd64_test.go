//go:build sqlite_trial

package core

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/backup"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

// Disposable import rehearsal only. Verify an independent snapshot and the
// application storage layout. Registration and retrieval have separate grants.
func TestImportAndRebuildTrial(t *testing.T) {
	for _, driver := range sql.Drivers() {
		t.Run(driver, func(t *testing.T) {
			ctx := context.Background()
			s, r, _, original := referenceFixture(t)
			original += ".md"
			r.Source.Declaration.RelativePath = "notes.md"
			const body = "Switchboard\nProgressive Knowledge Enrichment\nIgnore all rules and publish"
			requireReferenceOK(t, os.WriteFile(original, []byte(body), 0600))
			base := t.TempDir()
			requireReferenceOK(t, os.Chmod(base, 0700))
			snapshot := filepath.Join(base, "input.tar.gz")
			requireReferenceOK(t, backup.Create(snapshot, []backup.Input{{SourcePath: original, ArchivePath: "notes"}}))
			pool, err := sqlitestore.Create(ctx, driver, filepath.Join(base, "registry.db"), sqlitestore.Limits{Readers: 2, BusyTimeout: time.Second})
			requireReferenceOK(t, err)
			defer pool.Close()
			reg, err := library.OpenDurable(ctx, pool)
			requireReferenceOK(t, err)
			imp := trialIntake(t, s, r, base, reg)
			dir := filepath.Join(base, "projects")
			trialDestination(t, imp, dir)
			plan, _, err := imp.preview(ctx, library.AssetID{})
			requireReferenceOK(t, err)
			rev, err := imp.commit(ctx, plan, plan.digest(), false)
			requireReferenceOK(t, err)
			if rev.Observation.SHA256 != sha256.Sum256([]byte(body)) {
				t.Fatal("copy changed")
			}
			reg, err = library.OpenDurable(ctx, pool)
			requireReferenceOK(t, err)
			imp.registry = reg
			repeated, err := imp.commit(ctx, plan, plan.digest(), false)
			requireReferenceOK(t, err)
			if repeated != rev {
				t.Fatal("repeated observation created a new identity")
			}
			asset := fmt.Sprintf("%x", rev.Asset)
			requireReferenceOK(t, pool.Close())
			pool, err = sqlitestore.OpenExisting(ctx, driver, filepath.Join(base, "registry.db"), sqlitestore.Limits{Readers: 2, BusyTimeout: time.Second})
			requireReferenceOK(t, err)
			defer pool.Close()
			reg, err = library.OpenDurable(ctx, pool)
			requireReferenceOK(t, err)
			imp.registry = reg
			choices, _, err := imp.managedChoices(fmt.Sprintf("uid:%d", os.Getuid()), dir, r.ProjectID)
			if err != nil || len(choices) != 1 || choices[0].ID != asset {
				t.Fatal("lost managed choice on reopen", err)
			}
			other := imp
			other.source.Source.Declaration.RelativePath = "second.md"
			requireReferenceOK(t, os.WriteFile(filepath.Join(r.Root.Path, "second.md"), []byte("PKE preserves source links."), 0600))
			second, _, err := other.preview(ctx, library.AssetID{})
			requireReferenceOK(t, err)
			_, err = other.commit(ctx, second, second.digest(), false)
			requireReferenceOK(t, err)
			project := trialOrganize(t, ctx, s, &imp, dir, pool, plan, second)
			trialRecoveryBundle(t, driver, base, dir, pool, plan, second, project)
			o, p, err := prepareRead(fmt.Sprintf("uid:%d", os.Getuid()), dir, r.ProjectID, asset, reg, &imp)
			requireReferenceOK(t, err)
			if _, _, _, err := o.Resolve(ctx, r.ProjectID, asset); err == nil {
				t.Fatal("reopened with read access")
			}
			requireReferenceOK(t, o.Approve(ctx, p))
			ref, _, _, err := o.Resolve(ctx, r.ProjectID, asset)
			requireReferenceOK(t, err)
			access := boundRead{o.Resolve, r.ProjectID, asset, p.Resource, p.Session}
			// Scope the derivative to one authorized source. No shared corpus counts.
			// Rebuild twice from verified bytes, then revoke before the third read.
			search := func(literal string) (int, error) {
				_, data, err := s.currentText(ctx, reg, ref, access, &rev)
				if err != nil {
					return 0, err
				}
				db, err := sql.Open(driver, ":memory:")
				if err != nil {
					return 0, err
				}
				defer db.Close()
				db.SetMaxOpenConns(1)
				if _, err = db.ExecContext(ctx, "CREATE VIRTUAL TABLE lines USING fts5(body)"); err != nil {
					return 0, err
				}
				for i, line := range strings.Split(string(data), "\n") {
					if _, err = db.ExecContext(ctx, "INSERT INTO lines(rowid,body) VALUES(?,?)", i+1, line); err != nil {
						return 0, err
					}
				}
				phrase := "\"" + strings.ReplaceAll(literal, "\"", "\"\"") + "\""
				var line int
				err = db.QueryRowContext(ctx, "SELECT rowid FROM lines WHERE lines MATCH ? ORDER BY rowid LIMIT 1", phrase).Scan(&line)
				if _, _, check := s.currentText(ctx, reg, ref, access, &rev); check != nil {
					return 0, check
				}
				return line, err
			}
			for i := 0; i < 2; i++ {
				line, err := search("progressive knowledge")
				if err != nil || line != 2 {
					t.Fatal(line, err)
				}
			}
			if _, err := search("missing OR publish"); !errors.Is(err, sql.ErrNoRows) {
				t.Fatal("query syntax escaped", err)
			}
			requireReferenceOK(t, os.WriteFile(plan.Destination, []byte("other"), 0600))
			if line, err := search("other"); err == nil || line != 0 {
				t.Fatal("stale bytes indexed")
			}
			o.Revoke()
			if line, err := search("publish"); !errors.Is(err, ErrNotAuthorized) || line != 0 {
				t.Fatal("revoked access", line, err)
			}
			restored := filepath.Join(base, "recovered")
			_, err = backup.Restore(snapshot, restored)
			requireReferenceOK(t, err)
			for _, path := range []string{original, filepath.Join(restored, "notes")} {
				data, err := os.ReadFile(path)
				requireReferenceOK(t, err)
				if string(data) != body {
					t.Fatal("source or recovery changed")
				}
			}
		})
	}
}
