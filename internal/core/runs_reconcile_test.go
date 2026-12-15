//go:build linux && amd64

package core

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
)

// countingStore counts Puts, so a second reconcile can be shown to write
// nothing.
type countingStore struct {
	RunStore
	puts int
}

func (c *countingStore) Put(r StoredRun) error { c.puts++; return c.RunStore.Put(r) }

var reconcileNow = func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }

func newChangedFolder(t *testing.T, work string) sandbox.SessionFolder {
	t.Helper()
	sf, err := sandbox.NewSessionFolder(work)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sf.Changes(), "edited.txt"), []byte("agent work"), 0o600); err != nil {
		t.Fatal(err)
	}
	return sf
}

// Regression test 7: a standard session whose Core crashed while it ran.
// The record is still "running" and the session folder holds changes.
// Reconcile marks it abandoned, says the changes are kept, and removes
// nothing. Running it again changes nothing (regression test 10).
func TestReconcileCrashedStandardSessionKeepsChanges(t *testing.T) {
	work := t.TempDir()
	if err := os.Chmod(work, 0o700); err != nil {
		t.Fatal(err)
	}
	fs, _ := openTestRunStore(t)
	store := &countingStore{RunStore: fs}

	crashed := newChangedFolder(t, work)
	locked := newChangedFolder(t, work)
	unrecorded := newChangedFolder(t, work)
	hold, err := locked.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Release()

	start := reconcileNow().Add(-time.Hour)
	end := start.Add(time.Minute)
	runs := []StoredRun{
		{RunID: "0000000000000001", SessionID: "s-crashed", State: RunRunning, Work: work, FolderID: crashed.ID, StartedAt: start},
		{RunID: "0000000000000002", SessionID: "s-locked", State: RunRunning, Work: work, FolderID: locked.ID, StartedAt: start},
		{RunID: "0000000000000003", SessionID: "s-ended", State: RunEnded, Work: work, FolderID: "00000000000000ee", StartedAt: start, EndedAt: &end},
		{RunID: "0000000000000004", SessionID: "s-missing", State: RunRunning, Work: work, FolderID: "00000000000000dd", StartedAt: start},
		{RunID: "0000000000000005", SessionID: "s-preparing", State: RunPreparing, StartedAt: start},
		{RunID: "0000000000000006", SessionID: "s-other", State: RunRunning, Work: "/elsewhere", FolderID: "00000000000000cc", StartedAt: start},
	}
	for _, r := range runs {
		if err := fs.Put(r); err != nil {
			t.Fatal(err)
		}
	}

	var findings []RunRecovery
	audit := func(r RunRecovery) { findings = append(findings, r) }
	if err := ReconcileRuns(store, work, reconcileNow, audit); err != nil {
		t.Fatal(err)
	}
	want := []RunRecovery{
		{RunID: "0000000000000001", SessionID: "s-crashed", FolderID: crashed.ID, State: RunAbandoned, Recovery: RecoveryChangesKept},
		{RunID: "0000000000000002", SessionID: "s-locked", FolderID: locked.ID, State: RunRunning, Recovery: RecoveryInUse},
		{RunID: "0000000000000004", SessionID: "s-missing", FolderID: "00000000000000dd", State: RunAbandoned, Recovery: RecoveryFolderMissing},
		{RunID: "0000000000000005", SessionID: "s-preparing", State: RunAbandoned, Recovery: RecoveryNoFolder},
		{RunID: "0000000000000006", SessionID: "s-other", FolderID: "00000000000000cc", State: RunAbandoned, Recovery: RecoveryOtherWork},
		{FolderID: unrecorded.ID, Recovery: RecoveryUnrecordedKept},
	}
	if !reflect.DeepEqual(findings, want) {
		t.Fatalf("findings:\n got %#v\nwant %#v", findings, want)
	}
	if store.puts != 4 {
		t.Fatalf("want 4 records updated, got %d", store.puts)
	}

	after, err := fs.List()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]StoredRun{}
	for _, r := range after {
		byID[r.RunID] = r
	}
	c := byID["0000000000000001"]
	if c.State != RunAbandoned || c.RecoveredAt == nil || !c.RecoveredAt.Equal(reconcileNow()) || c.FolderID != crashed.ID {
		t.Fatalf("crashed run: %#v", c)
	}
	// Negative controls: the locked run and the ended run are untouched.
	if byID["0000000000000002"].State != RunRunning || byID["0000000000000002"].RecoveredAt != nil {
		t.Fatalf("a locked folder's run must stay running: %#v", byID["0000000000000002"])
	}
	if e := byID["0000000000000003"]; e.State != RunEnded || e.Recovery != "" {
		t.Fatalf("an ended run must not be touched: %#v", e)
	}
	// Nothing was removed: every folder and its changes are still there.
	for _, sf := range []sandbox.SessionFolder{crashed, locked, unrecorded} {
		data, err := os.ReadFile(filepath.Join(sf.Changes(), "edited.txt"))
		if err != nil || string(data) != "agent work" {
			t.Fatalf("changes in %s must be kept: %q %v", sf.ID, data, err)
		}
	}
	// The crashed folder is free again for review (reconcile dropped its
	// check lock).
	l, err := crashed.Lock()
	if err != nil {
		t.Fatalf("reconcile must not keep the folder locked: %v", err)
	}
	l.Release()

	// Regression test 10: a second reconcile writes nothing and reaches
	// the same records.
	store.puts = 0
	findings = nil
	if err := ReconcileRuns(store, work, reconcileNow, audit); err != nil {
		t.Fatal(err)
	}
	if store.puts != 0 {
		t.Fatalf("a repeated reconcile must not write: %d puts", store.puts)
	}
	again, err := fs.List()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again, after) {
		t.Fatal("a repeated reconcile must not change any record")
	}
	wantAgain := []RunRecovery{want[1], want[5]}
	if !reflect.DeepEqual(findings, wantAgain) {
		t.Fatalf("only the still-locked run and the unrecorded folder report again:\n got %#v", findings)
	}
}

