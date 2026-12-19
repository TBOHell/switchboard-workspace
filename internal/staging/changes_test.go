package staging

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

// fakeOverlay models overlay markers that an unprivileged test cannot create:
// whiteouts are empty regular files listed in whiteouts, opaque directories
// are listed in opaque. Paths are relative to upper.
type fakeOverlay struct {
	upper     string
	whiteouts map[string]bool
	opaque    map[string]bool
	attrs     map[string]string // rel path -> xattr name that is set
}

func (f fakeOverlay) reader(lower string, limits Limits) *reader {
	rel := func(full string) string {
		r, _ := filepath.Rel(f.upper, full)
		return filepath.ToSlash(r)
	}
	return &reader{
		upper: f.upper, lower: lower, limits: limits,
		isWhiteout: func(full string, _ fs.FileInfo) bool { return f.whiteouts[rel(full)] },
		hasAttr: func(full string, names []string, want string) (bool, error) {
			for _, n := range names {
				if n == "user.overlay.opaque" && f.opaque[rel(full)] {
					return true, nil
				}
				if f.attrs[rel(full)] == n {
					return true, nil
				}
			}
			return false, nil
		},
	}
}

func write(t *testing.T, root, rel, data string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, root, rel, target string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, p); err != nil {
		t.Fatal(err)
	}
}

const sumN = "a4fb621495a0122493b2203591c448903c472e306a1ede54fabad829e01075c0" // sha256("n\n")

func summary(m Manifest) []string {
	var out []string
	for _, c := range m.Changes {
		out = append(out, string(c.Kind)+" "+string(c.Type)+" "+c.Path)
	}
	return out
}

// TestReadChangesDrillScenario mirrors the host drill in
// evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt section 3.
func TestReadChangesDrillScenario(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "keep/a", "a\n", 0o644)
	write(t, lower, "keep/same", "s\n", 0o644)
	write(t, lower, "redo/old", "r\n", 0o644)
	write(t, lower, "redo/kept", "k\n", 0o644)
	write(t, lower, "mvdir/m", "m\n", 0o644)
	write(t, lower, "file", "f\n", 0o644)
	symlink(t, lower, "link", "keep/a")

	write(t, upper, "keep/a", "a\nx\n", 0o600) // edited and chmod
	write(t, upper, "keep/same", "s\n", 0o644) // copied up for a timestamp only
	write(t, upper, "redo/new", "n\n", 0o644)  // replaced directory
	write(t, upper, "redo/kept", "k\n", 0o644) // re-created with identical content
	write(t, upper, "moved/m", "m\n", 0o644)   // directory rename = full copy
	write(t, upper, "file2", "f\n", 0o644)     // file rename = copy
	symlink(t, upper, "link2", "keep/a")       // new symlink
	write(t, upper, "mvdir", "", 0o644)        // whiteouts
	write(t, upper, "file", "", 0o644)
	write(t, upper, "link", "", 0o644)
	write(t, upper, "never-existed", "", 0o644) // whiteout with no original

	f := fakeOverlay{upper: upper,
		whiteouts: map[string]bool{"mvdir": true, "file": true, "link": true, "never-existed": true},
		opaque:    map[string]bool{"redo": true}}
	m, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"deleted file file",
		"added file file2",
		"modified file keep/a",
		"deleted symlink link",
		"added symlink link2",
		"added dir moved",
		"added file moved/m",
		"deleted dir mvdir",
		"added file redo/new",
		"deleted file redo/old",
	}
	if got := summary(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("manifest:\n got %q\nwant %q", got, want)
	}
	for _, c := range m.Changes {
		switch c.Path {
		case "keep/a":
			if c.Mode != 0o600 || c.Size != 4 {
				t.Errorf("keep/a mode=%o size=%d", c.Mode, c.Size)
			}
		case "redo/new":
			if c.SHA256 != sumN {
				t.Errorf("redo/new digest %s", c.SHA256)
			}
		case "link2":
			if c.LinkTarget != "keep/a" {
				t.Errorf("link2 target %q", c.LinkTarget)
			}
		}
	}
	if m.TotalBytes != 4+2+2+2 {
		t.Errorf("total bytes %d", m.TotalBytes)
	}
}

