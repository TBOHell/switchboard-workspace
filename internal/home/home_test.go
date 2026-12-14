package home

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureCreatesPrivateLayout(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := Ensure(root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config", "db", "projects", "runtime", "staging", "audit", "backups", "tmp"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if !info.IsDir() {
			t.Fatal("%s is not a directory", name)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("%s permissions = %o", name, info.Mode().Perm())
		}
	}
}

func TestEnsureRejectsSymlinkRoot(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symling(target, link); err != nil {
		t.Skip(err)
	}
	if err := Ensure(link); err == nil {
		t.Fatal("expected symlink root to be rejected")
	}
}
