//go:build sqlite_trial && linux

package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

func trialCoordinator(t *testing.T, name, path string) (*sqlitestore.Store, error) {
	t.Helper()
	return sqlitestore.OpenFixture(context.Background(), name, path, sqlitestore.Limits{Readers: 2, BusyTimeout: 100 * time.Millisecond})
}

func initCoordinatorDB(t *testing.T, name string, stmts ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "existing.db")
	db, err := sql.Open(name, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSQLiteCoordinator(t *testing.T) {
	for _, name := range sql.Drivers() {
		if name != "sqlite" && name != "sqlite3" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			path := initCoordinatorDB(t, name, registrationDDL, "CREATE TABLE counter(n INTEGER NOT NULL) STRICT", "INSERT INTO counter VALUES(0)")
			pool, err := trialCoordinator(t, name, path)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			before := registrationHistory(t, &coordinatedLedger{ctx, pool})
			replay := func() {
				got, err := OpenCoordinatedTrial(ctx, pool)
				if err != nil {
					t.Fatal(err)
				}
				assertRebuilt(t, before, got)
			}
			replay()
			if err := pool.Read(ctx, func(c *sql.Conn) error {
				_, err := c.ExecContext(ctx, "UPDATE counter SET n=99")
				return err
			}); err == nil {
				t.Fatal("reader modified authoritative records")
			}

			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			var snapshot string
			// Retain a real read snapshot while the writer and another reader run.
			if err := pool.Read(ctx, func(c *sql.Conn) error {
				tx, err := c.BeginTx(ctx, nil)
				if err != nil {
					return err
				}
				defer tx.Rollback()
				var n int
				if err := tx.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
					return err
				}
				if n != 0 {
					return fmt.Errorf("initial value %d", n)
				}
				if err := exercisePool(ctx, pool); err != nil {
					return err
				}
				if err := tx.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
					return err
				}
				if n != 0 {
					return fmt.Errorf("reader lost snapshot: %d", n)
				}
				cp, err := pool.Checkpoint(ctx)
				if err != nil {
					return err
				}
				t.Logf("held reader checkpoint %+v", cp)
				if cp.Frames <= cp.Written {
					return fmt.Errorf("long reader did not hold WAL frames")
				}
				snapshot, err = pool.Snapshot(ctx, dir)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			cp, err := pool.Checkpoint(ctx)
			if err != nil || cp.Frames != cp.Written || cp.Busy != 0 {
				t.Fatal(cp, err)
			}
			t.Logf("released reader checkpoint %+v", cp)
			restored, err := trialCoordinator(t, name, restoreTrialSnapshot(t, dir, snapshot))
			if err != nil {
				t.Fatal(err)
			}
			defer restored.Close()
			restoredRegistry, err := OpenCoordinatedTrial(ctx, restored)
			if err != nil {
				t.Fatal(err)
			}
			assertRebuilt(t, before, restoredRegistry)
			if err := restored.Read(ctx, func(c *sql.Conn) error {
				var n int
				if err := c.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
					return err
				}
				if n != 48 {
					return fmt.Errorf("snapshot omitted WAL writes: %d", n)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			replay()
			if err := pool.Close(); err != nil {
				t.Fatal(err)
			}
			if err := pool.Read(ctx, func(*sql.Conn) error { return nil }); !errors.Is(err, sqlitestore.ErrClosed) {
				t.Fatal(err)
			}
			reopened, err := trialCoordinator(t, name, path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			after, err := OpenCoordinatedTrial(ctx, reopened)
			if err != nil {
				t.Fatal(err)
			}
			assertRebuilt(t, before, after)
		})
		t.Run(name+"/unsafe", func(t *testing.T) {
			missing := filepath.Join(t.TempDir(), "absent.db")
			for _, path := range []string{missing, initCoordinatorDB(t, name, "PRAGMA user_version=1"), initCoordinatorDB(t, name, "PRAGMA foreign_keys=OFF", "CREATE TABLE parent(id INTEGER PRIMARY KEY)", "CREATE TABLE child(id INTEGER REFERENCES parent)", "INSERT INTO child VALUES(1)")} {
				if s, err := trialCoordinator(t, name, path); err == nil {
					s.Close()
					t.Fatal("accepted missing, empty or invalid database")
				}
			}
			if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("missing database was created")
			}
		})
	}
}

func exercisePool(ctx context.Context, pool *sqlitestore.Store) error {
	const workers = 6
	const iterations = 16
	var wg sync.WaitGroup
	failures := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(write bool) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				var err error
				if write {
					err = pool.Write(ctx, func(c *sql.Conn) error {
						_, err := c.ExecContext(ctx, "UPDATE counter SET n=n+1")
						return err
					})
				} else {
					err = pool.Read(ctx, func(c *sql.Conn) error {
						var n int
						return c.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n)
					})
				}
				if err != nil {
					failures <- err
					return
				}
			}
		}(i%2 == 0)
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		return err
	}
	return pool.Read(ctx, func(c *sql.Conn) error {
		var n int
		if err := c.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
			return err
		}
		if n != workers*iterations/2 {
			return fmt.Errorf("lost updates: %d", n)
		}
		return nil
	})
}
