package core

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

type testPrincipalSource struct {
	principal Principal
	err       error
}

func (s *testPrincipalSource) CurrentPrincipal(context.Context) (Principal, error) {
	return s.principal, s.err
}

type testSessionRepository struct {
	managed       map[string]ManagedSession
	reservations  map[string]string
	registerErrs  []error
	registerCalls int
	registered    map[string]agentops.EntryPack
}

func (r *testSessionRepository) GetManagedSession(_ context.Context, sessionID string) (ManagedSession, error) {
	session, ok := r.managed[sessionID]
	if !ok {
		return ManagedSession{}, ErrSessionMissing
	}
	return session, nil
}

func (r *testSessionRepository) ReserveContinuationSessionID(_ context.Context, ownerID, handoffID, sessionID string) error {
	if _, exists := r.managed[sessionID]; exists {
		return ErrSessionIDConflict
	}
	if r.reservations == nil {
		r.reservations = make(map[string]string)
	}
	if priorReservation, exists := r.reservations[sessionID]; exists && priorReservation != ownerID+"\x00"+handoffID {
		return ErrSessionIDConflict
	}
	if ownerID == "" || handoffID == "" || sessionID == "" {
		return errors.New("invalid session reservation")
	}
	r.reservations[sessionID] = ownerID + "\x00" + handoffID
	return nil
}

func (r *testSessionRepository) RegisterRequestedSession(_ context.Context, ownerID string, session agentops.SessionLifecycle, pack agentops.EntryPack) error {
	r.registerCalls++
	if r.reservations[session.SessionID] != ownerID+"\x00"+pack.ContinuationHandoff {
		return errors.New("requested session does not hold its matching continuation reservation")
	}
	if len(r.registerErrs) > 0 {
		err := r.registerErrs[0]
		r.registerErrs = r.registerErrs[1:]
		if err != nil {
			return err
		}
	}
	if ownerID == "" || session.SessionID == "" || session.EntryPackID != pack.PackID {
		return errors.New("invalid requested session registration")
	}
	if r.registered == nil {
		r.registered = make(map[string]agentops.EntryPack)
	}
	if old, ok := r.registered[session.SessionID]; ok && old.Digest != pack.Digest {
		return errors.New("continuation session was registered with a different Entry Pack")
	}
	r.registered[session.SessionID] = pack
	return nil
}

type testRecipientDirectory struct {
	id        string
	err       error
	projectID string
	taskID    string
}

func (d *testRecipientDirectory) ResolveRecipient(_ context.Context, _ string, projectID, taskID string) (string, error) {
	d.projectID, d.taskID = projectID, taskID
	return d.id, d.err
}

type testPackFactory struct {
	calls int
	err   error
	stale bool
}

func (f *testPackFactory) BuildContinueEntryPack(_ context.Context, handoff agentops.HandoffLifecycleRecord, createdAt time.Time) (agentops.EntryPack, error) {
	f.calls++
	if f.err != nil {
		return agentops.EntryPack{}, f.err
	}

	sourceVersion := "source-v1"
	projectSourceVersion := sourceVersion
	if f.stale {
		projectSourceVersion = "source-v2"
	}
	project := agentops.ProjectSnapshot{
		ProjectID:    handoff.Handoff.ProjectID,
		Instructions: []agentops.InstructionSource{},
		StartCard: &agentops.StartCard{
			Source: agentops.SourceRef{
				ID: "start-card", Kind: "start_card", Locator: "records/START_HERE.md", Version: "start-v1",
			},
			BuiltAt:   createdAt.Add(-time.Hour),
			BuiltFrom: []agentops.VersionStamp{{SourceID: "decision-current", Version: sourceVersion}},
		},
		Routes: []agentops.RouteDefinition{{
			Source:   agentops.SourceRef{ID: "route-implementation", Kind: "route", Locator: "records/routes/implementation.md", Version: "route-v1"},
			TaskType: "implementation", NextStep: "Continue the approved task",
		}},
		Handoffs: []agentops.HandoffReference{{
			Source: agentops.SourceRef{
				ID: handoff.Handoff.HandoffID, Kind: "handoff",
				Locator: "records/handoffs/" + handoff.Handoff.HandoffID + ".json",
				Version: "handoff-v1", Digest: handoff.Digest,
			},
			TaskID: handoff.Handoff.TaskID, CreatedAt: handoff.Handoff.CreatedAt,
		}},
		Sources: []agentops.SourceRef{{
			ID: "decision-current", Kind: "decision", Locator: "records/decisions/current.md",
			Version: projectSourceVersion, Status: "accepted", AppliesTo: []string{"implementation"},
		}},
		Repositories: []agentops.RepositoryObservation{},
	}
	request := agentops.EntryRequest{
		ProjectID: handoff.Handoff.ProjectID, TaskID: handoff.Handoff.TaskID,
		TaskType: "implementation", Objective: "Continue the handed-off task",
		RoleID: "developer", AdapterID: "test-adapter", Mode: agentops.TaskModeContinue,
		RequestedCapability:   agentops.CapabilityWriter,
		ContinuationHandoffID: handoff.Handoff.HandoffID, RequestedAt: createdAt,
	}
	role := agentops.RoleDefinition{ID: "developer", Version: "1", SupportedTaskTypes: []string{"implementation"}}
	adapter := agentops.AdapterDescriptor{
		ID: "test-adapter", Version: "1", Provider: "test", Runtime: "test",
		ExecutionLocation: agentops.ExecutionLocalProcess, ModelBoundary: agentops.ModelBoundaryLocalRequired,
		SupportedRoles:        []string{"developer"},
		SupportedCapabilities: []agentops.CapabilityLevel{agentops.CapabilityWriter},
		Conformance:           agentops.ConformancePassed,
	}
	return agentops.BuildEntryPack(project, request, role, adapter)
}

