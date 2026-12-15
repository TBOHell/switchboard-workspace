//go:build linux && amd64

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// Profile names one of the four sandbox profiles in
// docs/specifications/sandbox-manager.md.
type Profile string

const (
	ProfileReadOnly Profile = "read-only-inspection"
	ProfileStandard Profile = "standard-scoped-task"
	ProfileResearch Profile = "approved-research"
	ProfileHighRisk Profile = "high-risk"
)

// WorkDest is where every profile mounts its work folder.
const WorkDest = "/work"

// ChangesMode says where a session's changes to its work folder go. The
// work folder itself is always the read-only lower layer of an overlay,
// so no profile writes the original (ADR-0028).
type ChangesMode string

const (
	// ChangesInMemory keeps changes in a RAM overlay. They count against
	// the session's MemoryMax (swap is off) and are gone when it ends.
	ChangesInMemory ChangesMode = "memory"
	// ChangesOnDisk keeps changes in a per-session changes folder under
	// the Switchboard work folder, for review. The disk watcher holds it
	// to DefaultDiskLimits (2 GiB per session, 50 GiB free-disk floor) by
	// polling, so these sessions are at most partly enforced.
	ChangesOnDisk ChangesMode = "disk"
)

// ProfileSettings are the fixed choices for one profile. Every profile
// also keeps the base protections of Launcher.Run: the seccomp filter
// (io_uring blocked), the rlimit pins, a cleared environment, no home
// directory, no runtime directory, and die-with-parent.
type ProfileSettings struct {
	Changes ChangesMode
	Network bool // the host network is shared (not mediated)
	Limits  Limits
}

// profileTable holds the values the owner approved on 2026-12-15.
var profileTable = map[Profile]ProfileSettings{
	ProfileReadOnly: {
		Changes: ChangesInMemory,
		Limits:  Limits{MemoryMax: 1 << 30, TasksMax: 64, CPUQuotaPercent: 100, RuntimeMax: 15 * time.Minute},
	},
	ProfileStandard: {
		Changes: ChangesOnDisk,
		Limits:  Limits{MemoryMax: 2 << 30, TasksMax: 256, CPUQuotaPercent: 200, RuntimeMax: 60 * time.Minute},
	},
	ProfileResearch: {
		Changes: ChangesInMemory,
		Network: true,
		Limits:  Limits{MemoryMax: 2 << 30, TasksMax: 256, CPUQuotaPercent: 200, RuntimeMax: 60 * time.Minute},
	},
	ProfileHighRisk: {
		Changes: ChangesInMemory,
		Limits:  Limits{MemoryMax: 1 << 30, TasksMax: 128, CPUQuotaPercent: 100, RuntimeMax: 30 * time.Minute},
	},
}

// Settings returns the fixed settings for p.
func Settings(p Profile) (ProfileSettings, error) {
	s, ok := profileTable[p]
	if !ok {
		return ProfileSettings{}, fmt.Errorf("unknown sandbox profile %q", p)
	}
	return s, nil
}

// Enforcement levels for a run label.
type Level string

const (
	Enforced       Level = "enforced"
	PartlyEnforced Level = "partly-enforced"
	NotEnforced    Level = "not-enforced"
)

// Label says how far a run was held by the sandbox. It is computed from
// what the launcher did, never from configuration alone. It describes the
// sandbox, not whether the command itself succeeded.
type Label struct {
	Level   Level
	Reasons []string
}

// Reasons used in labels.
const (
	ReasonNotStarted      = "sandbox did not start"
	ReasonNotReady        = "startup checks did not pass"
	ReasonNetwork         = "network not mediated: no Gateway yet"
	ReasonScopeUnreadable = "scope state unreadable after the run"
	ReasonFlatpak         = "app runs in its own Flatpak sandbox, not the Switchboard launcher"
	ReasonDiskPolling     = "disk limits checked by polling: a session can write past them between checks"
	ReasonDiskNotPaused   = "disk limit passed and the session could not be paused before it was ended"
)

// FlatpakLabel is the label for an app that keeps its own Flatpak sandbox
// and is not started by this launcher (ADR-0028).
func FlatpakLabel() Label {
	return Label{Level: PartlyEnforced, Reasons: []string{ReasonFlatpak}}
}

