//go:build linux && amd64

package core

import (
	"errors"
	"fmt"
	"syscall"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
)

// ReconcileRuns runs once at Core startup, after the single-instance lock
// is held and after sandbox Startup has recovered left-over scopes. Every
// record still preparing or running then belongs to a Core that died: it
// is marked abandoned, with what was found, and its session folder is
// kept. Session folders no record names are reported and kept.
//
// It never removes a session folder or a record. Running it again changes
// nothing: abandoned records are left alone, and only the unrecorded
// folder reports repeat. A folder whose lock is still held is left as
// running, since something may still be writing to it.
func ReconcileRuns(store RunStore, work string, now func() time.Time, audit func(RunRecovery)) error {
	if store == nil || now == nil || audit == nil {
		return errors.New("reconcile needs a store, a clock and an audit callback")
	}
	runs, err := store.List()
	if err != nil {
		return fmt.Errorf("reconcile runs: %w", err)
	}
	recorded := map[string]bool{}
	var errs []error
	for _, r := range runs {
		if r.FolderID != "" && r.Work == work {
			recorded[r.FolderID] = true
		}
		if r.State != RunPreparing && r.State != RunRunning {
			continue
		}
		finding := checkRunFolder(r, work)
		if finding == RecoveryInUse {
			audit(RunRecovery{RunID: r.RunID, SessionID: r.SessionID, FolderID: r.FolderID, State: r.State, Recovery: finding})
			continue
		}
		at := now().UTC()
		r.State, r.Recovery, r.RecoveredAt = RunAbandoned, finding, &at
		if err := store.Put(r); err != nil {
			errs = append(errs, fmt.Errorf("run %s: %w", r.RunID, err))
			continue
		}
		audit(RunRecovery{RunID: r.RunID, SessionID: r.SessionID, FolderID: r.FolderID, State: r.State, Recovery: finding})
	}
	if work != "" {
		folders, err := sandbox.ListSessionFolders(work)
		if err != nil {
			errs = append(errs, fmt.Errorf("list session folders: %w", err))
		}
		for _, sf := range folders {
			if !recorded[sf.ID] {
				audit(RunRecovery{FolderID: sf.ID, Recovery: RecoveryUnrecordedKept})
			}
		}
	}
	return errors.Join(errs...)
}

// checkRunFolder says what is left of an unfinished run. It only takes
// and drops the folder's lock; nothing is changed.
func checkRunFolder(r StoredRun, work string) string {
	if r.FolderID == "" {
		return RecoveryNoFolder
	}
	if work == "" || r.Work != work {
		return RecoveryOtherWork
	}
	lock, err := sandbox.SessionFolder{Work: work, ID: r.FolderID}.Lock()
	switch {
	case err == nil:
		lock.Release()
		return RecoveryChangesKept
	case errors.Is(err, sandbox.ErrSessionInUse):
		return RecoveryInUse
	case errors.Is(err, syscall.ENOENT):
		return RecoveryFolderMissing
	default:
		return RecoveryFolderUnusable
	}
}

// Reconcile runs ReconcileRuns against the checked work folder. Without a
// work folder sessions are already blocked and nothing is reconciled; the
// records wait for a startup that has one. If reconcile fails, sessions
// are blocked: Core cannot say which runs are unfinished.
func (s *Sessions) Reconcile(store RunStore, now func() time.Time, audit func(RunRecovery)) error {
	if s.Work == "" {
		return nil
	}
	if err := ReconcileRuns(store, s.Work, now, audit); err != nil {
		s.Block(err)
		return err
	}
	return nil
}

// Block stops agent sessions from starting, adding err to the reason.
func (s *Sessions) Block(err error) {
	s.Ready = nil
	s.Err = errors.Join(s.Err, err)
}