func TestReconcileRefusesUnreadableStore(t *testing.T) {
	fs, dir := openTestRunStore(t)
	if err := os.WriteFile(filepath.Join(dir, "0000000000000001.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	err := ReconcileRuns(fs, "", reconcileNow, func(RunRecovery) { called = true })
	if err == nil || called {
		t.Fatalf("an unreadable store must fail reconcile before anything is reported: %v", err)
	}
}

type failingPut struct{ RunStore }

func (failingPut) Put(StoredRun) error { return errors.New("disk full") }

func TestReconcileReportsFailedUpdate(t *testing.T) {
	fs, _ := openTestRunStore(t)
	if err := fs.Put(StoredRun{RunID: "0000000000000001", State: RunPreparing}); err != nil {
		t.Fatal(err)
	}
	var findings []RunRecovery
	err := ReconcileRuns(failingPut{fs}, "", reconcileNow, func(r RunRecovery) { findings = append(findings, r) })
	if err == nil || len(findings) != 0 {
		t.Fatalf("a run that could not be marked must be an error, not reported as done: %v %v", err, findings)
	}
}

type brokenList struct{ RunStore }

func (brokenList) List() ([]StoredRun, error) { return nil, errors.New("damaged") }

// A reconcile that fails blocks sessions; one that succeeds leaves them
// ready (negative control).
func TestSessionsReconcileBlocksOnFailure(t *testing.T) {
	work := t.TempDir()
	if err := os.Chmod(work, 0o700); err != nil {
		t.Fatal(err)
	}
	fs, _ := openTestRunStore(t)
	ok := Sessions{Work: work, Ready: &sandbox.Readiness{}}
	if err := ok.Reconcile(fs, reconcileNow, func(RunRecovery) {}); err != nil || ok.Blocked() {
		t.Fatalf("a clean reconcile must leave sessions ready: %v", err)
	}
	bad := Sessions{Work: work, Ready: &sandbox.Readiness{}}
	if err := bad.Reconcile(brokenList{fs}, reconcileNow, func(RunRecovery) {}); err == nil || !bad.Blocked() || bad.Err == nil {
		t.Fatalf("a failed reconcile must block sessions: %v", err)
	}
}
