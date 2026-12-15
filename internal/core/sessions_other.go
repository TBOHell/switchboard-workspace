//go:build !(linux && amd64)

package core

import (
	"context"
	"errors"
	"time"
)

// Sessions is the Sandbox Manager state Core holds after startup. On this
// platform there is no sandbox, so agent sessions are always blocked.
type Sessions struct {
	Work  string
	Err   error
	guard *workGuard // always nil: AdmitOriginal refuses
}

// Blocked reports whether agent sessions may not start.
func (s Sessions) Blocked() bool { return true }

// Recovered is one sandbox scope that startup recovery killed or cleared.
type Recovered struct{ Unit, Action string }

// StartSessions reports that agent sessions are blocked: the ADR-0028
// sandbox exists only for linux/amd64.
func StartSessions(context.Context, string, []string, func(Recovered)) Sessions {
	return Sessions{Err: errors.New("the sandbox is not available on this platform")}
}

// Reconcile does nothing here: no run can have started on this platform.
func (s *Sessions) Reconcile(RunStore, func() time.Time, func(RunRecovery)) error { return nil }

// Block adds err to the reason sessions are blocked.
func (s *Sessions) Block(err error) { s.Err = errors.Join(s.Err, err) }