type testSessionIDs struct {
	id    string
	err   error
	calls int
}

func (s *testSessionIDs) SessionIDForHandoff(context.Context, string) (string, error) {
	s.calls++
	return s.id, s.err
}

type testReviewAuthorizer struct {
	request HandoffReviewAuthorization
	calls   int
	err     error
}

func (a *testReviewAuthorizer) AuthorizeHandoffReview(_ context.Context, request HandoffReviewAuthorization) error {
	a.calls++
	a.request = request
	return a.err
}

type testStagedSubmissionVerifier struct {
	calls        int
	projectID    string
	taskID       string
	actorID      string
	submissionID string
	digest       string
	err          error
}

func (v *testStagedSubmissionVerifier) VerifyStagedSubmission(_ context.Context, projectID, taskID, actorID, submissionID, digest string) error {
	v.calls++
	v.projectID, v.taskID, v.actorID = projectID, taskID, actorID
	v.submissionID, v.digest = submissionID, digest
	return v.err
}

type handoffCoreFixture struct {
	core       *HandoffCore
	principal  *testPrincipalSource
	sessions   *testSessionRepository
	recipients *testRecipientDirectory
	packs      *testPackFactory
	sessionIDs *testSessionIDs
	reviewAuth *testReviewAuthorizer
	verifier   *testStagedSubmissionVerifier
	record     agentops.HandoffLifecycleRecord
	handoff    agentops.Handoff
	clock      func() time.Time
}

