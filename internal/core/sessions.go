//go:build linux && amd64

package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/TBOHell/switchboard-workspace/internal/home"
	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
)

// Sessions is the Sandbox Manager state Core holds after startup. Ready is
// nil when agent sessions are blocked; Err then says why. Core itself keeps
// running either way (owner, 2026-12-15).
type Sessions struct {
	Work     string
	Launcher *sandbox.Launcher
	Ready    *sandbox.Readiness
	Err      error
	guard    *workGuard
}

// Blocked reports whether agent sessions may not start.
func (s Sessions) Blocked() bool { return s.Ready == nil }

// Recovered is one sandbox scope that startup recovery killed or cleared.
type Recovered struct{ Unit, Action string }

// sessionDeps are the steps StartSessions takes; tests replace them.
type sessionDeps struct {
	resolveWork func() (string, error)
	ensureWork  func(work, switchboardHome string, originals []string) error
	newLauncher func() (*sandbox.Launcher, error)
	startup     func(ctx context.Context, l *sandbox.Launcher, audit func(sandbox.Recovered)) (*sandbox.Readiness, error)
}

var defaultSessionDeps = sessionDeps{
	resolveWork: home.ResolveWork,
	ensureWork:  home.EnsureWork,
	newLauncher: sandbox.NewLauncher,
	startup: func(ctx context.Context, l *sandbox.Launcher, audit func(sandbox.Recovered)) (*sandbox.Readiness, error) {
		return l.Startup(ctx, audit)
	},
}

// StartSessions prepares agent sessions once, when Core starts and after it
// holds the single-instance lock:
//
//  1. resolve the work folder and run home.EnsureWork, which refuses a work
//     folder overlapping the Switchboard home or any registered original
//     and creates it as a private folder;
//  2. build the launcher with the work folder as its only writable root;
//  3. run Startup: recovery of scopes a dead Core left behind, then the
//     canary sandbox.
//
// Recovery runs even when the work folder is refused, so left-over scopes
// are still cleaned up; sessions stay blocked. originals are the registered
// originals known at startup. A registration made later goes through
// AdmitOriginal, which runs the same check with the new folder added.
func StartSessions(ctx context.Context, switchboardHome string, originals []string, audit func(Recovered)) Sessions {
	if audit == nil {
		return Sessions{Err: errors.New("sandbox startup needs an audit callback")}
	}
	return startSessions(ctx, defaultSessionDeps, switchboardHome, originals, func(r sandbox.Recovered) {
		audit(Recovered{Unit: r.Unit, Action: r.Action})
	})
}

func startSessions(ctx context.Context, d sessionDeps, switchboardHome string, originals []string, audit func(sandbox.Recovered)) Sessions {
	var s Sessions
	var workErr error
	work, err := d.resolveWork()
	if err != nil {
		workErr = fmt.Errorf("work folder: %w", err)
	} else if err := d.ensureWork(work, switchboardHome, originals); err != nil {
		// home.CheckWork and EnsureWork already name the work folder.
		workErr = err
	}
	l, err := d.newLauncher()
	if err != nil {
		s.Err = errors.Join(workErr, fmt.Errorf("sandbox: %w", err))
		return s
	}
	if workErr == nil {
		s.Work = work
		s.guard = &workGuard{work: work, home: switchboardHome,
			originals: append([]string(nil), originals...), ensure: d.ensureWork,
			original: home.CheckOriginal}
		l.WritableRoots = []string{work}
		l.WorkFolder = work
	}
	s.Launcher = l
	ready, err := d.startup(ctx, l, audit)
	if err != nil {
		s.Err = errors.Join(workErr, fmt.Errorf("sandbox startup: %w", err))
		return s
	}
	if workErr != nil {
		s.Err = workErr
		return s
	}
	s.Ready = ready
	return s
}
