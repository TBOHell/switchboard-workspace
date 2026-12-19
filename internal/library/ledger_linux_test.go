package library

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

func TestDurableRegistry(t *testing.T) {
	if len(sql.Drivers()) == 0 {
		t.Skip("run scripts/verify-library-drivers.sh")
	}
	for _, name := range sql.Drivers() {
		if name != "sqlite" && name != "sqlite3" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "registry.db")
			ctx := context.Background()
			limits := sqlitestore.Limits{Readers: 2, BusyTimeout: time.Second}
			pool, err := sqlitestore.Create(ctx, name, path, limits)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			stale, err := OpenDurable(ctx, pool)
			if err != nil {
				t.Fatal(err)
			}
			before := registrationHistory(t, &ledger{ctx, pool})
			if _, err := stale.Register("C", observed("stale", "new"), AssetID{}, 0); !errors.Is(err, ErrConflict) || !errors.Is(err, ErrReload) {
				t.Fatal(err)
			}
			prior, _ := before.Status("A", Location{"root", "a"})
			if !identity.Valid(prior.Revision.Asset) || prior.CheckedAt.Nanosecond()%1000 != 0 || prior.CheckedAt.Location() != time.UTC {
				t.Fatal("incorrect ID or time encoding")
			}
			if err := before.MarkMissing("B", prior, time.Now()); err != nil {
				t.Fatal(err)
			}
			missing, _ := before.Status("A", prior.Revision.Observation.Location)
			if err := before.ConfirmLocation("A", missing, observed("next", "one")); err != nil {
				t.Fatal(err)
			}
			loc := Location{"root", "next"}
			moved, _ := before.Status("A", loc)
			if _, err := before.RegisterCopy("A", observed("copy", "two"), CopySource{moved.Revision.Asset, 2, moved.Position}); err != nil {
				t.Fatal(err)
			}
			scope, err := before.SharedScope("B", loc)
			if err != nil {
				t.Fatal(err)
			}
			if err := before.ApplyShared("B", scope, observed("next", "latest"), func() error { return nil }); err != nil {
				t.Fatal(err)
			}
			if err := pool.Read(ctx, func(c *sql.Conn) error {
				var n int
				err := c.QueryRowContext(ctx, `SELECT count(*) FROM asset_registrations
 WHERE typeof(asset_id)='blob' AND length(asset_id)=16 AND length(event_id)=16 AND typeof(observed_at_us)='integer'`).Scan(&n)
				if n != 9 || err != nil {
					return errors.New("unexpected persisted representation")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			snap, err := pool.Snapshot(ctx, dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := pool.Close(); err != nil {
				t.Fatal(err)
			}
			for _, dbPath := range []string{path, restoreTrialSnapshot(t, dir, snap)} {
				reopened, err := sqlitestore.OpenExisting(ctx, name, dbPath, limits)
				if err != nil {
					t.Fatal(err)
				}
				defer reopened.Close()
				after, err := OpenDurable(ctx, reopened)
				if err != nil {
					t.Fatal(err)
				}
				assertRebuilt(t, before, after)
				if dbPath != path {
					if err := reopened.Write(ctx, func(c *sql.Conn) error {
						_, err := c.ExecContext(ctx, "UPDATE asset_registrations SET project_id='changed' WHERE position=1")
						return err
					}); err != nil {
						t.Fatal(err)
					}
					if r, err := OpenDurable(ctx, reopened); err == nil || r != nil {
						t.Fatal("published corrupt registry")
					}
				}
			}
		})
	}
}