func newHandoffCoreFixture(t *testing.T) *handoffCoreFixture {
	t.Helper()
	base := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return base.Add(10 * time.Minute) }
	submissionID := strings.Repeat("b", 32)
	candidateDigest := strings.Repeat("c", 64)
	principal := &testPrincipalSource{principal: Principal{ID: "sender-owner"}}
	sessions := &testSessionRepository{
		managed: map[string]ManagedSession{
			"sender-session": {
				OwnerID: "sender-owner",
				Lifecycle: agentops.SessionLifecycle{
					SessionID: "sender-session", ProjectID: "project-1", TaskID: "task-1",
					State: agentops.SessionCompleted, UpdatedAt: base,
				},
			},
		},
	}
	recipients := &testRecipientDirectory{id: "recipient"}
	packs := &testPackFactory{}
	sessionIDs := &testSessionIDs{id: "continuation-session"}
	reviewAuth := &testReviewAuthorizer{}
	verifier := &testStagedSubmissionVerifier{}
	lifecycle, err := agentops.NewHandoffLifecycleService(agentops.NewInMemoryHandoffLifecycleStore(), verifier, clock)
	if err != nil {
		t.Fatal(err)
	}
	core, err := NewHandoffCore(HandoffCoreDependencies{
		Principals: principal, Sessions: sessions, Recipients: recipients,
		Packs: packs, SessionIDs: sessionIDs, ReviewAuth: reviewAuth,
		Lifecycle: lifecycle, Clock: clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	handoff := agentops.Handoff{
		SchemaVersion: agentops.HandoffSchemaVersion,
		HandoffID:     "handoff-1", ProjectID: "project-1", TaskID: "task-1",
		CreatedAt: base.Add(time.Minute),
		Actor:     agentops.HandoffActor{Kind: "human", ID: "sender-owner", SessionID: "sender-session"},
		Objective: "Continue the implementation task",
		Completed: []string{"Initial implementation completed"},
		ChangedArtifacts: []agentops.HandoffArtifact{{
			Reference:  "staging:submission:" + submissionID,
			ChangeType: "proposed", Digest: candidateDigest,
		}},
		SourceVersions:  []agentops.VersionStamp{{SourceID: "decision-current", Version: "source-v1"}},
		RepositoryState: []agentops.HandoffRepositoryState{},
		Evidence:        []string{}, OpenQuestions: []string{}, NextAction: "Review and continue",
	}
	record, err := core.Publish(context.Background(), "sender-session", "recipient-selector", handoff)
	if err != nil {
		t.Fatal(err)
	}
	return &handoffCoreFixture{
		core: core, principal: principal, sessions: sessions, recipients: recipients,
		packs: packs, sessionIDs: sessionIDs, reviewAuth: reviewAuth, verifier: verifier,
		record: record, handoff: handoff, clock: clock,
	}
}

func (f *handoffCoreFixture) actAs(id string) {
	f.principal.principal = Principal{ID: id}
}

func (f *handoffCoreFixture) acknowledge(t *testing.T) {
	t.Helper()
	f.actAs("recipient")
	if _, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptReceived); err != nil {
		t.Fatal(err)
	}
}

func TestHandoffCoreRequiresAllTrustedDependencies(t *testing.T) {
	if _, err := NewHandoffCore(HandoffCoreDependencies{}); err == nil {
		t.Fatal("expected missing dependency error")
	}
}

func TestPublishRejectsSessionOwnedByAnotherPrincipal(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.sessions.managed["sender-session"] = ManagedSession{
		OwnerID: "different-principal",
		Lifecycle: agentops.SessionLifecycle{
			SessionID: "sender-session", ProjectID: "project-1", TaskID: "task-1",
			State: agentops.SessionCompleted, UpdatedAt: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		},
	}
	_, err := f.core.Publish(context.Background(), "sender-session", "recipient-selector", f.handoff)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("expected authorization failure, got %v", err)
	}
}

func TestPublishScopesRecipientResolutionAndRejectsSelfRecipient(t *testing.T) {
	f := newHandoffCoreFixture(t)
	if f.recipients.projectID != "project-1" || f.recipients.taskID != "task-1" {
		t.Fatalf("recipient resolution was not project/task scoped: %#v", f.recipients)
	}
	f.recipients.id = "sender-owner"
	_, err := f.core.Publish(context.Background(), "sender-session", "self", f.handoff)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("sender must not select itself as recipient, got %v", err)
	}
}

func TestAcknowledgeUsesAuthenticatedRecipient(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.actAs("different-principal")
	if _, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptReceived); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("non-recipient must not acknowledge, got %v", err)
	}
	f.actAs("recipient")
	record, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptReceived)
	if err != nil || record.Acknowledgement == nil || record.Acknowledgement.ReceiverID != "recipient" {
		t.Fatalf("authenticated recipient acknowledgement failed: %#v %v", record, err)
	}
}

func TestPublishRetriesAreIdempotentAndContradictionsConflict(t *testing.T) {
	f := newHandoffCoreFixture(t)
	replayed, err := f.core.Publish(context.Background(), "sender-session", "recipient-selector", f.handoff)
	if err != nil || replayed.Digest != f.record.Digest {
		t.Fatalf("identical publish retry must return the original handoff: %#v %v", replayed, err)
	}

	changed := f.handoff
	changed.Objective = "contradictory reuse of the same handoff ID"
	f.recipients.id = "different-recipient"
	if _, err := f.core.Publish(context.Background(), "sender-session", "recipient-selector", changed); !errors.Is(err, agentops.ErrHandoffConflict) {
		t.Fatalf("contradictory publish retry must conflict, got %v", err)
	}
}

