//go:build linux && amd64

package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

type ownerFixture struct {
	runs   *OwnerRuns
	store  *memRunStore
	target Target
	// during is called while the sandbox "runs".
	during func(ctx context.Context, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error)
	calls  []sandbox.ProfileLaunch
}

func newOwnerFixture(t *testing.T) *ownerFixture {
	t.Helper()
	f := &ownerFixture{store: &memRunStore{}}
	targets, err := NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if f.target, err = targets.Register("project-1", "target-1", dir); err != nil {
		t.Fatal(err)
	}
	f.runs, err = newOwnerRuns(Sessions{Ready: &sandbox.Readiness{}}, "uid:1000", targets,
		staging.SnapshotLimits{MaxEntries: 1000, MaxBytes: 1 << 20}, f.store)
	if err != nil {
		t.Fatal(err)
	}
	f.runs.runner.recheck = func() (<-chan time.Time, func()) { return nil, func() {} }
	f.runs.runner.runProfile = func(ctx context.Context, _ *sandbox.Readiness, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error) {
		f.calls = append(f.calls, pl)
		var changes *sandbox.SessionFolder
		if pl.OnSessionFolder != nil {
			sf := sandbox.SessionFolder{Work: "/work", ID: "00112233445566ff"}
			if err := pl.OnSessionFolder(sf); err != nil {
				return sandbox.ProfileResult{}, err
			}
			changes = &sf
		}
		res := sandbox.ProfileResult{
			Result:  sandbox.Result{Unit: "switchboard-test.scope", UnitResult: "success", ExitCode: 3},
			Label:   sandbox.Label{Level: sandbox.PartlyEnforced, Reasons: []string{"test"}},
			Changes: changes,
		}
		if f.during != nil {
			r, err := f.during(ctx, pl)
			r.Changes = changes
			return r, err
		}
		return res, nil
	}
	return f
}

func ownerReq(key string, p sandbox.Profile) OwnerRunRequest {
	return OwnerRunRequest{Key: key, Project: "project-1", Target: "target-1", Profile: string(p),
		Command: []string{"/bin/true", "x"}}
}

// liveGrants lists the grants for a session that are not revoked.
func (f *ownerFixture) liveGrants(t *testing.T, sessionID string) []agentops.PermissionGrant {
	t.Helper()
	all, err := f.runs.grants.List(context.Background(), sessionID, "project-1")
	if err != nil {
		t.Fatal(err)
	}
	var live []agentops.PermissionGrant
	for _, g := range all {
		if g.RevokedAt.IsZero() {
			live = append(live, g)
		}
	}
	return live
}

// Typing the run approves exactly that target and profile for one session;
// the grant is revoked and the session removed once it returns.
func TestOwnerRunGrantsExactlyOneRun(t *testing.T) {
	f := newOwnerFixture(t)
	var sessionID string
	f.during = func(ctx context.Context, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error) {
		if f.runs.sessions.count() != 1 {
			t.Errorf("sessions during run = %d, want 1", f.runs.sessions.count())
		}
		for id := range f.runs.sessions.m {
			sessionID = id
		}
		live := f.liveGrants(t, sessionID)
		if len(live) != 1 {
			t.Fatalf("live grants = %d, want 1", len(live))
		}
		g := live[0]
		if g.Resource.ID != "target-1" || g.Operation != agentops.PermissionSandboxRun ||
			g.ConfigurationDigest != RunConfigurationDigest(f.target.Path, string(sandbox.ProfileStandard)) {
			t.Errorf("grant is not exact: %+v", g)
		}
		return sandbox.ProfileResult{Result: sandbox.Result{Unit: "switchboard-test.scope", ExitCode: 3},
			Label: sandbox.Label{Level: sandbox.PartlyEnforced, Reasons: []string{"test"}}}, nil
	}
	res, err := f.runs.Run(context.Background(), ownerReq("key-1", sandbox.ProfileStandard))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || f.calls[0].Work != f.target.Path || !slices.Equal(f.calls[0].Command, []string{"/bin/true", "x"}) {
		t.Fatalf("sandbox calls = %+v", f.calls)
	}
	if res.SessionID != sessionID || res.RunID == "" || res.GrantID == "" || !res.Started || res.ExitCode != 3 ||
		res.Enforcement != string(sandbox.PartlyEnforced) || res.Changes != (sandbox.SessionFolder{Work: "/work", ID: "00112233445566ff"}).Changes() {
		t.Fatalf("result = %+v", res)
	}
	if f.runs.sessions.count() != 0 {
		t.Error("session must be removed after the run")
	}
	if live := f.liveGrants(t, sessionID); len(live) != 0 {
		t.Errorf("grant must be revoked after the run: %+v", live)
	}
	runs, _ := f.store.List()
	if len(runs) != 1 || runs[0].State != RunEnded || runs[0].TaskID != ownerRunTask ||
		runs[0].PrincipalID != "uid:1000" || runs[0].GrantID != res.GrantID {
		t.Fatalf("stored runs = %+v", runs)
	}
}

