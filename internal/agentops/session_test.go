package agentops

import (
	"testing"
	"time"
)

func TestSessionLifecycleRequiresOrderedTransitions(t *testing.T) {
	start := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	session, err := NewSessionLifecycle("session-1", "project-1", "task-1", "entry-1", start)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []SessionState{SessionResolved, SessionPrepared, SessionRunning, SessionWaiting, SessionRunning, SessionCompleted} {
		start = start.Add(time.Second)
		if err := session.Transition(state, start, ""); err != nil {
			t.Fatalf("transition to %s: %v", state, err)
		}
	}
	if session.State != SessionCompleted || len(session.History) != 6 {
		t.Fatalf("unexpected lifecycle: %#v", session)
	}
}

func TestInterruptedSessionCannotResume(t *testing.T) {
	start := time.Now().UTC()
	session, err := NewSessionLifecycle("session-1", "project-1", "task-1", "entry-1", start)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []SessionState{SessionResolved, SessionPrepared, SessionRunning, SessionInterrupted} {
		start = start.Add(time.Second)
		if err := session.Transition(state, start, "process disappeared"); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.Transition(SessionRunning, start.Add(time.Second), "resume"); err == nil {
		t.Fatal("interrupted session must not be resumed")
	}
}

func TestSessionLifecycleRejectsBackwardsTimeAndInvalidTransition(t *testing.T) {
	start := time.Now().UTC()
	session, err := NewSessionLifecycle("session-1", "project-1", "task-1", "entry-1", start)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Transition(SessionRunning, start.Add(time.Second), ""); err == nil {
		t.Fatal("requested session cannot jump directly to running")
	}
	if err := session.Transition(SessionResolved, start.Add(time.Second), ""); err != nil {
		t.Fatal(err)
	}
	if err := session.Transition(SessionPrepared, start, ""); err == nil {
		t.Fatal("expected backwards timestamp rejection")
	}
}

func TestPreparedSessionCanBeInterruptedButCannotResume(t *testing.T) {
	start := time.Now().UTC()
	session, err := NewSessionLifecycle("session-2", "project-1", "task-2", "entry-2", start)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []SessionState{SessionResolved, SessionPrepared, SessionInterrupted} {
		start = start.Add(time.Second)
		if err := session.Transition(state, start, "process exited before execution completed"); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.Transition(SessionPrepared, start.Add(time.Second), "resume"); err == nil {
		t.Fatal("interrupted session cannot transition back to prepared")
	}
}
