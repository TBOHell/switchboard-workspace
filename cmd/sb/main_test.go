package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStatusDoesNotCreateHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatalf("status succeeded without a home: %q", stdout.String())
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("status created the home (err=%v)", err)
	}
}

func TestStatusDoesNotChangeExistingHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatal("status succeeded with no Core running")
	}
	if !strings.Contains(stderr.String(), "Core unavailable") {
		t.Fatalf("unexpected error: %q", stderr.String())
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("status created %d entries, first %q", len(entries), entries[0].Name())
	}
}

func TestStatusDoesNotChangePermissions(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	if err := os.Mkdir(root, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"status"}, &stdout, &stderr); code == 0 {
		t.Fatal("status accepted a home that is not private")
	}
	info, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("status changed permissions to %o", info.Mode().Perm())
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("status created %d entries", len(entries))
	}
}

func TestCheckInitialisesHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check failed: %q", stderr.String())
	}
	if info, err := os.Stat(filepath.Join(root, "runtime")); err != nil || !info.IsDir() {
		t.Fatalf("check did not create runtime directory (err=%v)", err)
	}
}

func TestUnknownCommandDoesNotCreateHome(t *testing.T) {
	root := filepath.Join(t.TempDir(), "switchboard")
	t.Setenv("SWITCHBOARD_HOME", root)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"bogus"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unknown command exit code %d", code)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("unknown command created the home (err=%v)", err)
	}
}
