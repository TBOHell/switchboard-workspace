//go:build linux && amd64

package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAppFilesRefusesNonRootOrFile(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: a temporary folder is root-owned")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ path, want string }{
		{dir, "not owned by root"},
		{file, "not a directory"},
	} {
		f, _, err := pinPath(c.path)
		if err != nil {
			t.Fatal(err)
		}
		err = checkAppFiles(f)
		f.Close()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", filepath.Base(c.path), err, c.want)
		}
	}
}

func TestCheckAppFilesAcceptsRootOwnedDir(t *testing.T) {
	// In verify-offline's user namespace, host root is unmapped.
	// A fresh directory belongs to the namespace root in that case.
	dir := "/usr"
	if os.Geteuid() == 0 {
		dir = t.TempDir()
	}
	f, _, err := pinPath(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := checkAppFiles(f); err != nil {
		t.Fatal(err)
	}
}
