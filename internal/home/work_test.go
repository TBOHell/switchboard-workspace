package home

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type workFixture struct {
	root, home, work, original string
}

func newWorkFixture(t *testing.T) workFixture {
	t.Helper()
	root := t.TempDir()
	f := workFixture{
		root:     root,
		home:     filepath.Join(root, "state", "switchboard"),
		work:     filepath.Join(root, "Switchboard", "work"),
		original: filepath.Join(root, "projects", "site"),
	}
	for _, d := range []string{f.home, f.original} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func TestResolveWork(t *testing.T) {
	t.Setenv("SWITCHBOARD_WORK", "/srv/sb/../sb/work")
	got, err := ResolveWork()
	if err != nil || got != "/srv/sb/work" {
		t.Fatalf("ResolveWork with setting = %q, %v", got, err)
	}
	t.Setenv("SWITCHBOARD_WORK", "")
	t.Setenv("HOME", "/home/example")
	got, err = ResolveWork()
	if err != nil || got != "/home/example/Switchboard/work" {
		t.Fatalf("ResolveWork default = %q, %v", got, err)
	}
}

func TestCheckWorkAcceptsSeparateFolders(t *testing.T) {
	f := newWorkFixture(t)
	if err := CheckWork(f.work, f.home, []string{f.original}); err != nil {
		t.Fatal(err)
	}
	// A sibling whose name shares a prefix is not an overlap.
	if err := CheckWork(f.original+"-work", f.home, []string{f.original}); err != nil {
		t.Fatal(err)
	}
}

func TestCheckWorkRefusesOverlap(t *testing.T) {
	f := newWorkFixture(t)
	linkToHome := filepath.Join(f.root, "link-to-home")
	if err := os.Symlink(f.home, linkToHome); err != nil {
		t.Fatal(err)
	}
	linkToOriginalParent := filepath.Join(f.root, "link-to-projects")
	if err := os.Symlink(filepath.Dir(f.original), linkToOriginalParent); err != nil {
		t.Fatal(err)
	}
	dangling := filepath.Join(f.root, "dangling")
	if err := os.Symlink(filepath.Join(f.root, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, work, want string
	}{
		{"same as home", f.home, "Switchboard home"},
		{"inside home", filepath.Join(f.home, "work"), "Switchboard home"},
		{"contains home", filepath.Dir(f.home), "Switchboard home"},
		{"inside home through symlink", filepath.Join(linkToHome, "work"), "Switchboard home"},
		{"same as original", f.original, "registered original 0"},
		{"inside original", filepath.Join(f.original, "w"), "registered original 0"},
		{"contains original", filepath.Dir(f.original), "registered original 0"},
		{"inside original through symlink", filepath.Join(linkToOriginalParent, "site", "w"), "registered original 0"},
		{"root", "/", "cannot be /"},
		{"temporary folder", "/tmp", "cannot be /tmp"},
		{"relative", "work", "absolute, clean"},
		{"unclean", f.work + "/../work", "absolute, clean"},
		{"dangling symlink", filepath.Join(dangling, "work"), "work folder:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckWork(tc.work, f.home, []string{f.original})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CheckWork(%s) = %v, want error containing %q", tc.work, err, tc.want)
			}
		})
	}
}

func TestCheckWorkRefusesUserHome(t *testing.T) {
	f := newWorkFixture(t)
	t.Setenv("HOME", f.root)
	if err := CheckWork(f.root, f.home, nil); err == nil || !strings.Contains(err.Error(), "cannot be") {
		t.Fatalf("CheckWork(user home) = %v", err)
	}
}

func TestCheckWorkRefusesEmptyInputs(t *testing.T) {
	f := newWorkFixture(t)
	if err := CheckWork("", f.home, nil); err == nil {
		t.Fatal("expected empty work folder to be refused")
	}
	if err := CheckWork(f.work, "", nil); err == nil {
		t.Fatal("expected empty Switchboard home to be refused")
	}
	if err := CheckWork(f.work, f.home, []string{""}); err == nil {
		t.Fatal("expected empty original to be refused")
	}
}

func TestEnsureWorkCreatesPrivateFolder(t *testing.T) {
	f := newWorkFixture(t)
	if err := EnsureWork(f.work, f.home, []string{f.original}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(f.work)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Fatalf("work folder mode = %v", info.Mode())
	}
	// Running again on the existing private folder succeeds.
	if err := EnsureWork(f.work, f.home, []string{f.original}); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureWorkRefusesWithoutChanging(t *testing.T) {
	f := newWorkFixture(t)
	// Overlap: nothing is created inside the home.
	inside := filepath.Join(f.home, "work")
	if err := EnsureWork(inside, f.home, nil); err == nil {
		t.Fatal("expected overlap to be refused")
	}
	if _, err := os.Lstat(inside); !os.IsNotExist(err) {
		t.Fatalf("refused work folder was created: %v", err)
	}
	// Existing permissive folder: refused, mode unchanged.
	shared := filepath.Join(f.root, "shared-work")
	if err := os.Mkdir(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	// Exercise the intended permissions even under a private umask.
	if err := os.Chmod(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureWork(shared, f.home, nil); err == nil || !strings.Contains(err.Error(), "not private") {
		t.Fatalf("EnsureWork(permissive) = %v", err)
	}
	if info, _ := os.Stat(shared); info.Mode().Perm() != 0o755 {
		t.Fatalf("refusal changed mode to %o", info.Mode().Perm())
	}
	// Symlink work folder pointing at a separate private folder: refused.
	target := filepath.Join(f.root, "elsewhere")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(f.root, "work-link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := EnsureWork(link, f.home, nil); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("EnsureWork(symlink) = %v", err)
	}
	// A file in the way: refused.
	file := filepath.Join(f.root, "file-work")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EnsureWork(file, f.home, nil); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("EnsureWork(file) = %v", err)
	}
}

func TestCheckOriginalRefusesSwitchboardHome(t *testing.T) {
	base := t.TempDir()
	sbHome := filepath.Join(base, "switchboard")
	project := filepath.Join(base, "project")
	for _, d := range []string{sbHome, project, filepath.Join(sbHome, "inner")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(filepath.Join(sbHome, "inner"), link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{sbHome, filepath.Join(sbHome, "inner"), base, link, ""} {
		if err := CheckOriginal(p, sbHome); err == nil {
			t.Fatalf("%q accepted", p)
		}
	}
	if err := CheckOriginal(project, sbHome); err != nil {
		t.Fatalf("separate project refused: %v", err)
	}
}