// label is the only place a run label is decided.
//
//   - Enforced: this launcher started the sandbox, the startup checks
//     passed, the scope result was read, and nothing in the profile is
//     outside the launcher's control.
//   - Partly enforced: the sandbox started, but a check is missing or the
//     profile has a part nothing enforces (the unmediated network).
//   - Not enforced: the sandbox never started.
func label(ready *Readiness, s ProfileSettings, started bool, res Result, runErr error) Label {
	if !started {
		return Label{Level: NotEnforced, Reasons: []string{ReasonNotStarted}}
	}
	var reasons []string
	if ready == nil || !ready.ok {
		reasons = append(reasons, ReasonNotReady)
	}
	if runErr != nil {
		reasons = append(reasons, ReasonScopeUnreadable)
	}
	if s.Network {
		reasons = append(reasons, ReasonNetwork)
	}
	if s.Changes == ChangesOnDisk {
		reasons = append(reasons, ReasonDiskPolling)
	}
	if b := res.DiskBreach; b != nil && !b.Paused {
		reasons = append(reasons, ReasonDiskNotPaused)
	}
	if len(reasons) > 0 {
		return Label{Level: PartlyEnforced, Reasons: reasons}
	}
	return Label{Level: Enforced}
}

// Readiness is proof that Startup ran on this launcher: recovery finished
// and the canary sandbox started and ended cleanly. Its fields are
// unexported so it cannot be made from configuration.
type Readiness struct {
	ok       bool
	launcher *Launcher
	filter   *Filter
	tools    Tools
	host     Host
	roots    []string
	work     string
	checked  time.Time
}

// Checked is when the startup checks passed.
func (r *Readiness) Checked() time.Time { return r.checked }

// canaryLimits are small on purpose: the canary only has to start and end.
func canaryLimits() Limits {
	return Limits{MemoryMax: 64 << 20, TasksMax: 16, CPUQuotaPercent: 50, RuntimeMax: 30 * time.Second}
}

