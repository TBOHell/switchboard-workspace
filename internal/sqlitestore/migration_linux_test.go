package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFirstDDL(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("SQLite CLI required")
	}
	cmd := exec.Command("sqlite3", "-batch", "-bail", "-init", "/dev/null", ":memory:")
	cmd.Stdin = strings.NewReader("BEGIN;\n" + migrationOne + "COMMIT; PRAGMA integrity_check; SELECT count(*) FROM sqlite_schema WHERE sql IS NOT NULL;")
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ok\n4" {
		t.Fatal(string(out), err)
	}
}

func TestMigrationOne(t *testing.T) {
	if len(sql.Drivers()) == 0 {
		t.Skip("use scripts/verify-library-drivers.sh")
	}
	for _, name := range sql.Drivers() {
		if name != "sqlite" && name != "sqlite3" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			limits := Limits{Readers: 2, BusyTimeout: time.Second}
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "owner #1.db")
			s, err := Create(ctx, name, path, limits)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Verify(ctx); err != nil {
				t.Fatal(err)
			}
			if other, err := Create(ctx, name, path, limits); err == nil {
				other.Close()
				t.Fatal("replaced existing database")
			}
			if err := s.Write(ctx, func(c *sql.Conn) error {
				var before, after int64
				query := "SELECT applied_at_us FROM schema_migrations"
				if err := c.QueryRowContext(ctx, query).Scan(&before); err != nil {
					return err
				}
				if err := migrateOne(ctx, c); err != nil {
					return err
				}
				if err := c.QueryRowContext(ctx, query).Scan(&after); err != nil {
					return err
				}
				if before != after || before == 0 {
					return errors.New("migration reapplied")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = OpenExisting(ctx, name, path, limits)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			for _, stmt := range []string{"PRAGMA user_version=2", "UPDATE schema_migrations SET checksum=zeroblob(32)", "DROP INDEX asset_history", "CREATE TABLE extra(k INTEGER)", "DELETE FROM schema_migrations", "PRAGMA application_id=123"} {
				t.Run(stmt, func(t *testing.T) {
					testDir := t.TempDir()
					if err := os.Chmod(testDir, 0700); err != nil {
						t.Fatal(err)
					}
					file := filepath.Join(testDir, "changed.db")
					s, err := Create(ctx, name, file, limits)
					if err != nil {
						t.Fatal(err)
					}
					if err := s.Write(ctx, func(c *sql.Conn) error { _, err := c.ExecContext(ctx, stmt); return err }); err != nil {
						t.Fatal(err)
					}
					if err := s.Close(); err != nil {
						t.Fatal(err)
					}
					if pool, err := OpenExisting(ctx, name, file, limits); !errors.Is(err, ErrSchema) || pool != nil {
						t.Fatal(pool, err)
					}
				})
			}
		})
		t.Run(name+"/rollback", func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open(name, filepath.Join(t.TempDir(), "rollback.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			c, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			if err := configure(ctx, c, time.Second, false, initialize); err != nil {
				t.Fatal(err)
			}
			for _, extra := range []string{"INVALID STATEMENT", "CREATE TABLE unexpected(x INTEGER)"} {
				if err := runMigration(ctx, c, append(definitions(), extra)); err == nil {
					t.Fatal("fault accepted")
				}
				var objects, version int
				if err := c.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil || objects != 0 {
					t.Fatal(objects, err)
				}
				if err := c.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 0 {
					t.Fatal(version, err)
				}
			}
			if err := migrateOne(ctx, c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Abandon DDL and the migration record before COMMIT, without running
// deferred cleanup. The fixture is created exclusively in the test directory.
func TestInterruptedMigrationWriter(t *testing.T) {
	name := os.Getenv("SB_TEST_MIGRATION_WRITER")
	if name == "" {
		t.Skip("subprocess only")
	}
	f, err := os.OpenFile("interrupted.db", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	db, err := sql.Open(name, "interrupted.db")
	if err != nil {
		t.Fatal(err)
	}
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := configure(ctx, c, time.Second, false, initialize); err != nil {
		t.Fatal(err)
	}
	stmts := append([]string{"PRAGMA cache_size=1", "BEGIN IMMEDIATE"}, definitions()...)
	stmts = append(stmts, "INSERT INTO schema_migrations VALUES(1,zeroblob(32),1)", "PRAGMA user_version=1")
	for _, stmt := range stmts {
		if _, err := c.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	os.Exit(43)
}

func TestInterruptedMigration(t *testing.T) {
	if len(sql.Drivers()) == 0 {
		t.Skip("run scripts/verify-library-drivers.sh")
	}
	for _, name := range sql.Drivers() {
		if name != "sqlite3" && name != "sqlite" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(exe, "-test.run=^TestInterruptedMigrationWriter$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "SB_TEST_MIGRATION_WRITER="+name)
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 43 {
				t.Fatalf("child %v %s", err, output)
			}
			path := filepath.Join(dir, "interrupted.db")
			if st, err := os.Stat(path + "-wal"); err != nil || st.Size() <= 32 {
				t.Fatal("no uncommitted frames to recover", err)
			}
			if s, err := OpenExisting(context.Background(), name, path, Limits{1, time.Second}); !errors.Is(err, ErrSchema) || s != nil {
				t.Fatal("startup accepted incomplete database", err)
			}
			db, err := sql.Open(name, path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var version, objects int
			if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 0 {
				t.Fatal(version, err)
			}
			if err := db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil || objects != 0 {
				t.Fatal(objects, err)
			}
		})
	}
}

func TestConceptUpgrade(t *testing.T) {
	for _, driver := range sql.Drivers() {
		t.Run(driver, func(t *testing.T) {
			ctx := context.Background()
			base := t.TempDir()
			if err := os.Chmod(base, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(base, "trial.db")
			limits := Limits{Readers: 1, BusyTimeout: time.Second}
			s, err := Create(ctx, driver, path, limits)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Write(ctx, func(c *sql.Conn) error { return upgradeConcepts(ctx, c, append(conceptDDL()[:2], "INVALID")) }); err == nil {
				t.Fatal("partial migration accepted")
			}
			if err := s.Verify(ctx); err != nil {
				t.Fatal("failed rollback", err)
			}
			if err := s.UpgradeConcepts(ctx); err != nil {
				t.Fatal(err)
			}
			if err := s.UpgradeConcepts(ctx); !errors.Is(err, ErrSchema) {
				t.Fatal("unexpected repeat", err)
			}
			if err := s.Read(ctx, func(c *sql.Conn) error { return verifyVersion(ctx, c, 1) }); !errors.Is(err, ErrSchema) {
				t.Fatal("v1 accepted v2", err)
			}
			if err := s.Verify(ctx); err != nil {
				t.Fatal(err)
			}
			if err := s.Write(ctx, func(c *sql.Conn) error {
				_, err := c.ExecContext(ctx, "UPDATE schema_migrations SET checksum=zeroblob(32) WHERE migration_id=2")
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if !errors.Is(s.Verify(ctx), ErrSchema) {
				t.Fatal("accepted damaged migration")
			}
		})
	}
}
