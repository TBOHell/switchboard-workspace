package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

type testPrincipalSource struct {
	principal Principal
	err       error
}

func (s testPrincipalSource) CurrentPrincipal(context.Context) (Principal, error) {
	return s.principal, s.err
}

type testSessionRepository struct {
	session    ManagedSession
	err        error
	registered int
}

func (r *testSessionRepository) GetManagedSession(context.Context, string) (ManagedSession, error) {
	return r.session, r.err
}
func (r *testSessionRepository) RegisterRequestedSession(context.Context, string, agentops.SessionLifecycle, agentops.EntryPack) error {
	r.registered++
	return nil
}

type testRecipientDirectory struct {
	id  string
	err error
}

func (d testRecipientDirectory) ResolveRecipient(context.Context, string) (string, error) {
	return d.id, d.err
}

type testPackFactory struct {
	pack agentops.EntryPack
	err  error
}

func (f testPackFactory) BuildContinueEntryPack(context.Context, agentops.HandoffLifecycleRecord, time.Time) (agentops.EntryPack, error) {
	return f.pack, f.err
}

type testSessionIDs struct {
	id  string
	err error
}

func (s testSessionIDs) SessionIDForHandoff(context.Context, string) (string, error) {
	return s.id, s.err
}

type testHandoffStore struct {
	record agentops.HandoffLifecycleRecord
	err    error
}

func (s testHandoffStore) Get(context.Context, string) (agentops.HandoffLifecycleRecord, error) {
	return s.record, s.err
}

func newTestHandoffCore(t *testing.T, principal Principal, sessions *testSessionRepository, store HandoffStore) *HandoffCore {
	t.Helper()
	lifecycle, err := agentops.NewHandoffLifecycleService(agentops.NewInMemoryHandoffLifecycleStore(), nil)
	if err != nil {
		t.Fatal(err)
	}
	core, err := NewHandoffCore(HandoffCoreDependencies{
		Principals: testPrincipalSource{principal: principal},
		Sessions:   sessions,
		Recipients: testRecipientDirectory{id: "recipient"},
		Packs:      testPackFactory{},
		SessionIDs: testSessionIDs{id: "continuation-session"},
		Handoffs:   store,
		Lifecycle:  lifecycle,
		Clock:      func() time.Time { return time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatal(err)
	}
	return core
}

func TestHandoffCoreRequiresAllTrustedDependencies(t *testing.T) {
	_, err := NewHandoffCore(HandoffCoreDependencies{})
	if err == nil {
		t.Fatal("expected missing dependency error")
	}
}

func TestPublishRejectsSessionOwnedByAnotherPrincipal(t *testing.T) {
	sessions := &testSessionRepository{session: ManagedSession{
		OwnerID: "different-principal",
		Lifecycle: agentops.SessionLifecycle{
			SessionID: "sender-session", ProjectID: "project-1", TaskID: "task-1",
			State: agentops.SessionCompleted, UpdatedAt: time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC),
		},
	}}
	core := newTestHandoffCore(t, Principal{ID: "authenticated-principal"}, sessions, testHandoffStore{})
	handoff := agentops.Handoff{
		SchemaVersion: agentops.HandoffSchemaVersion, HandoffID: "handoff-1",
		ProjectID: "project-1", TaskID: "task-1",
		CreatedAt: time.Date(2026, 12, 14, 11, 30, 0, 0, time.UTC),
		Actor:     agentops.HandoffActor{Kind: "human", ID: "authenticated-principal", SessionID: "sender-session"},
		Objective: "continue work", Completed: []string{}, SourceVersions: []agentops.VersionStamp{{SourceID: "source-1", Version: "1"}},
		RepositoryState: []agentops.HandoffRepositoryState{}, Evidence: []string{}, OpenQuestions: []string{}, NextAction: "continue",
	}
	_, err := core.Publish(context.Background(), "sender-session", "recipient-selector", handoff)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("expected authorization failure, got %v", err)
	}
}

func TestAcknowledgeUsesAuthenticatedRecipient(t *testing.T) {
	record := agentops.HandoffLifecycleRecord{Digest: "digest-1", RecipientID: "intended-recipient"}
	core := newTestHandoffCore(t, Principal{ID: "different-principal"}, &testSessionRepository{}, testHandoffStore{record: record})
	_, err := core.Acknowledge(context.Background(), "handoff-1", "digest-1", agentops.HandoffReceiptReceived)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("expected authorization failure, got %v", err)
	}
}
