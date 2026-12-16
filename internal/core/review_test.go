//go:build linux && amd64

package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

type reviewFixture struct {
	reviews   *Reviews
	store     *memRunStore
	originals string
	folder    sandbox.SessionFolder
	run       StoredRun
}

const reviewRunID = "0123456789abcdef"

// newReviewFixture records a launch base of originals (a.txt, b.txt), then
// leaves an ended run whose changes edit a.txt and add c.txt.
func newReviewFixture(t *testing.T) *reviewFixture {
	t.Helper()
	f := &reviewFixture{store: &memRunStore{}, originals: t.TempDir()}
	for name, body := range map[string]string{"a.txt": "one", "b.txt": "two"} {
		if err := os.WriteFile(filepath.Join(f.originals, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	targets, err := NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := targets.Register("project-1", "target-1", f.originals); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	lb, err := staging.RecordLaunchBase(f.originals, staging.LaunchIdentity{Session: "session-1", Project: "project-1",
		Task: "task-1", Target: "target-1"}, staging.SnapshotLimits{MaxEntries: 100, MaxBytes: 1 << 20}, started)
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := os.Chmod(work, 0o700); err != nil {
		t.Fatal(err)
	}
	if f.folder, err = sandbox.NewSessionFolder(work); err != nil {
		t.Fatal(err)
	}
	up := f.folder.Changes()
	if err := os.WriteFile(filepath.Join(up, "a.txt"), []byte("one, edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(up, "c.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Deletions are overlay whiteouts (0/0 character devices), which need
	// CAP_MKNOD; staging's own tests cover them with a fake overlay.
	ended := started.Add(time.Minute)
	f.run = StoredRun{RunID: reviewRunID, PrincipalID: "uid:1000", SessionID: "session-1", ProjectID: "project-1",
		TaskID: "task-1", TargetID: "target-1", Profile: "standard", State: RunEnded, Work: work,
		FolderID: f.folder.ID, LaunchBase: &lb, StartedAt: started, EndedAt: &ended}
	if err := f.store.Put(f.run); err != nil {
		t.Fatal(err)
	}
	f.reviews, err = NewReviews(work, "uid:1000", targets, f.store, filepath.Join(t.TempDir(), "apply"),
		staging.Limits{MaxEntries: 100, MaxFileBytes: 1 << 20, MaxTotalBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Review lists the changes and a short digest, and writes nothing.
func TestReviewListsChangesAndDigest(t *testing.T) {
	f := newReviewFixture(t)
	res, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, c := range res.Changes {
		kinds[c.Path] = c.Kind
	}
	if kinds["a.txt"] != "modified" || kinds["c.txt"] != "added" {
		t.Fatalf("changes = %+v", res.Changes)
	}
	if len(res.Digest) != ShortDigestLen || res.Git || len(res.Stale) > 0 || res.Applied != nil {
		t.Fatalf("review = %+v", res)
	}
	if res.Path != f.originals || res.Project != "project-1" || res.Target != "target-1" {
		t.Fatalf("review = %+v", res)
	}
	again, err := f.reviews.Review(reviewRunID)
	if err != nil || again.Digest != res.Digest {
		t.Fatalf("second review digest %q, err %v; want %q", again.Digest, err, res.Digest)
	}
	if got := readFile(t, filepath.Join(f.originals, "a.txt")); got != "one" {
		t.Fatalf("review wrote originals: a.txt = %q", got)
	}
}

// Typing the digest applies exactly those changes once; a second apply
// replays the recorded outcome and a later review reports it.
func TestApplyWithDigestWritesOnce(t *testing.T) {
	f := newReviewFixture(t)
	rev, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := f.reviews.Apply(reviewRunID, rev.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != staging.OutcomeApplied || res.Applied != res.Total || res.Replayed {
		t.Fatalf("apply = %+v", res)
	}
	if !filepath.IsAbs(res.Evidence) {
		t.Fatalf("evidence %q is not a full path", res.Evidence)
	}
	if got := readFile(t, filepath.Join(f.originals, "a.txt")); got != "one, edited" {
		t.Fatalf("a.txt = %q", got)
	}
	if got := readFile(t, filepath.Join(f.originals, "c.txt")); got != "new" {
		t.Fatalf("c.txt = %q", got)
	}
	again, err := f.reviews.Apply(reviewRunID, rev.Digest)
	if err != nil || !again.Replayed || again.Outcome != staging.OutcomeApplied {
		t.Fatalf("second apply = %+v, %v", again, err)
	}
	after, err := f.reviews.Review(reviewRunID)
	if err != nil || after.Applied == nil || after.Digest != "" {
		t.Fatalf("review after apply = %+v, %v", after, err)
	}
}

func TestApplyRefusesWrongDigest(t *testing.T) {
	f := newReviewFixture(t)
	for _, d := range []string{"", "abc", "ABCDEF012345", "zzzzzzzzzzzz", "000000000000", strings.Repeat("0", 65)} {
		if _, err := f.reviews.Apply(reviewRunID, d); err == nil {
			t.Fatalf("digest %q accepted", d)
		}
	}
	if got := readFile(t, filepath.Join(f.originals, "a.txt")); got != "one" {
		t.Fatalf("a.txt = %q", got)
	}
}

// Changes made after review change the digest: the owner reviews again.
func TestApplyRefusesChangesMadeAfterReview(t *testing.T) {
	f := newReviewFixture(t)
	rev, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.folder.Changes(), "c.txt"), []byte("swapped"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.reviews.Apply(reviewRunID, rev.Digest); !errors.Is(err, ErrDigestMismatch) {
		t.Fatalf("err = %v, want ErrDigestMismatch", err)
	}
	if _, err := os.Lstat(filepath.Join(f.originals, "c.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("c.txt written: %v", err)
	}
}

// An original that moved on since launch is reported and blocks apply.
func TestReviewReportsStaleOriginals(t *testing.T) {
	f := newReviewFixture(t)
	rev, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.originals, "a.txt"), []byte("owner edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	stale, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale.Stale) != 1 || stale.Stale[0] != "a.txt" || stale.Digest != "" {
		t.Fatalf("review = %+v", stale)
	}
	if _, err := f.reviews.Apply(reviewRunID, rev.Digest); !errors.Is(err, ErrNotApplicable) {
		t.Fatalf("err = %v, want ErrNotApplicable", err)
	}
	if got := readFile(t, filepath.Join(f.originals, "a.txt")); got != "owner edit" {
		t.Fatalf("a.txt = %q", got)
	}
}

// A target that became a Git project is refused; Git work goes through the
// Repository Manager.
func TestReviewRefusesGitTarget(t *testing.T) {
	f := newReviewFixture(t)
	rev, err := f.reviews.Review(reviewRunID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(f.originals, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := f.reviews.Review(reviewRunID)
	if err == nil && (!res.Git || res.Digest != "") {
		t.Fatalf("review = %+v", res)
	}
	if _, err := f.reviews.Apply(reviewRunID, rev.Digest); err == nil {
		t.Fatal("apply into a Git target succeeded")
	}
	if got := readFile(t, filepath.Join(f.originals, "a.txt")); got != "one" {
		t.Fatalf("a.txt = %q", got)
	}
}

func TestReviewRefusesRunsThatCannotBeReviewed(t *testing.T) {
	f := newReviewFixture(t)
	if _, err := f.reviews.Review("ffffffffffffffff"); !errors.Is(err, ErrUnknownRun) {
		t.Fatalf("unknown run: %v", err)
	}
	if _, err := f.reviews.Review("../etc"); !errors.Is(err, ErrUnknownRun) {
		t.Fatalf("bad id: %v", err)
	}
	running := f.run
	running.State = RunRunning
	running.EndedAt = nil
	if err := f.store.Put(running); err != nil {
		t.Fatal(err)
	}
	if _, err := f.reviews.Review(reviewRunID); !errors.Is(err, ErrNotReviewable) {
		t.Fatalf("running: %v", err)
	}
	other := f.run
	other.Work = t.TempDir()
	if err := f.store.Put(other); err != nil {
		t.Fatal(err)
	}
	if _, err := f.reviews.Review(reviewRunID); !errors.Is(err, ErrNotReviewable) {
		t.Fatalf("other work folder: %v", err)
	}
}

// A session folder in use (the session is still running) is not reviewed.
func TestReviewRefusesFolderInUse(t *testing.T) {
	f := newReviewFixture(t)
	lock, err := f.folder.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	if _, err := f.reviews.Review(reviewRunID); !errors.Is(err, ErrNotReviewable) {
		t.Fatalf("err = %v", err)
	}
}

// The submission's actor is the run, never the owner who approves it.
func TestRunMetaActorIsTheRun(t *testing.T) {
	f := newReviewFixture(t)
	m := runMeta(f.run)
	if m.Actor != "run:"+reviewRunID || m.Actor == f.reviews.owner || !m.Created.Equal(*f.run.EndedAt) {
		t.Fatalf("meta = %+v", m)
	}
	if _, err := NewReviews(f.reviews.work, "", f.reviews.targets, f.store, filepath.Join(t.TempDir(), "a"), f.reviews.limits); err == nil {
		t.Fatal("empty owner accepted")
	}
	if _, err := NewReviews(f.reviews.work, "uid:1", f.reviews.targets, f.store, "rel/apply", f.reviews.limits); err == nil {
		t.Fatal("relative apply folder accepted")
	}
}