// Startup must run once when Switchboard starts, before any session. It
// recovers sandbox scopes left by a dead launcher, calls audit once for
// every scope it killed or cleared, and then runs a canary sandbox. Any
// failure returns an error and no Readiness, which means no new sessions:
// there is no lower-assurance fallback.
//
// The canary shows that the launch chain starts and its scope ends
// cleanly on this host now. It is not evidence for each duty; the opt-in
// host tests are.
func (l *Launcher) Startup(ctx context.Context, audit func(Recovered)) (*Readiness, error) {
	if audit == nil {
		return nil, errors.New("startup needs an audit callback for recovery")
	}
	done, err := l.Recover()
	for _, r := range done {
		if r.Action != RecoverLeftRunning {
			audit(r)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("restart recovery: %w", err)
	}
	return l.preflight(ctx)
}

func (l *Launcher) preflight(ctx context.Context) (*Readiness, error) {
	if l.Filter == nil {
		return nil, errors.New("no seccomp filter")
	}
	res, err := l.Run(ctx, Launch{
		Spec: Spec{
			Command: []string{"/usr/bin/true"},
			Env:     map[string]string{"PATH": "/usr/bin"},
			WorkDir: "/tmp",
		},
		Limits: canaryLimits(),
	})
	if err != nil {
		return nil, fmt.Errorf("canary sandbox: %w", err)
	}
	if res.ExitCode != 0 || res.Signal != 0 || res.UnitResult != "success" {
		return nil, fmt.Errorf("canary sandbox: exit=%d signal=%v unit_result=%s", res.ExitCode, res.Signal, res.UnitResult)
	}
	return &Readiness{ok: true, launcher: l, filter: l.Filter, tools: l.Tools, host: l.host,
		roots: slices.Clone(l.WritableRoots), work: l.WorkFolder, checked: time.Now()}, nil
}

// ProfileLaunch is one command to run under a profile.
type ProfileLaunch struct {
	Profile Profile
	// Work is the host folder shown at /work. It is the read-only lower
	// layer of the session's overlay and is never written.
	Work    string
	Command []string // Command[0] must be an absolute path inside the sandbox
	Env     map[string]string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
	// OnSessionFolder, if set, is called for a profile that keeps changes
	// on disk once the session folder exists and its lock is held, before
	// the sandbox starts. Core uses it to record the folder durably, so a
	// crash after this point leaves a record pointing at the kept changes.
	// An error refuses the session: the folder is removed and nothing runs.
	OnSessionFolder func(SessionFolder) error
}

// ProfileResult is the outcome of RunProfile.
type ProfileResult struct {
	Result Result
	Label  Label
	// Changes is the session folder holding a standard session's changes
	// (Changes.Changes() is the diff against the original). It is kept
	// for review, also after a disk breach, and is nil when the profile
	// keeps changes in memory or the session never started. Remove it
	// with RemoveSessionFolder once reviewed.
	Changes *SessionFolder
	Cleanup func() error
}

// ErrNoWorkFolder refuses a standard session on a launcher without a
// Switchboard work folder to keep its changes in.
var ErrNoWorkFolder = errors.New("changes on disk need Launcher.WorkFolder; refusing to run")

// ErrDiskLimit is returned when the disk watcher ended a session. The
// result and its session folder are returned with it.
var ErrDiskLimit = errors.New("session ended by the disk watcher")

// RunProfile runs pl under its profile. It refuses without a Readiness
// from Startup on this launcher; it never runs with weaker protection.
// The returned Cleanup is always set and must be called.
func (l *Launcher) RunProfile(ctx context.Context, ready *Readiness, pl ProfileLaunch) (ProfileResult, error) {
	pr := ProfileResult{Label: label(ready, ProfileSettings{}, false, Result{}, nil), Cleanup: func() error { return nil }}
	if ready == nil || !ready.ok {
		return pr, errors.New("startup checks have not passed; refusing to run")
	}
	if ready.launcher != l || ready.filter != l.Filter || ready.tools != l.Tools ||
		ready.host != l.host || !slices.Equal(ready.roots, l.WritableRoots) || ready.work != l.WorkFolder {
		return pr, errors.New("readiness belongs to a different launcher setup; run Startup again")
	}
	s, err := Settings(pl.Profile)
	if err != nil {
		return pr, err
	}
	if s.Changes == ChangesOnDisk {
		return l.runOnDisk(ctx, ready, pl, s)
	}
	spec := Spec{
		Command:  pl.Command,
		Env:      pl.Env,
		Overlays: []Overlay{{Lower: pl.Work, Dest: WorkDest}},
		WorkDir:  WorkDest,
		Network:  s.Network,
	}
	started := false
	res, runErr := l.run(ctx, Launch{Spec: spec, Limits: s.Limits, Stdin: pl.Stdin, Stdout: pl.Stdout, Stderr: pl.Stderr},
		runOptions{started: func(int) { started = true }})
	pr.Result = res
	pr.Label = label(ready, s, started, res, runErr)
	return pr, runErr
}

// runOnDisk runs a session whose changes go to a new session folder under
// the work folder, watched by the disk watcher. On a breach the watcher
// pauses the session and the run is ended; its changes are kept. A
// session folder whose session never started is removed again.
func (l *Launcher) runOnDisk(ctx context.Context, ready *Readiness, pl ProfileLaunch, s ProfileSettings) (ProfileResult, error) {
	pr := ProfileResult{Label: label(ready, s, false, Result{}, nil), Cleanup: func() error { return nil }}
	if l.WorkFolder == "" {
		return pr, fmt.Errorf("%s: %w", pl.Profile, ErrNoWorkFolder)
	}
	if err := cleanAbs("work folder", l.WorkFolder); err != nil {
		return pr, err
	}
	limits := DefaultDiskLimits
	if l.diskLimits != nil {
		limits = *l.diskLimits
	}
	if err := CheckFreeSpace(l.WorkFolder, limits); err != nil {
		return pr, fmt.Errorf("refusing to start: %w", err)
	}
	sf, err := NewSessionFolder(l.WorkFolder)
	if err != nil {
		return pr, err
	}
	lock, err := sf.Lock()
	if err != nil {
		return pr, errors.Join(err, RemoveSessionFolder(sf))
	}
	if pl.OnSessionFolder != nil {
		if err := pl.OnSessionFolder(sf); err != nil {
			relErr := lock.Release()
			return pr, errors.Join(fmt.Errorf("refusing to start: recording session folder: %w", err), relErr, RemoveSessionFolder(sf))
		}
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	spec := Spec{
		Command:  pl.Command,
		Env:      pl.Env,
		Overlays: []Overlay{sf.Overlay(pl.Work, WorkDest)},
		WorkDir:  WorkDest,
		Network:  s.Network,
	}
	launch := Launch{
		Spec: spec, Limits: s.Limits, Stdin: pl.Stdin, Stdout: pl.Stdout, Stderr: pl.Stderr,
		// The breach report runs while the scope is frozen; cancelling
		// ends the session, and the launcher then stops the scope.
		Disk: &DiskWatch{Session: sf, Limits: limits, OnBreach: func(Breach) { cancel() }},
	}
	started := false
	res, runErr := l.run(runCtx, launch, runOptions{started: func(int) { started = true }})
	relErr := lock.Release()
	pr.Result = res
	pr.Label = label(ready, s, started, res, runErr)
	if !started {
		return pr, errors.Join(runErr, relErr, RemoveSessionFolder(sf))
	}
	pr.Changes = &sf
	if runErr == nil && res.DiskBreach != nil {
		runErr = fmt.Errorf("%w: %s", ErrDiskLimit, res.DiskBreach)
	}
	return pr, errors.Join(runErr, relErr)
}