// One typed command is one approval: the same request cannot start a
// second run.
func TestOwnerRunRefusesRepeatedKey(t *testing.T) {
	f := newOwnerFixture(t)
	if _, err := f.runs.Run(context.Background(), ownerReq("key-1", sandbox.ProfileReadOnly)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.runs.Run(context.Background(), ownerReq("key-1", sandbox.ProfileReadOnly)); !errors.Is(err, ErrRunKeyUsed) {
		t.Fatalf("repeat err = %v, want ErrRunKeyUsed", err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("sandbox ran %d times, want 1", len(f.calls))
	}
	if _, err := f.runs.Run(context.Background(), OwnerRunRequest{Project: "project-1", Target: "target-1",
		Profile: string(sandbox.ProfileReadOnly), Command: []string{"/bin/true"}}); err == nil {
		t.Fatal("a run without a key must be refused")
	}
}

func TestOwnerRunKeysAreBounded(t *testing.T) {
	f := newOwnerFixture(t)
	for i := 0; i <= maxUsedRunKeys; i++ {
		if !f.runs.useKey(fmt.Sprint("k", i)) {
			t.Fatalf("key %d refused", i)
		}
	}
	if len(f.runs.used) != maxUsedRunKeys || len(f.runs.usedList) != maxUsedRunKeys {
		t.Fatalf("remembered %d/%d keys, want %d", len(f.runs.used), len(f.runs.usedList), maxUsedRunKeys)
	}
	if f.runs.useKey(fmt.Sprint("k", maxUsedRunKeys)) {
		t.Fatal("a recent key must still be refused")
	}
}

func TestOwnerRunRefusesUnknownTargetOrProfile(t *testing.T) {
	f := newOwnerFixture(t)
	req := ownerReq("key-1", sandbox.ProfileReadOnly)
	req.Target = "target-2"
	if _, err := f.runs.Run(context.Background(), req); err == nil {
		t.Fatal("unknown target must be refused")
	}
	req = ownerReq("key-2", "made-up")
	if _, err := f.runs.Run(context.Background(), req); err == nil {
		t.Fatal("unknown profile must be refused")
	}
	for i, cmd := range [][]string{{"sh", "-c", "true"}, {"bin/true"}, {"/bin/../bin/true"}, {""}} {
		req = ownerReq(fmt.Sprint("path-", i), sandbox.ProfileReadOnly)
		req.Command = cmd
		if _, err := f.runs.Run(context.Background(), req); !errors.Is(err, ErrRunCommandPath) {
			t.Errorf("command %q: err = %v, want ErrRunCommandPath", cmd, err)
		}
	}
	if len(f.calls) != 0 || f.runs.sessions.count() != 0 || len(f.store.puts) != 0 {
		t.Fatalf("refused runs left state: calls=%d sessions=%d puts=%d", len(f.calls), f.runs.sessions.count(), len(f.store.puts))
	}
}

// A cancelled run (the client went away) still revokes its grant and
// removes its session; a standard session's changes are reported.
func TestOwnerRunCancelledStillCleansUp(t *testing.T) {
	f := newOwnerFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	var sessionID string
	f.during = func(runCtx context.Context, _ sandbox.ProfileLaunch) (sandbox.ProfileResult, error) {
		for id := range f.runs.sessions.m {
			sessionID = id
		}
		cancel()
		<-runCtx.Done()
		return sandbox.ProfileResult{Result: sandbox.Result{ExitCode: -1, Signal: 9},
			Label: sandbox.Label{Level: sandbox.PartlyEnforced}}, runCtx.Err()
	}
	res, err := f.runs.Run(ctx, ownerReq("key-1", sandbox.ProfileStandard))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if res.Changes == "" || res.Signal != 9 {
		t.Fatalf("result = %+v, want kept changes and the signal", res)
	}
	if f.runs.sessions.count() != 0 {
		t.Error("session must be removed after a cancelled run")
	}
	if live := f.liveGrants(t, sessionID); len(live) != 0 {
		t.Errorf("grant must be revoked after a cancelled run: %+v", live)
	}
}

func TestNewOwnerRunsRefusesBlockedSessions(t *testing.T) {
	targets, err := NewTargets(func(...string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	limits := staging.SnapshotLimits{MaxEntries: 1, MaxBytes: 1}
	why := errors.New("canary failed")
	if _, err := NewOwnerRuns(Sessions{Err: why}, "uid:1", targets, limits, &memRunStore{}); !errors.Is(err, ErrSessionsBlocked) || !errors.Is(err, why) {
		t.Fatalf("err = %v, want ErrSessionsBlocked with the reason", err)
	}
	// Ready but with no verified launcher is blocked too.
	if _, err := NewOwnerRuns(Sessions{Ready: &sandbox.Readiness{}}, "uid:1", targets, limits, &memRunStore{}); !errors.Is(err, ErrSessionsBlocked) {
		t.Fatalf("err = %v, want ErrSessionsBlocked", err)
	}
	if _, err := newOwnerRuns(Sessions{Ready: &sandbox.Readiness{}}, "", targets, limits, &memRunStore{}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("err = %v, want ErrUnauthenticated", err)
	}
}
