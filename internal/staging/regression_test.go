package staging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Regression tests for the independent review's P1 findings: an agent must
// never silently overwrite newer authoritative project work. Each test that
// proves a protection also runs a negative control with that protection
// switched off, to show the test would catch its loss.

// withHooks sets the package test hooks for one test and restores them.
func withHooks(t *testing.T, hook func(point, path string) error, skipLock, skipBase, skipWrite bool) {
	t.Helper()
	applyHook, testSkipLock, testSkipBaseCheck, testSkipWriteCheck = hook, skipLock, skipBase, skipWrite
	t.Cleanup(func() {
		applyHook, testSkipLock, testSkipBaseCheck, testSkipWriteCheck = nil, false, false, false
	})
}

// onceAt returns a hook that runs fn the first time a write of path starts.
func onceAt(path string, fn func() error) func(point, p string) error {
	done := false
	return func(point, p string) error {
		if done || point != "before-write" || p != path {
			return nil
		}
		done = true
		return fn()
	}
}

func readRel(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Test 1: original edited after launch, before submit.
func TestRegressionEditAfterLaunchRefusesSeal(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "doc", "v1\n", 0o644)
	write(t, lower, "other", "o\n", 0o644)
	lb := launchBase(t, lower)
	write(t, upper, "doc", "agent\n", 0o644)
	f := fakeOverlay{upper: upper}

	// Negative control: with no edit, sealing succeeds.
	if _, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb); err != nil {
		t.Fatalf("control: %v", err)
	}
	// An edit to a path the session did not change does not block.
	write(t, lower, "other", "owner\n", 0o644)
	if _, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb); err != nil {
		t.Fatalf("untouched path edit: %v", err)
	}
	// The owner edits the original after the session started.
	write(t, lower, "doc", "owner\n", 0o644)
	_, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb)
	if !errors.Is(err, ErrStale) || !strings.Contains(err.Error(), "doc") {
		t.Fatalf("seal after owner edit: %v", err)
	}
	// A base recorded now (not at launch) would hide the edit: the launch
	// base is what makes it visible.
	late := launchBase(t, lower)
	if _, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), late); err != nil {
		t.Fatalf("late base control: %v", err)
	}
}

// Test 2: original edited after approval, before apply.
func TestRegressionEditAfterApprovalRefusesApply(t *testing.T) {
	for _, control := range []bool{false, true} {
		f, lower, s, lb := drillLaunch(t)
		req := applyRequest(t, f, lower, s, lb) // approved here
		write(t, lower, "keep/a", "owner edit\n", 0o644)
		if control {
			withHooks(t, nil, false, true, true)
		}
		res, err := runApply(testJournal(t), req, f)
		got := readRel(t, lower, "keep/a")
		if !control {
			if !errors.Is(err, ErrStale) || !reflect.DeepEqual(res.Stale, []string{"keep/a"}) || got != "owner edit\n" {
				t.Fatalf("protected: %+v %v %q", res, err, got)
			}
			continue
		}
		// Negative control: without the base and write checks the owner's
		// edit is silently overwritten.
		if err != nil || got != "a\nx\n" {
			t.Fatalf("control did not overwrite: %+v %v %q", res, err, got)
		}
	}
}

// twoSessions launches two sessions on the same originals, each changing
// doc, and seals both.
func twoSessions(t *testing.T) (lower string, fa, fb fakeOverlay, sa, sb Submission, lb LaunchBase) {
	t.Helper()
	lower = t.TempDir()
	write(t, lower, "doc", "v1\n", 0o644)
	lb = launchBase(t, lower)
	fa, fb = fakeOverlay{upper: t.TempDir()}, fakeOverlay{upper: t.TempDir()}
	write(t, fa.upper, "doc", "from A\n", 0o644)
	write(t, fb.upper, "doc", "from B\n", 0o644)
	ma, mb := testMeta(), testMeta()
	mb.ID = "sub-2"
	var err error
	if sa, err = sealWith(fa.reader(lower, Limits{}), lower, ma, lb); err != nil {
		t.Fatal(err)
	}
	if sb, err = sealWith(fb.reader(lower, Limits{}), lower, mb, lb); err != nil {
		t.Fatal(err)
	}
	return
}

