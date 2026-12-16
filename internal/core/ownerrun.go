//go:build linux && amd64

package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// Owner-typed runs are recorded with these task and entry pack IDs: there
// is no task or entry pack behind them, only the owner's command.
const (
	ownerRunTask      = "owner-run"
	ownerRunEntryPack = "owner-typed"
)

// maxUsedRunKeys bounds the idempotency keys an OwnerRuns remembers. The
// oldest is forgotten first; keys are random per request, so only a
// deliberate replay of a very old request could reuse one.
const maxUsedRunKeys = 1024

// OwnerRuns starts runs the owner typed with `sb run` (owner decision
// 2026-12-16). Typing the command on the owner-only Core socket is the
// approval for that one run: each run gets its own session and one grant
// for exactly that target and profile. Both are held in memory only, and
// both are gone once the run returns: the grant is revoked and the session
// removed. Nothing about the approval survives a Core restart. The run
// record is stored like any other run.
//
// This is the interim approval path; the full approval process is still
// open (see the open questions).
type OwnerRuns struct {
	owner    string
	sessions *ownerSessions
	grants   *agentops.InMemoryPermissionGrantStore
	runner   *Runner
	now      func() time.Time

	mu       sync.Mutex
	used     map[string]struct{}
	usedList []string
}

// NewOwnerRuns wires owner-typed runs for ownerID, the principal Core
// authenticated on its socket. It refuses while agent sessions are blocked.
func NewOwnerRuns(s Sessions, ownerID string, targets *Targets, limits staging.SnapshotLimits, store RunStore) (*OwnerRuns, error) {
	if s.Blocked() || s.Launcher == nil {
		return nil, errors.Join(ErrSessionsBlocked, s.Err)
	}
	return newOwnerRuns(s, ownerID, targets, limits, store)
}

func newOwnerRuns(s Sessions, ownerID string, targets *Targets, limits staging.SnapshotLimits, store RunStore) (*OwnerRuns, error) {
	if ownerID == "" {
		return nil, ErrUnauthenticated
	}
	sessions := &ownerSessions{m: map[string]ManagedSession{}}
	grants := agentops.NewInMemoryPermissionGrantStore()
	authorizer, err := agentops.NewPermissionAuthorizer(grants)
	if err != nil {
		return nil, err
	}
	runner, err := NewRunner(s, fixedPrincipal(ownerID), sessions, targets, authorizer, limits, store)
	if err != nil {
		return nil, err
	}
	return &OwnerRuns{owner: ownerID, sessions: sessions, grants: grants, runner: runner,
		now: time.Now, used: map[string]struct{}{}}, nil
}

