//go:build linux && amd64

package sandbox

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// overlayHostLayout makes an original holding f ("orig") and gone, and an
// empty changes and work folder under a writable root. The overlay's own
// work folder gets a mode-000 subfolder from the kernel, so cleanup opens
// it up first.
func overlayHostLayout(t *testing.T) (lower, upper, work, root string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
			if d != nil && d.IsDir() {
				os.Chmod(p, 0o700)
			}
			return nil
		})
	})
	lower = filepath.Join(base, "original")
	root = filepath.Join(base, "work-root")
	upper = filepath.Join(root, "s1", "changes")
	work = filepath.Join(root, "s1", "overlay-work")
	for _, d := range []string{lower, upper, work} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{"f": "orig", "gone": "x"} {
		if err := os.WriteFile(filepath.Join(lower, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return lower, upper, work, root
}

func (h hostFixture) overlayRun(t *testing.T, o Overlay, roots ...string) (string, error) {
	t.Helper()
	l := *h.l
	l.WritableRoots = roots
	spec := h.spec("overlay")
	spec.Overlays = []Overlay{o}
	spec.WorkDir = o.Dest
	var out strings.Builder
	res, err := l.Run(context.Background(), Launch{Spec: spec, Limits: hostLimits(), Stdout: &out, Stderr: &out})
	if err == nil && res.ExitCode != 0 {
		t.Fatalf("probe exit %d: %s", res.ExitCode, out.String())
	}
	return strings.TrimSpace(out.String()), err
}

func readOr(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return "missing"
	}
	return string(b)
}

func assertOriginal(t *testing.T, lower string) {
	t.Helper()
	if got := readOr(filepath.Join(lower, "f")); got != "orig" {
		t.Errorf("original f is %q", got)
	}
	if got := readOr(filepath.Join(lower, "gone")); got != "x" {
		t.Errorf("original gone is %q", got)
	}
	if _, err := os.Stat(filepath.Join(lower, "g")); err == nil {
		t.Error("new file reached the original")
	}
}

func TestHostOverlayOnDisk(t *testing.T) {
	h := newHostFixture(t)
	lower, upper, work, root := overlayHostLayout(t)
	out, err := h.overlayRun(t, Overlay{Lower: lower, Upper: upper, Work: work, Dest: "/w"}, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := "before=orig change=ok add=ok delete=ok after=new gone=ENOENT"; out != want {
		t.Fatalf("probe: %q, want %q", out, want)
	}
	assertOriginal(t, lower)
	// The changes folder is the difference: the changed and added files,
	// and a whiteout (a 0/0 character device) for the deleted one.
	if readOr(filepath.Join(upper, "f")) != "new" || readOr(filepath.Join(upper, "g")) != "added" {
		t.Fatal("changes folder does not hold the changes")
	}
	var st syscall.Stat_t
	if err := syscall.Lstat(filepath.Join(upper, "gone"), &st); err != nil {
		t.Fatalf("no whiteout for the deleted file: %v", err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFCHR || st.Rdev != 0 {
		t.Fatalf("deleted file left mode %o rdev %d, not a whiteout", st.Mode, st.Rdev)
	}
	ents, _ := os.ReadDir(upper)
	if len(ents) != 3 {
		t.Fatalf("changes folder has %d entries, want 3", len(ents))
	}
}

func TestHostOverlayInMemory(t *testing.T) {
	h := newHostFixture(t)
	lower, upper, work, root := overlayHostLayout(t)
	out, err := h.overlayRun(t, Overlay{Lower: lower, Dest: "/w"}, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := "before=orig change=ok add=ok delete=ok after=new gone=ENOENT"; out != want {
		t.Fatalf("probe: %q, want %q", out, want)
	}
	assertOriginal(t, lower)
	for _, d := range []string{upper, work} {
		if ents, _ := os.ReadDir(d); len(ents) != 0 {
			t.Fatalf("memory overlay wrote %d entries to disk", len(ents))
		}
	}
}

// Negative control: a changes folder outside every writable root is
// refused before anything starts, and the original is untouched.
func TestHostOverlayRefusesChangesOutsideRoots(t *testing.T) {
	h := newHostFixture(t)
	lower, upper, work, _ := overlayHostLayout(t)
	other := t.TempDir()
	if _, err := h.overlayRun(t, Overlay{Lower: lower, Upper: upper, Work: work, Dest: "/w"}, other); err == nil {
		t.Fatal("changes folder outside the writable roots was accepted")
	}
	assertOriginal(t, lower)
	if ents, _ := os.ReadDir(upper); len(ents) != 0 {
		t.Fatal("refused launch wrote changes")
	}
}
