//go:build linux

package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

func openTestRunStore(t *testing.T) (*FileRunStore, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "runs")
	s, err := OpenFileRunStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestFileRunStoreRoundTrip(t *testing.T) {
	s, dir := openTestRunStore(t)
	at := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	lb := &staging.LaunchBase{Session: "session-1", Project: "project-1", Bytes: 2}
	want := StoredRun{RunID: "00000000000000b2", SessionID: "session-1", State: RunRunning,
		FolderID: "00112233445566ff", Work: "/work", LaunchBase: lb, StartedAt: at}
	if err := s.Put(want); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(StoredRun{RunID: "00000000000000a1", State: RunPreparing, StartedAt: at}); err != nil {
		t.Fatal(err)
	}
	// Replacing a record keeps one file per run.
	want.State = RunEnded
	if err := s.Put(want); err != nil {
		t.Fatal(err)
	}
	// Temporaries and stray names are not records.
	if err := os.WriteFile(filepath.Join(dir, ".00000000000000c3.json.tmp"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	want.Schema = storedRunSchema
	if len(got) != 2 || got[0].RunID != "00000000000000a1" || !reflect.DeepEqual(got[1], want) {
		t.Fatalf("list: %#v", got)
	}
	info, err := os.Stat(filepath.Join(dir, want.RunID+".json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("record must be 0600: %v %v", info, err)
	}
}

func TestFileRunStoreRefuses(t *testing.T) {
	t.Run("relative path", func(t *testing.T) {
		if _, err := OpenFileRunStore("runs"); err == nil {
			t.Fatal("want refusal")
		}
	})
	t.Run("symlinked folder", func(t *testing.T) {
		base := t.TempDir()
		real := filepath.Join(base, "real")
		if err := os.Mkdir(real, 0o700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(base, "runs")
		if err := os.Symlink(real, link); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenFileRunStore(link); err == nil {
			t.Fatal("a symlinked store folder must be refused")
		}
	})
	t.Run("folder not private", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "runs")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		// Exercise the intended permissions even under a private umask.
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenFileRunStore(dir); err == nil {
			t.Fatal("a shared store folder must be refused")
		}
	})
	t.Run("bad run id", func(t *testing.T) {
		s, _ := openTestRunStore(t)
		for _, id := range []string{"", "../x", "00000000000000A1", "0000000000000001/"} {
			if err := s.Put(StoredRun{RunID: id}); err == nil {
				t.Fatalf("id %q must be refused", id)
			}
		}
	})
	listErr := func(t *testing.T, setup func(dir string)) {
		t.Helper()
		s, dir := openTestRunStore(t)
		if err := s.Put(StoredRun{RunID: "00000000000000a1", State: RunRunning}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.List(); err != nil {
			t.Fatalf("negative control: %v", err)
		}
		setup(dir)
		if _, err := s.List(); err == nil {
			t.Fatal("an unreadable record must fail the list, not be skipped")
		}
	}
	t.Run("corrupt record", func(t *testing.T) {
		listErr(t, func(dir string) {
			os.WriteFile(filepath.Join(dir, "00000000000000b2.json"), []byte("{"), 0o600)
		})
	})
	t.Run("record under another id", func(t *testing.T) {
		listErr(t, func(dir string) {
			data, _ := os.ReadFile(filepath.Join(dir, "00000000000000a1.json"))
			os.WriteFile(filepath.Join(dir, "00000000000000b2.json"), data, 0o600)
		})
	})
	t.Run("symlinked record", func(t *testing.T) {
		listErr(t, func(dir string) {
			os.Symlink(filepath.Join(dir, "00000000000000a1.json"), filepath.Join(dir, "00000000000000b2.json"))
		})
	})
	t.Run("wrong schema", func(t *testing.T) {
		listErr(t, func(dir string) {
			p := filepath.Join(dir, "00000000000000a1.json")
			data, _ := os.ReadFile(p)
			os.WriteFile(p, []byte(strings.Replace(string(data), `"schema":1`, `"schema":2`, 1)), 0o600)
		})
	})
	t.Run("folder made shared", func(t *testing.T) {
		listErr(t, func(dir string) { os.Chmod(dir, 0o755) })
	})
}
