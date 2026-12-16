//go:build linux && amd64

package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// ErrSessionsBlocked refuses a run while Core has agent sessions blocked
// (the startup checks did not pass or the work folder was refused).
var ErrSessionsBlocked = errors.New("agent sessions are blocked; refusing to run")

// ErrRunRevoked ends a running sandbox whose session or sandbox.run grant
// no longer holds, or whose permission could not be rechecked.
var ErrRunRevoked = errors.New("run stopped: permission no longer granted")

// recheckEvery is how often a running sandbox's permission is rechecked.
const recheckEvery = time.Second

// ManagedSessionSource resolves a session from Core-owned state.
// ManagedSessionRepository satisfies it. Implementations must be safe for
// concurrent use: Core rechecks a running sandbox's session from another
// goroutine.
type ManagedSessionSource interface {
	GetManagedSession(ctx context.Context, sessionID string) (ManagedSession, error)
}

// RunRequest is what an agent operation may ask for. It names the session
// and the target by ID and picks one of the fixed sandbox profiles. It has
// no host path and no project: Core takes the project, task and folder from
// its own records, so an agent cannot point a run at another folder.
//
// The command runs on the local machine inside the sandbox. Remote
// inference the agent uses is external to this machine and is not
// sandboxed by it.
type RunRequest struct {
	SessionID string
	TargetID  string
	Profile   sandbox.Profile
	Command   []string // Command[0] absolute inside the sandbox
	Env       map[string]string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
}

// RunRecord is what Core records about one run: who asked, what ran where,
// under which grant, with what enforcement level and outcome.
type RunRecord struct {
	RunID       string // the durable record's ID; empty if nothing was stored
	PrincipalID string
	SessionID   string
	ProjectID   string
	TaskID      string
	TargetID    string
	Profile     sandbox.Profile
	GrantID     string
	StartedAt   time.Time
	EndedAt     time.Time
	Result      sandbox.Result // unit, exit code or signal, systemd result, disk breach
	Label       sandbox.Label
	// LaunchBase is the snapshot of the target taken before a standard
	// session starts; staging seals and applies against it.
	LaunchBase *staging.LaunchBase
	// Changes is a standard session's kept changes folder, for review.
	Changes *sandbox.SessionFolder
	Err     string
}

// Runner is the only path from an agent operation to the Sandbox Manager.
// It resolves the principal, session and target from Core state, checks an
// exact sandbox.run grant, records the launch base for a session that keeps
// changes, and starts the sandbox with Core's verified launcher.
type Runner struct {
	sessions   Sessions
	principals AuthenticatedPrincipalSource
	source     ManagedSessionSource
	targets    *Targets
	authorizer *agentops.PermissionAuthorizer
	limits     staging.SnapshotLimits
	store      RunStore
	now        func() time.Time
	runProfile func(ctx context.Context, ready *sandbox.Readiness, pl sandbox.ProfileLaunch) (sandbox.ProfileResult, error)
	recordBase func(originals string, id staging.LaunchIdentity, limits staging.SnapshotLimits, now time.Time) (staging.LaunchBase, error)
	// recheck returns the ticks on which a running sandbox's permission is
	// checked again, and a stop function.
	recheck func() (<-chan time.Time, func())
}

// NewRunner wires the run path. Every argument is required.
func NewRunner(s Sessions, principals AuthenticatedPrincipalSource, source ManagedSessionSource,
	targets *Targets, authorizer *agentops.PermissionAuthorizer, limits staging.SnapshotLimits, store RunStore) (*Runner, error) {
	if principals == nil || source == nil || targets == nil || authorizer == nil || store == nil {
		return nil, errors.New("runner needs principals, sessions, targets, an authorizer and a run store")
	}
	if limits.MaxEntries <= 0 || limits.MaxBytes <= 0 {
		return nil, errors.New("snapshot limits must be positive")
	}
	r := &Runner{sessions: s, principals: principals, source: source, targets: targets,
		authorizer: authorizer, limits: limits, store: store, now: time.Now, recordBase: staging.RecordLaunchBase,
		recheck: func() (<-chan time.Time, func()) {
			t := time.NewTicker(recheckEvery)
			return t.C, t.Stop
		}}
	if s.Launcher != nil {
		r.runProfile = s.Launcher.RunProfile
	}
	return r, nil
}

