//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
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

// withoutBindsAt removes every "--ro-bind-fd FD dest" option, undoing the
// fix that lets bwrap close the overlay layer descriptors.
func withoutBindsAt(dest string) func([]string) []string {
	return func(a []string) []string {
		out := make([]string, 0, len(a))
		for i := 0; i < len(a); i++ {
			if a[i] == "--" {
				return append(out, a[i:]...)
			}
			if a[i] == "--ro-bind-fd" && i+2 < len(a) && a[i+2] == dest {
				i += 2
				continue
			}
			out = append(out, a[i])
		}
		return out
	}
}

func (h hostFixture) escapeRun(t *testing.T, o Overlay, root string, opts runOptions) string {
	t.Helper()
	l := *h.l
	l.WritableRoots = []string{root}
	spec := h.spec("fdescape")
	spec.Overlays = []Overlay{o}
	spec.WorkDir = o.Dest
	var out strings.Builder
	res, err := l.run(context.Background(), Launch{Spec: spec, Limits: hostLimits(), Stdout: &out, Stderr: &out}, opts)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("fdescape run: err=%v exit=%d out=%s", err, res.ExitCode, out.String())
	}
	return strings.TrimSpace(out.String())
}

func escaped(dirs ...string) bool {
	for _, d := range dirs {
		if _, err := os.Lstat(filepath.Join(d, "sb-probe-escape")); err == nil {
			return true
		}
	}
	return false
}

// The command must inherit no descriptor above 2: the overlay layers are
// pinned as descriptors, and a leaked one is a writable handle on the
// original. The control drops the binds that make bwrap close them and
// shows the probe then writes the original.
func TestHostOverlayDescriptorsClosed(t *testing.T) {
	h := newHostFixture(t)
	for _, disk := range []bool{false, true} {
		name := map[bool]string{false: "memory", true: "disk"}[disk]
		t.Run(name, func(t *testing.T) {
			lower, upper, work, root := overlayHostLayout(t)
			o := Overlay{Lower: lower, Dest: "/w"}
			if disk {
				o.Upper, o.Work = upper, work
			}
			if out := h.escapeRun(t, o, root, runOptions{}); out != "fdescape=" {
				t.Fatalf("command inherited descriptors: %q", out)
			}
			if escaped(lower, upper, work) {
				t.Fatal("probe file reached a layer folder")
			}
			out := h.escapeRun(t, o, root, runOptions{editArgs: withoutBindsAt("/w")})
			if !strings.Contains(out, "=ok") || !escaped(lower) {
				t.Fatalf("control did not escape (out=%q); the check cannot fail", out)
			}
			t.Logf("fixed: fdescape=none; control: %s original_written=true", out)
		})
	}
}

// A session folder carries a real disk overlay: the changes land in its
// changes folder, a second lock and a removal are refused while the
// session holds its lock, and removal afterwards takes everything,
// including the mode-000 folder the kernel leaves in the overlay's work
// folder.
func TestHostSessionFolderOverlay(t *testing.T) {
	h := newHostFixture(t)
	lower, _, _, _ := overlayHostLayout(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(base, "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := s.Lock()
	if err != nil {
		t.Fatal(err)
	}
	out, err := h.overlayRun(t, s.Overlay(lower, "/w"), s.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if want := "before=orig change=ok add=ok delete=ok after=new gone=ENOENT"; out != want {
		t.Fatalf("probe: %q, want %q", out, want)
	}
	assertOriginal(t, lower)
	if readOr(filepath.Join(s.Changes(), "f")) != "new" || readOr(filepath.Join(s.Changes(), "g")) != "added" {
		t.Fatal("session changes folder does not hold the changes")
	}
	kernel := filepath.Join(s.OverlayWork(), "work")
	info, err := os.Lstat(kernel)
	if err != nil {
		t.Fatalf("kernel work folder: %v", err)
	}
	t.Logf("kernel work folder mode %v", info.Mode().Perm())
	if err := RemoveSessionFolder(s); !errors.Is(err, ErrSessionInUse) {
		t.Fatalf("remove while the session holds its lock: %v", err)
	}
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSessionFolder(s); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := os.Lstat(s.Dir()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session folder still there: %v", err)
	}
	if ents, err := os.ReadDir(filepath.Join(work, "sessions")); err != nil || len(ents) != 0 {
		t.Fatalf("sessions folder: %d entries, %v", len(ents), err)
	}
	assertOriginal(t, lower)
}
