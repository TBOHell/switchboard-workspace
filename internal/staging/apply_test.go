package staging

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
)

const applyTarget = "proj-1/originals"

func testJournal(t *testing.T) *journal.Journal {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "j")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	j, err := journal.Open(filepath.Join(dir, "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func applyRequest(t *testing.T, f fakeOverlay, lower string, s Submission, lb LaunchBase) ApplyRequest {
	t.Helper()
	a, err := Approve(s, "owner", ApplyOperation, applyTarget, testCreated, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return ApplyRequest{Submission: s, Approval: a, Target: applyTarget, Launch: lb, Upper: f.upper, Originals: lower,
		LockDir: privateDir(t), EvidenceDir: privateDir(t), Now: testCreated.Add(time.Minute)}
}

func runApply(j *journal.Journal, req ApplyRequest, f fakeOverlay) (ApplyResult, error) {
	return applyWith(j, req, f.reader(req.Originals, req.Limits))
}

func TestApplyDrillLeavesNoDifference(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	j := testJournal(t)
	req := applyRequest(t, f, lower, s, lb)
	res, err := runApply(j, req, f)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeApplied || res.Applied != len(s.Changes) || res.Total != len(s.Changes) {
		t.Fatalf("result %+v", res)
	}
	m, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Changes) != 0 {
		t.Fatalf("originals still differ: %q", summary(m))
	}
	if got := readFile(t, filepath.Join(lower, "keep/a")); got != "a\nx\n" {
		t.Fatalf("keep/a = %q", got)
	}
	if fi, err := os.Lstat(filepath.Join(lower, "keep/a")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("keep/a mode %v %v", fi.Mode(), err)
	}
	entries, _ := filepath.Glob(filepath.Join(lower, "*", ".sb-apply-*"))
	top, _ := filepath.Glob(filepath.Join(lower, ".sb-apply-*"))
	if len(entries)+len(top) != 0 {
		t.Fatalf("temporary files left: %v %v", entries, top)
	}

	// A repeat returns the recorded result and writes nothing.
	write(t, lower, "keep/a", "owner edit\n", 0o600)
	res2, err := runApply(j, req, f)
	if err != nil || !res2.Replayed || res2.Outcome != OutcomeApplied {
		t.Fatalf("replay %+v %v", res2, err)
	}
	if got := readFile(t, filepath.Join(lower, "keep/a")); got != "owner edit\n" {
		t.Fatalf("replay wrote: %q", got)
	}
}

func TestApplyRefusesGit(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	bad := s
	extra := s.Changes[len(s.Changes)-1]
	extra.Path = "zz/.GIT/config"
	bad.Changes = append(append([]Change(nil), s.Changes...), extra)
	bad.TotalBytes += extra.Size
	bad.Base = append(append([]BaseEntry(nil), s.Base...), BaseEntry{Path: extra.Path})
	if _, err := runApply(testJournal(t), applyRequest(t, f, lower, bad, lb), f); !errors.Is(err, ErrGitProject) {
		t.Fatalf("git path: %v", err)
	}

	mkdir(t, lower, ".git")
	before := snapshot(t, lower)
	if _, err := runApply(testJournal(t), applyRequest(t, f, lower, s, lb), f); !errors.Is(err, ErrGitProject) {
		t.Fatalf("git folder: %v", err)
	}
	if snapshot(t, lower) != before {
		t.Fatal("refused apply wrote to the originals")
	}
}

func TestTouchesGit(t *testing.T) {
	for p, want := range map[string]bool{".git": true, "a/.Git/b": true, "a/.gitignore": false, "git": false} {
		if touchesGit(p) != want {
			t.Errorf("touchesGit(%q) != %v", p, want)
		}
	}
}

func TestApplyRefusesBadApproval(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	before := snapshot(t, lower)
	for name, edit := range map[string]func(*ApplyRequest){
		"other target":    func(r *ApplyRequest) { r.Target = "proj-1/elsewhere" },
		"expired":         func(r *ApplyRequest) { r.Now = testCreated.Add(2 * time.Hour) },
		"other operation": func(r *ApplyRequest) { r.Approval.Operation = "export" },
	} {
		j := testJournal(t)
		req := applyRequest(t, f, lower, s, lb)
		edit(&req)
		if _, err := runApply(j, req, f); !errors.Is(err, ErrApproval) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if snapshot(t, lower) != before {
		t.Fatal("refused apply wrote to the originals")
	}
}

func TestApplyStaleWritesNothing(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	write(t, lower, "keep/a", "owner edit\n", 0o644)
	before := snapshot(t, lower)
	j := testJournal(t)
	req := applyRequest(t, f, lower, s, lb)
	res, err := runApply(j, req, f)
	if !errors.Is(err, ErrStale) || res.Outcome != OutcomeStale || !reflect.DeepEqual(res.Stale, []string{"keep/a"}) {
		t.Fatalf("stale: %+v %v", res, err)
	}
	if snapshot(t, lower) != before {
		t.Fatal("stale apply wrote to the originals")
	}
	// The outcome is final for this revision.
	if res, err := runApply(j, req, f); !errors.Is(err, ErrStale) || !res.Replayed {
		t.Fatalf("replay: %+v %v", res, err)
	}
}

func TestApplyTamperedWritesNothing(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	write(t, f.upper, "new/n", "swapped\n", 0o644)
	before := snapshot(t, lower)
	res, err := runApply(testJournal(t), applyRequest(t, f, lower, s, lb), f)
	if !errors.Is(err, ErrTampered) || res.Outcome != OutcomeTampered || res.Applied != 0 {
		t.Fatalf("tampered: %+v %v", res, err)
	}
	if snapshot(t, lower) != before {
		t.Fatal("tampered apply wrote to the originals")
	}
}

func TestApplyPendingIsIncomplete(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	j := testJournal(t)
	key, digest, err := applyKey(s, applyTarget)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin(key, digest); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, lower)
	if _, err := runApply(j, applyRequest(t, f, lower, s, lb), f); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("pending: %v", err)
	}
	if snapshot(t, lower) != before {
		t.Fatal("incomplete apply wrote to the originals")
	}
}