// Run starts one command for the session. A denied or unresolvable request
// never reaches the sandbox. The record is returned also on error, as far
// as it got.
//
// An authorized run is recorded durably before anything else happens: as
// preparing before the launch base is taken, and as running, with the
// launch base and the session folder, before the sandbox starts. A run
// that cannot be recorded does not start. After a Core crash, startup
// reconcile finds the record and keeps the changes (ReconcileRuns).
func (r *Runner) Run(ctx context.Context, req RunRequest) (RunRecord, error) {
	rec := RunRecord{SessionID: req.SessionID, TargetID: req.TargetID, Profile: req.Profile}
	fail := func(err error) (RunRecord, error) {
		rec.Err = err.Error()
		return rec, err
	}
	if r.sessions.Blocked() || r.runProfile == nil {
		return fail(ErrSessionsBlocked)
	}
	principal, err := r.principals.CurrentPrincipal(ctx)
	if err != nil || principal.ID == "" {
		return fail(ErrUnauthenticated)
	}
	rec.PrincipalID = principal.ID
	ms, err := r.source.GetManagedSession(ctx, req.SessionID)
	if err != nil {
		return fail(fmt.Errorf("%w: %v", ErrSessionMissing, err))
	}
	if ms.Lifecycle.SessionID != req.SessionID || ms.OwnerID != principal.ID {
		return fail(ErrNotAuthorized)
	}
	session := ms.Lifecycle
	rec.ProjectID, rec.TaskID = session.ProjectID, session.TaskID
	settings, err := sandbox.Settings(req.Profile)
	if err != nil {
		return fail(err)
	}
	target, err := r.targets.Resolve(session.ProjectID, req.TargetID)
	if err != nil {
		return fail(err)
	}
	request := agentops.AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:            agentops.PermissionResource{Kind: "project_target", ID: target.TargetID},
		Operation:           agentops.PermissionSandboxRun,
		ConfigurationDigest: RunConfigurationDigest(target.Path, string(req.Profile)),
	}
	var stored *StoredRun
	decision, err := r.authorizer.Execute(ctx, session, request, func(ctx context.Context) error {
		rec.StartedAt = r.now().UTC()
		id, err := newRunID()
		if err != nil {
			return err
		}
		stored = &StoredRun{
			RunID: id, PrincipalID: rec.PrincipalID, SessionID: session.SessionID,
			ProjectID: session.ProjectID, TaskID: session.TaskID, TargetID: target.TargetID,
			Profile: string(req.Profile), State: RunPreparing, StartedAt: rec.StartedAt,
		}
		if err := r.store.Put(*stored); err != nil {
			stored = nil
			return fmt.Errorf("recording run: %w", err)
		}
		rec.RunID = id
		if settings.Changes == sandbox.ChangesOnDisk {
			lb, err := r.recordBase(target.Path, staging.LaunchIdentity{
				Session: session.SessionID, Project: session.ProjectID,
				Task: session.TaskID, Target: target.TargetID,
			}, r.limits, rec.StartedAt)
			if err != nil {
				return fmt.Errorf("launch base: %w", err)
			}
			rec.LaunchBase = &lb
		}
		running := *stored
		running.State, running.LaunchBase = RunRunning, rec.LaunchBase
		pl := sandbox.ProfileLaunch{
			Profile: req.Profile, Work: target.Path, Command: req.Command, Env: req.Env,
			Stdin: req.Stdin, Stdout: req.Stdout, Stderr: req.Stderr,
		}
		if settings.Changes == sandbox.ChangesOnDisk {
			// Recorded with the folder, while the sandbox holds its lock
			// and before anything starts.
			pl.OnSessionFolder = func(sf sandbox.SessionFolder) error {
				running.Work, running.FolderID = sf.Work, sf.ID
				if err := r.store.Put(running); err != nil {
					return err
				}
				*stored = running
				return nil
			}
		} else {
			if err := r.store.Put(running); err != nil {
				return fmt.Errorf("recording run: %w", err)
			}
			*stored = running
		}
		runCtx, revoked := r.watchPermission(ctx, rec.PrincipalID, session, request)
		pr, err := r.runProfile(runCtx, r.sessions.Ready, pl)
		if why := revoked(); why != nil {
			err = errors.Join(fmt.Errorf("%w: %v", ErrRunRevoked, why), err)
		}
		rec.EndedAt = r.now().UTC()
		rec.Result, rec.Label = pr.Result, pr.Label
		rec.Changes = pr.Changes
		if pr.Cleanup != nil {
			err = errors.Join(err, pr.Cleanup())
		}
		return err
	})
	rec.GrantID = decision.GrantID
	if stored != nil {
		err = errors.Join(err, r.finish(*stored, rec, err))
	}
	if err != nil {
		return fail(err)
	}
	return rec, nil
}

