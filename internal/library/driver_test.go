package library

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

// Run in a disposable module copy with one candidate driver blank-imported.
// The main module intentionally depends on neither driver during evaluation.
func TestSQLiteDriverTrial(t *testing.T) {
	found := false
	for _, name := range sql.Drivers() {
		if name != "sqlite3" && name != "sqlite" {
			continue
		}
		found = true
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			db, err := sql.Open(name, filepath.Join(t.TempDir(), "trial.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			writer, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			for _, stmt := range []string{"PRAGMA journal_mode=WAL", "PRAGMA synchronous=FULL", "PRAGMA foreign_keys=ON", registrationDDL, "CREATE VIRTUAL TABLE trial_docs USING fts5(body)", "INSERT INTO trial_docs VALUES('switchboard notes')"} {
				if _, err := writer.ExecContext(ctx, stmt); err != nil {
					t.Fatal(err)
				}
			}
			var hits int
			if err := writer.QueryRowContext(ctx, "SELECT count(*) FROM trial_docs WHERE trial_docs MATCH ?", "notes").Scan(&hits); err != nil || hits != 1 {
				t.Fatal(hits, err)
			}
			open := func() *Registry {
				t.Helper()
				r, err := OpenSQLiteTrial(ctx, writer)
				if err != nil {
					t.Fatal(err)
				}
				return r
			}
			var version string
			if err := writer.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version); err != nil {
				t.Fatal(err)
			}
			t.Log("SQLite", version)
			stale := open()
			reader, err := db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			trialExec(t, reader, "BEGIN")
			checkCount(t, reader, 0)
			before := registrationHistory(t, &sqliteStore{ctx, writer})
			assertRebuilt(t, before, open())
			if _, err := stale.Register("B", observed("c", "three"), AssetID{}, 0); !errors.Is(err, ErrConflict) {
				t.Fatal(err)
			}
			assertRebuilt(t, before, open())
			checkCount(t, reader, 0)
			trialExec(t, reader, "COMMIT")
			checkCount(t, reader, 5)
			checkTrialContention(t, writer, reader)
			checkTrialBackup(t, name, writer, before)
			prior, _ := before.Status("A", Location{"root", "a"})
			if err := before.MarkMissing("A", prior, time.Now()); err != nil {
				t.Fatal(err)
			}
			missing, _ := open().Status("B", prior.Revision.Observation.Location)
			if err := before.ConfirmLocation("B", missing, observed("moved", "one")); err != nil {
				t.Fatal(err)
			}
			moved, _ := before.Status("B", Location{"root", "moved"})
			if _, err := before.RegisterCopy("B", observed("duplicate", "two"), CopySource{moved.Revision.Asset, 2, moved.Position}); err != nil {
				t.Fatal(err)
			}
			assertRebuilt(t, before, open())
			checkTrialBackup(t, name, writer, before)
			checkTrialRecovery(t, name)
			if _, err := writer.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
				t.Fatal(err)
			}
			if _, err := OpenSQLiteTrial(ctx, writer); err == nil {
				t.Fatal("accepted disabled foreign keys")
			}
		})
	}
	if !found {
		t.Skip("no SQLite trial driver linked")
	}
}

func trialExec(t *testing.T, c *sql.Conn, stmt string, args ...any) {
	t.Helper()
	if _, err := c.ExecContext(context.Background(), stmt, args...); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

func checkCount(t *testing.T, c *sql.Conn, want int) {
	t.Helper()
	var n int
	if err := c.QueryRowContext(context.Background(), "SELECT count(*) FROM library_registrations_v1").Scan(&n); err != nil || n != want {
		t.Fatalf("count=%d want %d: %v", n, want, err)
	}
}

func checkTrialContention(t *testing.T, writer, other *sql.Conn) {
	trialExec(t, other, "PRAGMA busy_timeout=50")
	trialExec(t, writer, "BEGIN IMMEDIATE")
	start := time.Now()
	_, err := other.ExecContext(context.Background(), "BEGIN IMMEDIATE")
	elapsed := time.Since(start)
	trialExec(t, writer, "ROLLBACK")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "locked") || elapsed < 40*time.Millisecond || elapsed > 2*time.Second {
		t.Fatalf("busy timeout after %v: %v", elapsed, err)
	}
	trialExec(t, other, "BEGIN IMMEDIATE")
	trialExec(t, other, "ROLLBACK")

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	var total int64
	err = other.QueryRowContext(ctx, `WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<100000000) SELECT sum(x) FROM n`).Scan(&total)
	if err == nil || !errors.Is(ctx.Err(), context.DeadlineExceeded) || time.Since(start) > 3*time.Second {
		t.Fatalf("query cancellation: %v", err)
	}
	checkCount(t, other, 5)
}

func checkTrialBackup(t *testing.T, name string, writer *sql.Conn, before *Registry) {
	dir := t.TempDir()
	snapshot := filepath.Join(dir, "snapshot.db")
	trialExec(t, writer, "VACUUM INTO ?", snapshot)
	db, err := sql.Open(name, restoreTrialSnapshot(t, dir, snapshot))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var result string
	if err := c.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil || result != "ok" {
		t.Fatal(result, err)
	}
	assertRebuilt(t, before, openTestRegistry(t, &sqliteStore{ctx, c}))
}

// Exit without closing SQLite. The committed WAL must survive while the
// in-flight removal must disappear. Only create a new, private fixture.
func TestTrialCrashWriter(t *testing.T) {
	name := os.Getenv("SB_TRIAL_CRASH_WRITER")
	if name == "" {
		t.Skip("subprocess only")
	}
	f, err := os.OpenFile("crash.db", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open(name, "crash.db")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"PRAGMA journal_mode=WAL", "PRAGMA synchronous=FULL", "PRAGMA wal_autocheckpoint=0", registrationDDL} {
		trialExec(t, c, stmt)
	}
	registrationHistory(t, &sqliteStore{ctx, c})
	trialExec(t, c, "BEGIN IMMEDIATE")
	trialExec(t, c, "DELETE FROM library_registrations_v1")
	checkCount(t, c, 0)
	os.Exit(42)
}

func checkTrialRecovery(t *testing.T, name string) {
	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestTrialCrashWriter$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SB_TRIAL_CRASH_WRITER="+name)
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 42 {
		t.Fatalf("crash writer: %v %s", err, output)
	}
	path := filepath.Join(dir, "crash.db")
	if info, err := os.Stat(path + "-wal"); err != nil || info.Size() == 0 {
		t.Fatal("missing WAL", err)
	}
	db, err := sql.Open(name, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	checkCount(t, c, 5)
	r := openTestRegistry(t, &sqliteStore{ctx, c})
	loc := Location{"root", "a"}
	a, ok := r.Current("A", loc)
	b, shared := r.Current("B", loc)
	if !ok || !shared || a != b || a.Sequence != 3 {
		t.Fatal("lost shared revision after restart")
	}
	var busy, log, done int
	if err := c.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &log, &done); err != nil || busy != 0 || log != 0 || done != 0 {
		t.Fatal(busy, log, done, err)
	}
	assertRebuilt(t, r, openTestRegistry(t, &sqliteStore{ctx, c}))
}