func TestAcknowledgeRetriesAreIdempotentAndContradictionsConflict(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.actAs("recipient")
	first, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptReceived)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptReceived)
	if err != nil || replayed.Acknowledgement == nil || replayed.Acknowledgement.AcknowledgedAt != first.Acknowledgement.AcknowledgedAt {
		t.Fatalf("identical acknowledgement retry must return the stored receipt: %#v %v", replayed, err)
	}
	if _, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptDeclined); !errors.Is(err, agentops.ErrHandoffConflict) {
		t.Fatalf("contradictory acknowledgement retry must conflict, got %v", err)
	}
}

func TestContinueCreatesNewRequestedSessionWithExactHandoffContext(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.acknowledge(t)
	record, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if record.Continuation == nil {
		t.Fatal("continuation record is missing")
	}
	continuation := record.Continuation
	if continuation.Session.SessionID == "sender-session" ||
		continuation.Session.State != agentops.SessionRequested ||
		continuation.EntryPack.PackID != continuation.Session.EntryPackID ||
		continuation.EntryPack.Digest != continuation.EntryPackDigest {
		t.Fatalf("continuation did not persist a new Requested session and matching pack: %#v", continuation)
	}
	found := false
	for _, item := range continuation.EntryPack.Handoffs {
		if item.Source.ID == f.record.Handoff.HandoffID && item.Source.Digest == f.record.Digest {
			found = true
		}
	}
	if !found || len(continuation.EntryPack.StaleReferences) != 0 {
		t.Fatalf("continuation context did not bind the fresh exact handoff: %#v", continuation.EntryPack)
	}
	if f.sessions.registerCalls != 1 {
		t.Fatalf("expected one requested session registration, got %d", f.sessions.registerCalls)
	}
}

func TestContinueRejectsNonRecipientAndDeclinedReceipt(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.actAs("someone-else")
	if _, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("non-recipient must not continue, got %v", err)
	}

	f.actAs("recipient")
	if _, err := f.core.Acknowledge(context.Background(), f.record.Handoff.HandoffID, f.record.Digest, agentops.HandoffReceiptDeclined); err != nil {
		t.Fatal(err)
	}
	if _, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest); !errors.Is(err, agentops.ErrHandoffDeclined) {
		t.Fatalf("declined receipt should return the specific declined error, got %v", err)
	}
}

func TestContinueRejectsExistingManagedSessionIDBeforeLifecycleTransition(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.acknowledge(t)
	f.sessions.managed["continuation-session"] = ManagedSession{
		OwnerID: "unrelated-owner",
		Lifecycle: agentops.SessionLifecycle{
			SessionID: "continuation-session", ProjectID: "other-project", TaskID: "other-task",
			State: agentops.SessionCompleted, UpdatedAt: f.clock(),
		},
	}
	if _, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest); !errors.Is(err, ErrSessionIDConflict) {
		t.Fatalf("existing managed session ID must be rejected before continuation, got %v", err)
	}
	loaded, err := f.core.lifecycle.Get(context.Background(), f.record.Handoff.HandoffID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Continuation != nil || f.sessions.registerCalls != 0 {
		t.Fatal("session ID collision must not leave an orphaned continued handoff")
	}
}

func TestContinueBlocksStaleSourceContext(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.acknowledge(t)
	f.packs.stale = true
	if _, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest); err == nil {
		t.Fatal("stale source context must block continuation")
	}
	loaded, err := f.core.lifecycle.Get(context.Background(), f.record.Handoff.HandoffID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Continuation != nil || f.sessions.registerCalls != 0 {
		t.Fatal("stale context must not commit or register a continuation")
	}
}

func TestContinueRetryReconcilesStoredPackAfterRegistrationFailure(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.acknowledge(t)
	f.sessions.registerErrs = []error{errors.New("temporary repository failure")}
	if _, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest); err == nil {
		t.Fatal("first registration should fail")
	}
	stored, err := f.core.lifecycle.Get(context.Background(), f.record.Handoff.HandoffID)
	if err != nil || stored.Continuation == nil {
		t.Fatalf("continuation should be durably recorded before failed registration: %#v %v", stored, err)
	}
	storedDigest := stored.Continuation.EntryPack.Digest
	if f.packs.calls != 1 || f.sessionIDs.calls != 1 {
		t.Fatalf("first continuation should build and allocate once; pack=%d IDs=%d", f.packs.calls, f.sessionIDs.calls)
	}

	// Any rebuild would fail, proving retry uses the stored exact Entry Pack.
	f.packs.err = errors.New("pack factory must not run on continuation retry")
	retried, err := f.core.Continue(context.Background(), f.record.Handoff.HandoffID, f.record.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if retried.Continuation == nil || retried.Continuation.EntryPack.Digest != storedDigest {
		t.Fatalf("retry did not reconcile from the stored continuation: %#v", retried.Continuation)
	}
	if f.packs.calls != 1 || f.sessionIDs.calls != 1 || f.sessions.registerCalls != 2 {
		t.Fatalf("retry should reuse pack/session ID and retry registration only; pack=%d IDs=%d registrations=%d",
			f.packs.calls, f.sessionIDs.calls, f.sessions.registerCalls)
	}
	if got := f.sessions.registered["continuation-session"].Digest; got != storedDigest {
		t.Fatalf("registered pack digest %s differs from stored digest %s", got, storedDigest)
	}
}

