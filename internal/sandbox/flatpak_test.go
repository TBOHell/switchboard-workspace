package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsFlatpakAppFiles(t *testing.T) {
	if !isFlatpakAppFiles(testAppFiles) {
		t.Fatal("valid app files path not recognised")
	}
	for _, p := range []string{
		testAppFiles + "/",
		testAppFiles + "/.",
		"/var/lib/flatpak/app/org.example.App/x86_64/stable/active/files",
		"/var/lib/flatpak/app/org.example.App/x86_64/./" + strings.Repeat("a", 64) + "/files",
	} {
		if isFlatpakAppFiles(p) {
			t.Errorf("%q accepted", p)
		}
	}
}

func TestFlatpakAppFilesRefusesBadNames(t *testing.T) {
	for _, parts := range [][3]string{
		{"", "x86_64", "stable"},
		{"..", "x86_64", "stable"},
		{"org.example.App/../..", "x86_64", "stable"},
		{"org.example.App", "x86_64/..", "stable"},
		{"org.example.App", "x86_64", "."},
	} {
		if _, err := FlatpakAppFiles(parts[0], parts[1], parts[2]); err == nil || !strings.Contains(err.Error(), "single folder name") {
			t.Errorf("%q: err = %v", parts, err)
		}
	}
}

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
	f, _, err := pinPath("/usr") // root-owned and mode 755 on any normal host
	if err != nil {
		t.Skip("no /usr")
	}
	defer f.Close()
	if err := checkAppFiles(f); err != nil {
		t.Fatal(err)
	}
}