// Test 3: two concurrent submissions on the same resource.
func TestRegressionConcurrentSubmissions(t *testing.T) {
	cases := []struct {
		name                          string
		skipLock, skipBase, skipWrite bool
		wantB                         error
		wantA                         error
		wantDoc                       string
	}{
		// The lock refuses B while A holds the originals; then A finishes.
		{"lock", false, false, false, ErrBusy, nil, "from A\n"},
		// Without the lock, B writes first; A's per-write check finds the
		// displaced original is not its launch base and swaps it back.
		{"write check", true, false, false, nil, ErrStale, "from B\n"},
		// Negative control: with every protection off, A silently
		// overwrites B's applied work.
		{"control", true, true, true, nil, nil, "from A\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lower, fa, fb, sa, sb, lb := twoSessions(t)
			ra, rb := applyRequest(t, fa, lower, sa, lb), applyRequest(t, fb, lower, sb, lb)
			rb.LockDir = ra.LockDir
			var errB error
			withHooks(t, onceAt("doc", func() error {
				_, errB = runApply(testJournal(t), rb, fb)
				return nil
			}), tc.skipLock, tc.skipBase, tc.skipWrite)
			_, errA := runApply(testJournal(t), ra, fa)
			if !errors.Is(errB, tc.wantB) || (tc.wantB == nil && errB != nil) {
				t.Fatalf("B: %v", errB)
			}
			if !errors.Is(errA, tc.wantA) || (tc.wantA == nil && errA != nil) {
				t.Fatalf("A: %v", errA)
			}
			if got := readRel(t, lower, "doc"); got != tc.wantDoc {
				t.Fatalf("doc = %q", got)
			}
			if tc.name == "lock" {
				// B, retried after A, finds doc changed since its launch.
				applyHook = nil
				if _, err := runApply(testJournal(t), rb, fb); !errors.Is(err, ErrStale) {
					t.Fatalf("B after A: %v", err)
				}
				if got := readRel(t, lower, "doc"); got != "from A\n" {
					t.Fatalf("B overwrote A: %q", got)
				}
			}
		})
	}
}

// Test 4: target changes during a multi-file apply.
func TestRegressionChangeDuringMultiFileApply(t *testing.T) {
	for _, control := range []bool{false, true} {
		f, lower, s, lb := drillLaunch(t)
		req := applyRequest(t, f, lower, s, lb)
		// The owner edits x (a file the apply will delete) after the
		// pre-write base check, while earlier changes are being written.
		withHooks(t, onceAt("x", func() error {
			write(t, lower, "x", "owner edit\n", 0o644)
			return nil
		}), false, false, control)
		res, err := runApply(testJournal(t), req, f)
		if control {
			// Negative control: without the per-write check the edit is lost.
			if err != nil {
				t.Fatalf("control: %v", err)
			}
			if fi, _ := os.Lstat(filepath.Join(lower, "x")); fi == nil || !fi.IsDir() {
				t.Fatal("control: x not replaced")
			}
			continue
		}
		if !errors.Is(err, ErrPartial) || res.Outcome != OutcomePartial || !reflect.DeepEqual(res.Stale, []string{"x"}) {
			t.Fatalf("partial: %+v %v", res, err)
		}
		if res.Applied != 6 || len(res.Kept) != 0 {
			t.Fatalf("applied %d kept %v", res.Applied, res.Kept)
		}
		if got := readRel(t, lower, "x"); got != "owner edit\n" {
			t.Fatalf("owner edit lost: %q", got)
		}
		// Before-copies of what was replaced or removed (keep/a step 0,
		// link step 1, redo/old step 5) are in the evidence folder.
		evid := filepath.Join(req.EvidenceDir, res.Evidence)
		if got := readRel(t, evid, "before/0"); got != "a\n" {
			t.Fatalf("keep/a backup %q", got)
		}
		if tgt, err := os.Readlink(filepath.Join(evid, "before/1")); err != nil || tgt != "keep/a" {
			t.Fatalf("link backup %q %v", tgt, err)
		}
		if got := readRel(t, evid, "before/5"); got != "r\n" {
			t.Fatalf("redo/old backup %q", got)
		}
		steps := readRel(t, evid, "steps.jsonl")
		if !strings.Contains(steps, `"op":"stale"`) {
			t.Fatalf("step log has no stale record:\n%s", steps)
		}
	}
}

// Tests 5 and 10: process killed during apply, then recovery; repeated
// recovery and apply are idempotent.
func TestRegressionKilledApplyRecovers(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	req := applyRequest(t, f, lower, s, lb)
	j := testJournal(t)
	// A panic stops the apply between journal Begin and Complete, as a
	// killed process would; deferred closes release the lock as the kernel
	// would on exit.
	withHooks(t, onceAt("new/n", func() error { panic("killed") }), false, false, false)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("no panic")
			}
		}()
		_, _ = runApply(j, req, f)
	}()
	applyHook = nil
	if _, err := runApply(j, req, f); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("apply after kill: %v", err)
	}
	before := snapshot(t, lower)
	res, err := RecoverApply(j, req)
	if !errors.Is(err, ErrPartial) || res.Outcome != OutcomePartial || !res.Recovered {
		t.Fatalf("recover: %+v %v", res, err)
	}
	// keep/a and link were written; the folder "new" was created.
	if res.Applied != 3 || len(res.Stale) != 0 || len(res.Kept) != 0 || res.Evidence == "" {
		t.Fatalf("recovered state: %+v", res)
	}
	if snapshot(t, lower) != before {
		t.Fatal("recovery wrote to the originals")
	}
	// Repeats return the recorded result and write nothing.
	again, err := RecoverApply(j, req)
	if !errors.Is(err, ErrPartial) || !again.Replayed || again.Applied != res.Applied {
		t.Fatalf("repeat recover: %+v %v", again, err)
	}
	replayed, err := runApply(j, req, f)
	if !errors.Is(err, ErrPartial) || !replayed.Replayed || replayed.Applied != res.Applied {
		t.Fatalf("apply after recover: %+v %v", replayed, err)
	}
	if snapshot(t, lower) != before {
		t.Fatal("repeat wrote to the originals")
	}
}

