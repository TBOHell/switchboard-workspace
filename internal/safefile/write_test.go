package safefile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteReplacesCompleteRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	if err := os.WriteFile(path, []byte(`{"old":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte(`{"new":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"new":true}` {
		t.Fatalf("unexpected contents: %s", got)
	}
}

func TestWriteRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if err := Write(link, []byte("replace"), 0o600); err == nil {
		t.Fatal("expected symlink rejection")
	}
	got, _ := os.ReadFile(target)
	if string(got) != "keep" {
		t.Fatalf("target changed: %s", got)
	}
}

func TestWriteFailureBeforeRenamePreservesOldRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("simulated interruption")
	err := writeWithHooks(path, []byte("new"), 0o600, writeHooks{
		beforeRename: func() error { return injected },
	})
	if !errors.Is(err, injected) {
		t.Fatalf("error = %v, want injected interruption", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "old" {
		t.Fatalf("old record was not preserved: %q, %v", got, err)
	}
}

func TestWriteFailureAfterRenameLeavesCompleteNewRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("simulated directory-sync failure")
	err := writeWithHooks(path, []byte("new-complete-record"), 0o600, writeHooks{
		afterRename: func() error { return injected },
	})
	if !errors.Is(err, injected) {
		t.Fatalf("error = %v, want injected interruption", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new-complete-record" {
		t.Fatalf("replacement is not complete: %q, %v", got, err)
	}
}