func TestReviewRequiresScopedAuthorizationAndRejectsSelfReview(t *testing.T) {
	f := newHandoffCoreFixture(t)
	submissionID := strings.Repeat("b", 32)
	candidateDigest := strings.Repeat("c", 64)

	// The original sender cannot review its own handoff, even if the injected
	// authorizer would otherwise allow the operation.
	f.reviewAuth.err = nil
	_, err := f.core.ReviewStagedArtifact(context.Background(), f.record.Handoff.HandoffID, f.record.Digest,
		submissionID, candidateDigest, agentops.HandoffArtifactApproved)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("sender self-review must be rejected, got %v", err)
	}
	if f.reviewAuth.calls != 0 || f.verifier.calls != 0 {
		t.Fatal("self-review must be rejected before authorization or staging verification")
	}

	f.actAs("independent-reviewer")
	f.reviewAuth.err = errors.New("no project-scoped review grant")
	if _, err := f.core.ReviewStagedArtifact(context.Background(), f.record.Handoff.HandoffID, f.record.Digest,
		submissionID, candidateDigest, agentops.HandoffArtifactApproved); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("missing scoped review grant must deny, got %v", err)
	}
	f.reviewAuth.err = nil
	record, err := f.core.ReviewStagedArtifact(context.Background(), f.record.Handoff.HandoffID, f.record.Digest,
		submissionID, candidateDigest, agentops.HandoffArtifactApproved)
	if err != nil {
		t.Fatal(err)
	}
	if len(record.ArtifactReviews) != 1 || record.ArtifactReviews[0].ReviewerID != "independent-reviewer" ||
		record.ArtifactReviews[0].Disposition != agentops.HandoffArtifactApproved {
		t.Fatalf("review record was not created for the authenticated independent reviewer: %#v", record.ArtifactReviews)
	}
	request := f.reviewAuth.request
	if request.PrincipalID != "independent-reviewer" || request.ProjectID != "project-1" ||
		request.TaskID != "task-1" || request.HandoffID != f.record.Handoff.HandoffID ||
		request.HandoffDigest != f.record.Digest || request.HandoffActorID != "sender-owner" ||
		request.SubmissionID != submissionID || request.CandidateDigest != candidateDigest {
		t.Fatalf("review authorization was not bound to the exact project/task/handoff/submission: %#v", request)
	}
	if f.verifier.calls != 1 || f.verifier.projectID != "project-1" || f.verifier.taskID != "task-1" ||
		f.verifier.actorID != "sender-owner" || f.verifier.submissionID != submissionID ||
		f.verifier.digest != candidateDigest {
		t.Fatalf("review did not reverify the exact immutable Staging submission: %#v", f.verifier)
	}
}

func TestReviewPreservesStagingCancellation(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.actAs("independent-reviewer")
	f.verifier.err = context.DeadlineExceeded
	_, err := f.core.ReviewStagedArtifact(context.Background(), f.record.Handoff.HandoffID, f.record.Digest,
		strings.Repeat("b", 32), strings.Repeat("c", 64), agentops.HandoffArtifactApproved)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("review must preserve a Staging deadline error, got %v", err)
	}
	if f.verifier.calls != 1 {
		t.Fatalf("expected Staging verification to receive the review request, got %d calls", f.verifier.calls)
	}
}

func TestReviewPreservesAuthorizationCancellation(t *testing.T) {
	f := newHandoffCoreFixture(t)
	f.actAs("independent-reviewer")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := f.core.ReviewStagedArtifact(ctx, f.record.Handoff.HandoffID, f.record.Digest,
		strings.Repeat("b", 32), strings.Repeat("c", 64), agentops.HandoffArtifactApproved)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("review must preserve request cancellation, got %v", err)
	}
}