// Run starts one owner-typed run and waits for it. The record is stored by
// the Runner; a standard session's changes are kept for review whatever
// the outcome. Cancelling ctx stops the sandbox.
func (o *OwnerRuns) Run(ctx context.Context, req OwnerRunRequest) (OwnerRunResult, error) {
	if req.Key == "" {
		return OwnerRunResult{}, errors.New("a run needs an idempotency key")
	}
	if !o.useKey(req.Key) {
		return OwnerRunResult{}, ErrRunKeyUsed
	}
	if o.runner.sessions.Blocked() || o.runner.runProfile == nil {
		return OwnerRunResult{}, ErrSessionsBlocked
	}
	profile := sandbox.Profile(req.Profile)
	if _, err := sandbox.Settings(profile); err != nil {
		return OwnerRunResult{}, err
	}
	// The sandbox has no search path; refuse here, before a run record
	// exists, rather than in the launcher.
	if len(req.Command) == 0 || !filepath.IsAbs(req.Command[0]) || filepath.Clean(req.Command[0]) != req.Command[0] {
		return OwnerRunResult{}, fmt.Errorf("%w: give the program as a full path, for example /bin/sh", ErrRunCommandPath)
	}
	target, err := o.runner.targets.Resolve(req.Project, req.Target)
	if err != nil {
		return OwnerRunResult{}, err
	}
	sessionID, err := randomID("owner-run-")
	if err != nil {
		return OwnerRunResult{}, err
	}
	grantID, err := randomID("typed-")
	if err != nil {
		return OwnerRunResult{}, err
	}
	now := o.now().UTC()
	lifecycle, err := agentops.NewSessionLifecycle(sessionID, target.ProjectID, ownerRunTask, ownerRunEntryPack, now)
	if err != nil {
		return OwnerRunResult{}, err
	}
	for _, next := range []agentops.SessionState{agentops.SessionResolved, agentops.SessionPrepared, agentops.SessionRunning} {
		if err := lifecycle.Transition(next, now, "owner typed sb run"); err != nil {
			return OwnerRunResult{}, err
		}
	}
	o.sessions.put(ManagedSession{Lifecycle: lifecycle, OwnerID: o.owner})
	// The session and grant go once the run returns, also if it was
	// cancelled; the cleanup must not itself be cancelled.
	cleanup := context.WithoutCancel(ctx)
	defer o.sessions.remove(sessionID)
	err = o.grants.Add(cleanup, agentops.PermissionGrant{
		GrantID: grantID, SessionID: sessionID, ProjectID: target.ProjectID,
		Resource:            agentops.PermissionResource{Kind: "project_target", ID: target.TargetID},
		Operation:           agentops.PermissionSandboxRun,
		ConfigurationDigest: RunConfigurationDigest(target.Path, string(profile)),
		ApprovedAt:          now,
	})
	if err != nil {
		return OwnerRunResult{}, err
	}
	rec, runErr := o.runner.Run(ctx, RunRequest{SessionID: sessionID, TargetID: target.TargetID,
		Profile: profile, Command: req.Command, Stdout: req.Stdout, Stderr: req.Stderr})
	if err := o.grants.Revoke(cleanup, sessionID, target.ProjectID, grantID); err != nil {
		runErr = errors.Join(runErr, fmt.Errorf("revoking the run's grant: %w", err))
	}
	return ownerResult(rec), runErr
}

// useKey marks key used and reports whether it was new.
func (o *OwnerRuns) useKey(key string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if _, ok := o.used[key]; ok {
		return false
	}
	if len(o.usedList) >= maxUsedRunKeys {
		delete(o.used, o.usedList[0])
		o.usedList = o.usedList[1:]
	}
	o.used[key] = struct{}{}
	o.usedList = append(o.usedList, key)
	return true
}

func ownerResult(rec RunRecord) OwnerRunResult {
	res := OwnerRunResult{RunID: rec.RunID, SessionID: rec.SessionID, GrantID: rec.GrantID,
		Started:  rec.Result.Unit != "",
		ExitCode: rec.Result.ExitCode, Signal: int(rec.Result.Signal),
		Enforcement: string(rec.Label.Level), Reasons: rec.Label.Reasons}
	if rec.Result.DiskBreach != nil {
		res.DiskBreach = rec.Result.DiskBreach.String()
	}
	if rec.Changes != nil {
		res.Changes = rec.Changes.Changes()
	}
	return res
}

func randomID(prefix string) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b[:]), nil
}

type fixedPrincipal string

func (p fixedPrincipal) CurrentPrincipal(context.Context) (Principal, error) {
	return Principal{ID: string(p)}, nil
}

// ownerSessions holds owner-typed run sessions in memory. The Runner's
// permission watcher reads it from another goroutine.
type ownerSessions struct {
	mu sync.Mutex
	m  map[string]ManagedSession
}

func (s *ownerSessions) GetManagedSession(_ context.Context, id string) (ManagedSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ms, ok := s.m[id]
	if !ok {
		return ManagedSession{}, ErrSessionMissing
	}
	return ms, nil
}

func (s *ownerSessions) put(ms ManagedSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[ms.Lifecycle.SessionID] = ms
}

func (s *ownerSessions) remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, id)
}

func (s *ownerSessions) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.m)
}
