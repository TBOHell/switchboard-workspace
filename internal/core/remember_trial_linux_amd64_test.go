//go:build sqlite_trial

package core

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

func TestRememberConcepts(t *testing.T) {
	for _, driver := range sql.Drivers() {
		t.Run(driver, func(t *testing.T) {
			ctx := context.Background()
			base := t.TempDir()
			requireReferenceOK(t, os.Chmod(base, 0700))
			limits := sqlitestore.Limits{Readers: 1, BusyTimeout: time.Second}
			file := filepath.Join(base, "catalog.db")
			pool, err := sqlitestore.Create(ctx, driver, file, limits)
			requireReferenceOK(t, err)
			defer pool.Close()
			reg, err := library.OpenDurable(ctx, pool)
			requireReferenceOK(t, err)
			s, r, _, source := referenceFixture(t)
			r.Source.Declaration.RelativePath = "notes.md"
			const text = "PKE preserves source links"
			requireReferenceOK(t, os.WriteFile(source+".md", []byte(text), 0600))
			imp := trialIntake(t, s, r, base, reg)
			dir := filepath.Join(base, "projects")
			manifest := trialDestination(t, imp, dir)
			raw, err := os.ReadFile(manifest)
			requireReferenceOK(t, err)
			plan, _, err := imp.preview(ctx, library.AssetID{})
			requireReferenceOK(t, err)
			rev, err := imp.commit(ctx, plan, plan.digest(), false)
			requireReferenceOK(t, err)
			before, err := pool.Snapshot(ctx, base)
			requireReferenceOK(t, err)
			requireReferenceOK(t, pool.UpgradeConcepts(ctx))
			open := func() *OwnerRead {
				o, p, err := prepareRead(fmt.Sprintf("uid:%d", os.Getuid()), dir, r.ProjectID, fmt.Sprintf("%x", rev.Asset), imp.registry, &imp)
				requireReferenceOK(t, err)
				requireReferenceOK(t, o.Approve(ctx, p))
				return o
			}
			var reader conceptReader
			o := open()
			idx, err := reader.load(ctx, s, o)
			requireReferenceOK(t, err)
			a := memoryAction{owner: o, index: idx, decision: "remember"}
			_, err = a.run(ctx, s, pool)
			requireReferenceOK(t, err)
			if _, err = a.run(ctx, s, pool); err == nil {
				t.Fatal("saved twice")
			}
			a.decision = "inspect"
			saved, err := a.run(ctx, s, pool)
			requireReferenceOK(t, err)
			if len(saved.links) != 1 || saved.links[0].state != "proposed" {
				t.Fatal(saved)
			}
			a.set, a.link, a.decision = saved.id, saved.links[0], "accepted"
			_, err = a.run(ctx, s, pool)
			requireReferenceOK(t, err)
			a.decision = "rejected"
			if _, err = a.run(ctx, s, pool); err == nil {
				t.Fatal("stale prompt")
			}
			a.decision = "inspect"
			saved, err = a.run(ctx, s, pool)
			requireReferenceOK(t, err)
			a.link, a.decision = saved.links[0], "rejected"
			_, err = a.run(ctx, s, pool)
			requireReferenceOK(t, err)
			snapshot, err := pool.Snapshot(ctx, base)
			requireReferenceOK(t, err)
			size := func(path string) int64 { info, err := os.Stat(path); requireReferenceOK(t, err); return info.Size() }
			t.Logf("Catalog snapshot bytes before %d after %d", size(before), size(snapshot))
			o.Revoke()
			a.decision = "inspect"
			if _, err = a.run(ctx, s, pool); err == nil {
				t.Fatal("revoked read")
			}
			restored, err := sqlitestore.OpenExisting(ctx, driver, snapshot, limits)
			requireReferenceOK(t, err)
			defer restored.Close()
			imp.registry, err = library.OpenDurable(ctx, restored)
			requireReferenceOK(t, err)
			a.owner = open()
			got, err := a.run(ctx, s, restored)
			requireReferenceOK(t, err)
			if len(got.links) != 1 || got.links[0].state != "rejected" || got.links[0].ordinal != 2 {
				t.Fatal("lost correction history")
			}
			requireReferenceOK(t, os.WriteFile(plan.Destination, []byte("changed"), 0600))
			if _, err = a.run(ctx, s, restored); err == nil {
				t.Fatal("stale evidence")
			}
			requireReferenceOK(t, os.WriteFile(plan.Destination, []byte(text), 0600))
			requireReferenceOK(t, os.WriteFile(manifest, []byte("{}"), 0600))
			if _, err = a.run(ctx, s, restored); err == nil {
				t.Fatal("changed authority")
			}
			requireReferenceOK(t, os.WriteFile(manifest, raw, 0600))
			a.owner = open()
			requireReferenceOK(t, restored.Write(ctx, func(c *sql.Conn) error {
				_, err := c.ExecContext(ctx, "UPDATE concept_mentions SET label='forged'")
				return err
			}))
			if _, err = a.run(ctx, s, restored); err == nil {
				t.Fatal("accepted hostile label")
			}
		})
	}
}
