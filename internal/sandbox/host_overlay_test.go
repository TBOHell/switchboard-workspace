//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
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

// diskWatchRun runs the fill probe on a session overlay at /w, writing
// fillMiB in 16 MiB files, with the disk watcher set to dl (nil for none).
// onBreach runs inside the watcher's report, while the scope is frozen;
// the run's context is cancelled after it returns.
func (h hostFixture) diskWatchRun(t *testing.T, s SessionFolder, lower string, fillMiB int, dl *DiskLimits, onBreach func(Breach)) (Result, string, error) {
	t.Helper()
	l := *h.l
	l.WritableRoots = []string{s.Dir()}
	spec := h.spec("fill")
	spec.Env["SB_PROBE_FILL_MIB"] = strconv.Itoa(fillMiB)
	spec.Overlays = []Overlay{s.Overlay(lower, "/w")}
	spec.WorkDir = "/w"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out strings.Builder
	launch := Launch{Spec: spec, Limits: hostLimits(), Stdout: &out, Stderr: &out}
	if dl != nil {
		launch.Disk = &DiskWatch{Session: s, Limits: *dl, OnBreach: func(b Breach) {
			onBreach(b)
			cancel()
		}}
	}
	res, err := l.Run(ctx, launch)
	return res, strings.TrimSpace(out.String()), err
}

func newHostSession(t *testing.T) SessionFolder {
	t.Helper()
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
	t.Cleanup(func() {
		if err := RemoveSessionFolder(s); err != nil {
			t.Errorf("remove session folder: %v", err)
		}
	})
	return s
}

func freezerState(h hostFixture, unit string) string {
	out, _ := h.l.systemctl("show", "--property=FreezerState", "--value", "--", unit+".scope")
	return strings.TrimSpace(out)
}

func sbUnits(h hostFixture) int {
	out, _ := h.l.systemctl("list-units", "--all", "--plain", "--no-legend", "sb-sandbox-*")
	return len(strings.Fields(out)) / 4
}

// TestHostDiskWatcherPausesSession writes 512 MiB into a session overlay
// with a 32 MiB test cap. The watcher must freeze the scope before the
// writer finishes, and the folder must not grow while frozen. The control
// run without a watcher writes everything.
func TestHostDiskWatcherPausesSession(t *testing.T) {
	h := newHostFixture(t)
	lower, _, _, _ := overlayHostLayout(t)
	const fill, capMiB = 512, 32
	dl := DiskLimits{SessionCap: capMiB << 20, FreeFloor: 0, Interval: 50 * time.Millisecond}

	s := newHostSession(t)
	var fsType syscall.Statfs_t
	syscall.Statfs(s.Dir(), &fsType)
	t.Logf("session folder file system type 0x%x", fsType.Type)
	var frozen string
	var grew int64 = -1
	res, out, err := h.diskWatchRun(t, s, lower, fill, &dl, func(b Breach) {
		frozen = freezerState(h, b.Unit)
		a, _ := sessionUsage(s)
		time.Sleep(500 * time.Millisecond)
		c, _ := sessionUsage(s)
		grew = c - a
	})
	if err != nil {
		t.Fatal(err)
	}
	b := res.DiskBreach
	if b == nil {
		t.Fatalf("no breach; probe: %q", out)
	}
	t.Logf("breach reason=%s paused=%t used_mib=%d cap_mib=%d overshoot_mib=%d freezer=%s growth_while_frozen=%d unit_result=%s probe=%q",
		b.Reason, b.Paused, b.Used>>20, capMiB, (b.Used>>20)-capMiB, frozen, grew, res.UnitResult, out)
	if b.Reason != "session cap" || !b.Paused || frozen != "frozen" || grew != 0 {
		t.Fatalf("breach %+v, freezer %q, growth while frozen %d", b, frozen, grew)
	}
	if strings.Contains(out, "fill=done") {
		t.Fatalf("writer finished despite the pause: %q", out)
	}
	if b.Used >= fill<<20 {
		t.Fatalf("paused only after %d MiB", b.Used>>20)
	}
	if n := sbUnits(h); n != 0 {
		t.Fatalf("%d sandbox units left after a paused session", n)
	}
	assertOriginal(t, lower)

	// Control: the same write with no watcher runs to the end.
	s2 := newHostSession(t)
	res, out, err = h.diskWatchRun(t, s2, lower, fill, nil, nil)
	if err != nil || res.ExitCode != 0 || res.DiskBreach != nil {
		t.Fatalf("control: %+v %v", res, err)
	}
	used, err := sessionUsage(s2)
	t.Logf("control probe=%q used_mib=%d", out, used>>20)
	if out != fmt.Sprintf("fill=done mib=%d", fill) || err != nil || used < fill<<20 {
		t.Fatalf("control: probe %q, used %d, %v", out, used, err)
	}
}

// TestHostDiskWatcherRefusesStart sets a free floor above the disk's size:
// the launcher must refuse before any scope exists.
func TestHostDiskWatcherRefusesStart(t *testing.T) {
	h := newHostFixture(t)
	lower, _, _, _ := overlayHostLayout(t)
	s := newHostSession(t)
	before := sbUnits(h)
	dl := DiskLimits{SessionCap: 1 << 30, FreeFloor: 1 << 62, Interval: time.Second}
	_, out, err := h.diskWatchRun(t, s, lower, 16, &dl, func(Breach) {})
	t.Logf("refused=%t floor_reason=%t probe=%q", err != nil, err != nil && strings.Contains(err.Error(), "free floor"), out)
	if err == nil || !strings.Contains(err.Error(), "free floor") || out != "" {
		t.Fatalf("start below the floor: %v, probe %q", err, out)
	}
	if n := sbUnits(h); n != before {
		t.Fatalf("units %d -> %d", before, n)
	}
	if ents, _ := os.ReadDir(s.Changes()); len(ents) != 0 {
		t.Fatalf("changes folder has %d entries", len(ents))
	}
}
