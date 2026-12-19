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
			t.Fatalf("%s is not a directory", name)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("%s permissions = %o", name, info.Mode().Perm())
		}
	}
}

func TestEnsureRejectsSymlinkRoot(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if err := Ensure(link); err == nil {
		t.Fatal("expected symlink root to be rejected")
	}
}

func TestEnsureRefusesProtectedAndPermissiveRoots(t *testing.T) {
	home, err := os.UserHomeDir()
	if err == nil {
		if err := Ensure(home); err == nil {
			t.Fatal("expected user home directory to be rejected")
		}
	}
	if err := Ensure(os.TempDir()); err == nil {
		t.Fatal("expected shared temporary directory to be rejected")
	}
	root := filepath.Join(t.TempDir(), "shared-root")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	// Exercise the intended permissions even under a private umask.
	if err := os.Chmod(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(root); err == nil {
		t.Fatal("expected existing permissive root to be rejected")
	}
	info, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("refusal changed existing root permissions to %o", info.Mode().Perm())
	}
}

func TestEnsureRejectsChildSymlink(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := os.Symlink(target, filepath.Join(root, "runtime")); err != nil {
		t.Skip(err)
	}
	if err := Ensure(root); err == nil {
		t.Fatal("expected child symlink to be rejected")
	}
}