func TestRegressionRecoverBeforeAnyWrite(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	req := applyRequest(t, f, lower, s, lb)
	j := testJournal(t)
	withHooks(t, onceAt("keep/a", func() error { panic("killed") }), false, false, false)
	func() {
		defer func() { _ = recover() }()
		_, _ = runApply(j, req, f)
	}()
	applyHook = nil
	res, err := RecoverApply(j, req)
	if !errors.Is(err, ErrApplyFailed) || res.Outcome != OutcomeFailed || res.Applied != 0 {
		t.Fatalf("recover: %+v %v", res, err)
	}
}

func TestRegressionRecoverNeedsStartedApply(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	if _, err := RecoverApply(testJournal(t), applyRequest(t, f, lower, s, lb)); err == nil {
		t.Fatal("recovered an apply that never started")
	}
}

// Test 6: symlink or path swap during validation/apply.
func TestRegressionRootReplacedAfterLaunch(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	req := applyRequest(t, f, lower, s, lb)
	// Same path, same content, different folder: not the launch originals.
	moved := lower + ".moved"
	if err := os.Rename(lower, moved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(moved) })
	copyTree(t, moved, lower)
	if _, err := runApply(testJournal(t), req, f); !errors.Is(err, ErrStale) {
		t.Fatalf("replaced root: %v", err)
	}
	// Sealing against the replaced folder is refused too.
	if _, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb); !errors.Is(err, ErrStale) {
		t.Fatalf("seal on replaced root: %v", err)
	}
}

func TestRegressionParentSwappedToSymlinkDuringApply(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	req := applyRequest(t, f, lower, s, lb)
	outside := t.TempDir()
	// After the base check, redo is replaced by a symlink to a folder
	// outside the originals just before redo/fresh is written.
	withHooks(t, onceAt("redo/fresh", func() error {
		if err := os.Rename(filepath.Join(lower, "redo"), filepath.Join(outside, "redo.real")); err != nil {
			return err
		}
		return os.Symlink(outside, filepath.Join(lower, "redo"))
	}), false, false, false)
	res, err := runApply(testJournal(t), req, f)
	if !errors.Is(err, ErrPartial) || !reflect.DeepEqual(res.Stale, []string{"redo/fresh"}) {
		t.Fatalf("swap: %+v %v", res, err)
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 1 || entries[0].Name() != "redo.real" {
		t.Fatalf("wrote through the symlink: %v", entries)
	}
	if got := readRel(t, outside, "redo.real/old"); got != "r\n" {
		t.Fatalf("moved folder changed: %q", got)
	}
}

func TestRegressionLaunchBaseBinding(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	other := launchBase(t, t.TempDir())
	for name, edit := range map[string]func(*ApplyRequest){
		"other launch base": func(r *ApplyRequest) { r.Launch = other },
		"other session": func(r *ApplyRequest) {
			r.Launch.Session = "sess-2"
		},
	} {
		req := applyRequest(t, f, lower, s, lb)
		edit(&req)
		if _, err := runApply(testJournal(t), req, f); !errors.Is(err, ErrInvalidSubmission) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A launch base over its limits is refused at launch, not truncated.
	if _, err := RecordLaunchBase(lower, LaunchIdentity{Session: "s", Project: "p", Task: "t", Target: "p/o"},
		SnapshotLimits{MaxEntries: 2, MaxBytes: 1 << 20}, time.Now()); !errors.Is(err, ErrSnapshotTooLarge) {
		t.Fatalf("over limit: %v", err)
	}
}

// copyTree copies files, folders and symlinks from src to dst. os.CopyFS
// copies symlinks only from Go 1.25, and the module targets Go 1.23.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(out, info.Mode().Perm())
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, out)
		case d.Type().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(out, data, info.Mode().Perm())
		default:
			return fmt.Errorf("copyTree: unsupported type %s at %s", d.Type(), rel)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