func TestReadChangesTypeChangeAndDirMode(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "x", "file\n", 0o644)
	mkdir(t, lower, "d")
	if err := os.Chmod(filepath.Join(lower, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, upper, "x/inside", "n\n", 0o644) // file replaced by a directory
	mkdir(t, upper, "d")
	if err := os.Chmod(filepath.Join(upper, "d"), 0o700); err != nil {
		t.Fatal(err)
	}
	f := fakeOverlay{upper: upper, opaque: map[string]bool{"x": true}}
	m, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"modified dir d", "deleted file x", "added dir x", "added file x/inside"}
	if got := summary(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestReadChangesEmpty(t *testing.T) {
	m, err := ReadChanges(t.TempDir(), t.TempDir(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if m.Changes == nil || len(m.Changes) != 0 || m.TotalBytes != 0 {
		t.Fatalf("got %+v", m)
	}
}

func TestReadChangesRefusals(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(t *testing.T, upper string) fakeOverlay
		limits Limits
	}{
		{"absolute symlink", func(t *testing.T, u string) fakeOverlay {
			symlink(t, u, "l", "/etc/passwd")
			return fakeOverlay{upper: u}
		}, Limits{}},
		{"escaping symlink", func(t *testing.T, u string) fakeOverlay {
			symlink(t, u, "a/l", "../../outside")
			return fakeOverlay{upper: u}
		}, Limits{}},
		{"fifo", func(t *testing.T, u string) fakeOverlay {
			if err := syscall.Mkfifo(filepath.Join(u, "p"), 0o644); err != nil {
				t.Fatal(err)
			}
			return fakeOverlay{upper: u}
		}, Limits{}},
		{"setuid", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "s", "x", 0o755|os.ModeSetuid)
			return fakeOverlay{upper: u}
		}, Limits{}},
		{"control character", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "bad\nname", "x", 0o644)
			return fakeOverlay{upper: u}
		}, Limits{}},
		{"per-file limit", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "big", "12345", 0o644)
			return fakeOverlay{upper: u}
		}, Limits{MaxFileBytes: 4}},
		{"total limit", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "a", "123", 0o644)
			write(t, u, "b", "123", 0o644)
			return fakeOverlay{upper: u}
		}, Limits{MaxTotalBytes: 5}},
		{"entry limit", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "a", "", 0o644)
			write(t, u, "b", "", 0o644)
			return fakeOverlay{upper: u}
		}, Limits{MaxEntries: 1}},
		{"metacopy", func(t *testing.T, u string) fakeOverlay {
			write(t, u, "m", "", 0o644)
			return fakeOverlay{upper: u, attrs: map[string]string{"m": "user.overlay.metacopy"}}
		}, Limits{}},
		{"redirect", func(t *testing.T, u string) fakeOverlay {
			mkdir(t, u, "d")
			return fakeOverlay{upper: u, attrs: map[string]string{"d": "user.overlay.redirect"}}
		}, Limits{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.setup(t, t.TempDir())
			_, err := f.reader(t.TempDir(), tc.limits).read()
			if !errors.Is(err, ErrRefused) {
				t.Fatalf("want refusal, got %v", err)
			}
		})
	}
}

func TestReadChangesAllowsInternalSymlink(t *testing.T) {
	upper := t.TempDir()
	symlink(t, upper, "a/b/l", "../c")
	symlink(t, upper, "a/l2", "../top")
	m, err := ReadChanges(upper, t.TempDir(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Changes) != 4 { // a, a/b, a/b/l, a/l2
		t.Fatalf("got %q", summary(m))
	}
}

func TestReadChangesDoesNotWrite(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "a", "a\n", 0o644)
	write(t, upper, "a", "b\n", 0o644)
	before := snapshot(t, lower) + "|" + snapshot(t, upper)
	if _, err := ReadChanges(upper, lower, Limits{}); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(t, lower) + "|" + snapshot(t, upper); after != before {
		t.Fatalf("folders changed:\n%s\n%s", before, after)
	}
}

func snapshot(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		b.WriteString(p + " " + fi.Mode().String() + " " + fi.ModTime().String() + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestBaseDetectsStaleOriginals(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "mod", "1\n", 0o644)
	write(t, lower, "gone/x", "x\n", 0o644)
	lb := launchBase(t, lower)
	write(t, upper, "mod", "2\n", 0o644)
	write(t, upper, "new", "n\n", 0o644)
	write(t, upper, "gone", "", 0o644)
	f := fakeOverlay{upper: upper, whiteouts: map[string]bool{"gone": true}}
	m, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	base, stale := lb.baseFor(m.Changes)
	if len(stale) != 0 {
		t.Fatalf("changes do not fit the launch base: %v", stale)
	}
	if stale := staleSince(t, lb, lower, base); len(stale) != 0 {
		t.Fatalf("fresh base: stale=%v", stale)
	}

	write(t, lower, "mod", "3\n", 0o644)    // original edited
	write(t, lower, "gone/y", "y\n", 0o644) // deleted tree gained a file
	write(t, lower, "new", "", 0o644)       // added path now exists
	if want, got := []string{"gone", "mod", "new"}, staleSince(t, lb, lower, base); !reflect.DeepEqual(got, want) {
		t.Fatalf("stale %v want %v", got, want)
	}
}

func TestBaseDetectsModeChange(t *testing.T) {
	lower := t.TempDir()
	write(t, lower, "f", "1\n", 0o644)
	lb := launchBase(t, lower)
	base, _ := lb.baseFor([]Change{{Path: "f", Kind: Modified, Type: File}})
	if err := os.Chmod(filepath.Join(lower, "f"), 0o600); err != nil {
		t.Fatal(err)
	}
	if stale := staleSince(t, lb, lower, base); len(stale) != 1 {
		t.Fatalf("mode change not detected: %v", stale)
	}
}

// A symlinked directory among the originals is never followed: the changes
// below it are compared with nothing, not with the link's target.
func TestReadChangesDoesNotFollowOriginalSymlinks(t *testing.T) {
	lower, upper, outside := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, outside, "f", "same\n", 0o644)
	symlink(t, lower, "s", outside)
	write(t, upper, "s/f", "same\n", 0o644)
	f := fakeOverlay{upper: upper, opaque: map[string]bool{"s": true}}
	m, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"deleted symlink s", "added dir s", "added file s/f"}
	if got := summary(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	base, _ := launchBase(t, lower).baseFor(m.Changes)
	for _, e := range base {
		if e.Path == "s/f" && e.Present {
			t.Fatalf("base followed the symlink: %+v", e)
		}
	}
}
