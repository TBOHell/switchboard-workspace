package library

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/backup"
	"github.com/TBOHell/switchboard-workspace/internal/journal"
)

// Test-only SQLite exercise. Each invocation opens a fresh connection.
// This is neither a production driver nor a persisted product schema.
type sqliteDrill string

func (db sqliteDrill) run(sql string) (string, error) {
	cmd := exec.Command("sqlite3", "-batch", "-bail", "-init", "/dev/null", string(db))
	cmd.Stdin = strings.NewReader("PRAGMA foreign_keys=ON; PRAGMA synchronous=FULL;\n" + sql + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("sqlite drill: %w: %s", err, out)
	}
	return strings.TrimSpace(string(out)), nil
}
func (db sqliteDrill) Append(e Registration) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	// Only generated integers, hex and digest literals enter the CLI.
	query := strings.NewReplacer("?1", fmt.Sprint(e.Position), "?2", fmt.Sprintf("x'%x'", data), "?3", "'"+journal.Digest(data)+"'").Replace(appendSQL)
	out, err := db.run(query + " SELECT changes();")
	if err != nil {
		return err
	}
	if out != "1" {
		return ErrConflict
	}
	return nil
}
func (db sqliteDrill) Replay(apply func(Registration) error) error {
	out, err := db.run(strings.Replace(replaySQL, "payload", "hex(payload)", 1))
	if err != nil || out == "" {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		var pos uint64
		var data, digest string
		if _, err := fmt.Sscanf(strings.ReplaceAll(line, "|", " "), "%d %s %s", &pos, &data, &digest); err != nil {
			return err
		}
		raw, err := hex.DecodeString(data)
		if err != nil {
			return err
		}
		if err := decodeRegistration(pos, raw, digest, apply); err != nil {
			return err
		}
	}
	return nil
}

func TestSQLiteRegistrationRecovery(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI required for storage drill")
	}
	dir := t.TempDir()
	db := sqliteDrill(filepath.Join(dir, "registry.db"))
	out, err := db.run("PRAGMA journal_mode=WAL;" + registrationDDL)
	if err != nil || out != "wal" {
		t.Fatal(out, err)
	}
	stale := openTestRegistry(t, db)
	before := registrationHistory(t, db)
	if _, err := stale.Register("B", observed("c", "three"), AssetID{}, 0); !errors.Is(err, ErrReload) {
		t.Fatal(err)
	}
	// Disconnect with a valid insert still uncommitted.
	if _, err := db.run("BEGIN IMMEDIATE; INSERT INTO library_registrations_v1 SELECT 6,payload,digest FROM library_registrations_v1 WHERE position=5;"); err != nil {
		t.Fatal(err)
	}
	assertRebuilt(t, before, openTestRegistry(t, db))
	snapshot := filepath.Join(dir, "snapshot.db")
	if _, err := db.run(fmt.Sprintf("VACUUM INTO '%s';", strings.ReplaceAll(snapshot, "'", "''"))); err != nil {
		t.Fatal(err)
	}
	copyDB := sqliteDrill(restoreTrialSnapshot(t, dir, snapshot))
	if out, err := copyDB.run("PRAGMA integrity_check; PRAGMA foreign_key_check;"); err != nil || out != "ok" {
		t.Fatal(out, err)
	}
	assertRebuilt(t, before, openTestRegistry(t, copyDB))
	if _, err := copyDB.run("UPDATE library_registrations_v1 SET payload=x'00' WHERE position=2;"); err != nil {
		t.Fatal(err)
	}
	if r, err := OpenRegistry(copyDB); err == nil || r != nil {
		t.Fatal("accepted corruption")
	}
}

func restoreTrialSnapshot(t *testing.T, dir, snapshot string) string {
	t.Helper()
	bundle := filepath.Join(dir, "backup.tar.gz")
	if err := backup.Create(bundle, []backup.Input{{SourcePath: snapshot, ArchivePath: "registry.db"}}); err != nil {
		t.Fatal(err)
	}
	restored := filepath.Join(dir, "restored")
	if _, err := backup.Restore(bundle, restored); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(restored, "registry.db")
}
