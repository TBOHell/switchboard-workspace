package agentops

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type SessionState string

const (
	SessionRequested   SessionState = "requested"
	SessionResolved    SessionState = "resolved"
	SessionPrepared    SessionState = "prepared"
	SessionRunning     SessionState = "running"
	SessionWaiting     SessionState = "waiting"
	SessionCompleted   SessionState = "completed"
	SessionFailed      SessionState = "failed"
	SessionCancelled   SessionState = "cancelled"
	SessionInterrupted SessionState = "interrupted"
)

type SessionTransition struct {
	From   SessionState `json:"from"`
	To     SessionState `json:"to"`
	At     time.Time    `json:"at"`
	Reason string       `json:"reason,omitempty"`
}

type SessionLifecycle struct {
	SessionID   string              `json:"session_id"`
	ProjectID   string              `json:"project_id"`
	TaskID      string              `json:"task_id"`
	EntryPackID string              `json:"entry_pack_id"`
	State       SessionState        `json:"state"`
	UpdatedAt   time.Time           `json:"updated_at"`
	History     []SessionTransition `json:"history"`
}

func NewSessionLifecycle(sessionID, projectID, taskID, entryPackID string, at time.Time) (SessionLifecycle, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(projectID) == "" ||
		strings.TrimSpace(taskID) == "" || strings.TrimSpace(entryPackID) == "" || at.IsZero() {
		return SessionLifecycle{}, errors.New("session, project, task, entry pack and timestamp are required")
	}
	return SessionLifecycle{
		SessionID:   sessionID,
		ProjectID:   projectID,
		TaskID:      taskID,
		EntryPackID: entryPackID,
		State:       SessionRequested,
		UpdatedAt:   at.UTC(),
	}, nil
}

// Transition enforces the lifecycle graph only. It does not authorize or execute an operation.
func (s *SessionLifecycle) Transition(next SessionState, at time.Time, reason string) error {
	if s == nil {
		return errors.New("nil session lifecycle")
	}
	if at.IsZero() || at.Before(s.UpdatedAt) {
		return errors.New("session transition timestamp is missing or moves backwards")
	}
	if !allowedTransition(s.State, next) {
		return fmt.Errorf("invalid session transition %q -> %q", s.State, next)
	}
	s.History = append(s.History, SessionTransition{From: s.State, To: next, At: at.UTC(), Reason: strings.TrimSpace(reason)})
	s.State = next
	s.UpdatedAt = at.UTC()
	return nil
}

func allowedTransition(from, to SessionState) bool {
	switch from {
	case SessionRequested:
		return to == SessionResolved || to == SessionFailed || to == SessionCancelled || to == SessionInterrupted
	case SessionResolved:
		return to == SessionPrepared || to == SessionFailed || to == SessionCancelled || to == SessionInterrupted
	case SessionPrepared:
		return to == SessionRunning || to == SessionFailed || to == SessionCancelled || to == SessionInterrupted
	case SessionRunning:
		return to == SessionWaiting || to == SessionCompleted || to == SessionFailed || to == SessionCancelled || to == SessionInterrupted
	case SessionWaiting:
		return to == SessionRunning || to == SessionFailed || to == SessionCancelled || to == SessionInterrupted
	default:
		return false
	}
}