func TestApplySameRevisionOtherTargetConflicts(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	j := testJournal(t)
	key, _, err := applyKey(s, "proj-1/other")
	if err != nil {
		t.Fatal(err)
	}
	_, digest, _ := applyKey(s, "proj-1/other")
	if _, _, err := j.Begin(key, digest); err != nil {
		t.Fatal(err)
	}
	if _, err := runApply(j, applyRequest(t, f, lower, s, lb), f); !errors.Is(err, journal.ErrConflict) {
		t.Fatalf("conflict: %v", err)
	}
}

// A symlink swapped into the originals after the base was recorded must not
// be followed: the base check sees it, and the writes never traverse it.
func TestApplyDoesNotFollowOriginalSymlinks(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	outside := t.TempDir()
	if err := os.RemoveAll(filepath.Join(lower, "keep")); err != nil {
		t.Fatal(err)
	}
	symlink(t, lower, "keep", outside)
	res, err := runApply(testJournal(t), applyRequest(t, f, lower, s, lb), f)
	if err == nil || res.Outcome == OutcomeApplied {
		t.Fatalf("applied through a symlink: %+v", res)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatalf("wrote outside the originals: %v", entries)
	}

	// Even past the checks, a write refuses to walk through a symlink.
	root, err := os.Open(lower)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	evid, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer evid.Close()
	ev, _, err := newEvidence(int(evid.Fd()), "k")
	if err != nil {
		t.Fatal(err)
	}
	defer ev.close()
	w := &writer{root: int(root.Fd()), upper: f.upper, ev: ev, b: lb.checkBudget(), base: map[string]BaseEntry{}}
	for _, e := range s.Base {
		w.base[e.Path] = e
	}
	if err := w.one(0, s.Changes[0]); !errors.Is(err, errChanged) {
		t.Fatalf("write through a symlinked parent: %v", err)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatalf("wrote outside the originals: %v", entries)
	}
}

func TestApplyReadOnlyDirsAndDeletedTree(t *testing.T) {
	lower, upper := t.TempDir(), t.TempDir()
	write(t, lower, "gone/deep/f", "x\n", 0o644)
	if err := os.Chmod(filepath.Join(lower, "gone/deep"), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(lower, "gone/deep"), 0o700) })
	mkdir(t, lower, "ro")
	lb := launchBase(t, lower)
	write(t, upper, "add/inner/f", "y\n", 0o644)
	write(t, upper, "gone", "", 0o644) // whiteout
	mkdir(t, upper, "ro")
	if err := os.Chmod(filepath.Join(upper, "add/inner"), 0o555); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(upper, "ro"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, p := range []string{filepath.Join(upper, "add/inner"), filepath.Join(upper, "ro"), filepath.Join(lower, "add/inner"), filepath.Join(lower, "ro")} {
			_ = os.Chmod(p, 0o700)
		}
	})
	f := fakeOverlay{upper: upper, whiteouts: map[string]bool{"gone": true}}
	s, err := sealWith(f.reader(lower, Limits{}), lower, testMeta(), lb)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runApply(testJournal(t), applyRequest(t, f, lower, s, lb), f); err != nil {
		t.Fatal(err)
	}
	after, err := f.reader(lower, Limits{}).read()
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Changes) != 0 {
		t.Fatalf("originals still differ: %q", summary(after))
	}
	if _, err := os.Lstat(filepath.Join(lower, "gone")); !os.IsNotExist(err) {
		t.Fatalf("deleted tree remains: %v", err)
	}
}