// finish writes a run's end state. A run whose sandbox started is ended,
// whatever its outcome; one that never started is not_started.
// watchPermission rechecks, on each tick until the run returns, that the
// session still exists with the same owner and that the sandbox.run
// request is still allowed. The first failure cancels the returned
// context, which stops the sandbox; a standard session's changes folder is
// kept for review. A failed recheck counts as revoked. The returned
// function stops watching and reports why the run was stopped, if it was.
func (r *Runner) watchPermission(ctx context.Context, owner string, session agentops.SessionLifecycle,
	request agentops.AuthorizationRequest) (context.Context, func() error) {
	runCtx, cancel := context.WithCancel(ctx)
	ticks, stopTicks := r.recheck()
	done := make(chan struct{})
	finished := make(chan struct{})
	var why error
	go func() {
		defer close(finished)
		defer stopTicks()
		for {
			select {
			case <-done:
				return
			case <-runCtx.Done():
				return
			case <-ticks:
			}
			if err := r.stillAllowed(ctx, owner, session, request); err != nil {
				why = err
				cancel()
				return
			}
		}
	}()
	return runCtx, func() error {
		close(done)
		<-finished
		cancel()
		return why
	}
}

func (r *Runner) stillAllowed(ctx context.Context, owner string, session agentops.SessionLifecycle,
	request agentops.AuthorizationRequest) error {
	ms, err := r.source.GetManagedSession(ctx, session.SessionID)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSessionMissing, err)
	}
	if ms.Lifecycle.SessionID != session.SessionID || ms.Lifecycle.ProjectID != session.ProjectID || ms.OwnerID != owner {
		return ErrNotAuthorized
	}
	decision, err := r.authorizer.Authorize(ctx, ms.Lifecycle, request)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return agentops.ErrPermissionDenied
	}
	return nil
}

func (r *Runner) finish(s StoredRun, rec RunRecord, runErr error) error {
	s.GrantID = rec.GrantID
	s.LaunchBase = rec.LaunchBase
	if rec.Changes != nil {
		s.Work, s.FolderID = rec.Changes.Work, rec.Changes.ID
	}
	// A sandbox that was reached always reports a label; one that never
	// started says so. No label means the run stopped before the sandbox.
	s.State = RunNotStarted
	if rec.Label.Level != "" && !slices.Contains(rec.Label.Reasons, sandbox.ReasonNotStarted) {
		s.State = RunEnded
	}
	if !rec.EndedAt.IsZero() {
		end := rec.EndedAt
		s.EndedAt = &end
	}
	s.ExitCode, s.Signal = rec.Result.ExitCode, int(rec.Result.Signal)
	s.Unit, s.UnitResult = rec.Result.Unit, rec.Result.UnitResult
	if rec.Result.DiskBreach != nil {
		s.DiskBreach = rec.Result.DiskBreach.String()
	}
	s.Enforcement, s.Reasons = string(rec.Label.Level), rec.Label.Reasons
	if runErr != nil {
		s.Err = runErr.Error()
	}
	if err := r.store.Put(s); err != nil {
		return fmt.Errorf("recording run end: %w", err)
	}
	return nil
}