func TestApplyKeyBindsTarget(t *testing.T) {
	_, _, s := drillSubmission(t)
	k1, d1, _ := applyKey(s, "a")
	k2, d2, _ := applyKey(s, "b")
	if k1 != k2 || d1 == d2 || !strings.HasPrefix(k1, "staging-apply/sub-1/1") {
		t.Fatalf("keys %s %s digests %s %s", k1, k2, d1, d2)
	}
}

// RecordedApply reports nothing before an apply and the recorded outcome
// after it, so a later review can say the revision was already applied.
func TestRecordedApply(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	j := testJournal(t)
	if _, ok, err := RecordedApply(j, s.ID, s.Revision); ok || err != nil {
		t.Fatalf("before apply: ok=%v err=%v", ok, err)
	}
	if _, err := runApply(j, applyRequest(t, f, lower, s, lb), f); err != nil {
		t.Fatal(err)
	}
	res, ok, err := RecordedApply(j, s.ID, s.Revision)
	if !ok || err != nil || res.Outcome != OutcomeApplied || res.Applied != len(s.Changes) || !res.Replayed {
		t.Fatalf("after apply: %+v ok=%v err=%v", res, ok, err)
	}
	if _, ok, _ := RecordedApply(j, s.ID, s.Revision+1); ok {
		t.Fatal("another revision reported as applied")
	}
}

// A stale outcome is recorded and reported as such, not as an error.
func TestRecordedApplyStale(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	write(t, lower, "keep/a", "owner edit\n", 0o644)
	j := testJournal(t)
	if _, err := runApply(j, applyRequest(t, f, lower, s, lb), f); !errors.Is(err, ErrStale) {
		t.Fatalf("apply: %v", err)
	}
	res, ok, err := RecordedApply(j, s.ID, s.Revision)
	if !ok || err != nil || res.Outcome != OutcomeStale {
		t.Fatalf("recorded: %+v ok=%v err=%v", res, ok, err)
	}
}

// A pending apply (Core stopped mid-apply) is reported as incomplete.
func TestRecordedApplyPending(t *testing.T) {
	_, _, s, _ := drillLaunch(t)
	j := testJournal(t)
	key, digest, err := applyKey(s, applyTarget)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin(key, digest); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := RecordedApply(j, s.ID, s.Revision); !ok || !errors.Is(err, ErrIncomplete) {
		t.Fatalf("pending: ok=%v err=%v", ok, err)
	}
}

func TestSharedRejectsWholeMixedSubmission(t *testing.T) {
	f, lower, s, lb := drillLaunch(t)
	req := applyRequest(t, f, lower, s, lb)
	req.Shared = &SharedWrite{Digest: strings.Repeat("a", 64), Commit: func(func() error) error { t.Fatal("called commit"); return nil }}
	j := testJournal(t)
	if _, err := runApply(j, req, f); !errors.Is(err, ErrApproval) {
		t.Fatal(err)
	}
	if _, found, err := RecordedApply(j, s.ID, s.Revision); err != nil || found {
		t.Fatal(found, err)
	}
}

func TestSharedWriteJournalIsolation(t *testing.T) {
	lower, f, _, s, _, lb := twoSessions(t)
	req := applyRequest(t, f, lower, s, lb)
	j := testJournal(t)
	count := 0
	req.Shared = &SharedWrite{Digest: strings.Repeat("a", 64), Commit: func(write func() error) error { count++; return write() }}
	if res, err := runApply(j, req, f); err != nil || res.Applied != 1 {
		t.Fatal(res, err)
	}
	if res, err := runApply(j, req, f); err != nil || !res.Replayed || count != 1 {
		t.Fatal(res, count, err)
	}
	req.Shared.Digest = strings.Repeat("b", 64)
	if _, err := runApply(j, req, f); !errors.Is(err, journal.ErrConflict) {
		t.Fatal(err)
	}
	req.Shared = nil
	if _, err := runApply(j, req, f); !errors.Is(err, journal.ErrConflict) {
		t.Fatal(err)
	}
	if _, err := RecoverApply(j, req); !errors.Is(err, journal.ErrConflict) {
		t.Fatal(err)
	}
}

func TestSharedWriteRequiresActualWrite(t *testing.T) {
	lower, f, _, s, _, lb := twoSessions(t)
	req := applyRequest(t, f, lower, s, lb)
	req.Shared = &SharedWrite{Digest: strings.Repeat("a", 64), Commit: func(func() error) error { return nil }}
	if res, err := runApply(testJournal(t), req, f); !errors.Is(err, ErrApplyFailed) || res.Applied != 0 {
		t.Fatal(res, err)
	}
}
