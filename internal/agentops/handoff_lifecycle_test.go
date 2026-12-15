package agentops

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func newHandoffLifecycleFixture(t *testing.T) (*HandoffLifecycleService, *InMemoryHandoffLifecycleStore, SessionLifecycle, Handoff, time.Time) {
	t.Helper()
	base := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	sender := SessionLifecycle{
		SessionID: "sender-session-1", ProjectID: "project-1", TaskID: "task-1",
		EntryPackID: "sender-entry-1", State: SessionCompleted, UpdatedAt: base,
	}
	handoff := validHandoffFixture()
	handoff.HandoffID = "handoff-old"
	handoff.ProjectID = sender.ProjectID
	handoff.TaskID = sender.TaskID
	handoff.CreatedAt = base.Add(time.Second)
	handoff.Actor = HandoffActor{
		Kind: "managed_agent", ID: "agent-1", SessionID: sender.SessionID,
		RoleID: "developer", AdapterID: "local-cli", AdapterVersion: "1",
	}
	store := NewInMemoryHandoffLifecycleStore()
	service, err := NewHandoffLifecycleService(store, nil)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return base.Add(2 * time.Minute) }
	return service, store, sender, handoff, base
}

func TestPublishHandoffRequiresTerminalMatchingSender(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, base := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	if record.State != HandoffStatePublished || record.Digest == "" ||
		record.SenderSessionID != sender.SessionID || record.RecipientID != "recipient-agent-1" {
		t.Fatalf("unexpected published handoff: %#v", record)
	}
	// The store returns detached values; callers cannot mutate the stored handoff.
	record.Handoff.Objective = "tampered after publish"
	loaded, err := service.store.Get(ctx, handoff.HandoffID)
	if err != nil || loaded.Handoff.Objective != handoff.Objective {
		t.Fatalf("stored handoff was mutated through returned value: %#v %v", loaded, err)
	}

	active := sender
	active.State = SessionRunning
	if _, err := service.Publish(ctx, active, "recipient-agent-1", handoff); err == nil {
		t.Fatal("active sender session must not publish a final handoff")
	}
	wrongProject := handoff
	wrongProject.ProjectID = "other-project"
	if _, err := service.Publish(ctx, sender, "recipient-agent-1", wrongProject); err == nil {
		t.Fatal("cross-project handoff must be rejected")
	}
	wrongActor := handoff
	wrongActor.Actor.SessionID = "other-session"
	if _, err := service.Publish(ctx, sender, "recipient-agent-1", wrongActor); err == nil {
		t.Fatal("handoff actor session mismatch must be rejected")
	}
	tooEarly := handoff
	tooEarly.CreatedAt = base.Add(-time.Second)
	if _, err := service.Publish(ctx, sender, "recipient-agent-1", tooEarly); err == nil {
		t.Fatal("handoff timestamp before terminal sender state must be rejected")
	}
}

func TestHandoffAcknowledgementIsRecipientBoundAndIdempotent(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "other-agent", HandoffReceiptReceived); err == nil {
		t.Fatal("wrong recipient must not acknowledge handoff")
	}
	if _, err := service.Acknowledge(ctx, handoff.HandoffID, strings.Repeat("0", 64), "recipient-agent-1", HandoffReceiptReceived); err == nil {
		t.Fatal("wrong handoff digest must not acknowledge handoff")
	}
	acknowledged, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptReceived)
	if err != nil || acknowledged.State != HandoffStateAcknowledged ||
		acknowledged.Acknowledgement == nil ||
		acknowledged.Acknowledgement.Disposition != HandoffReceiptReceived {
		t.Fatalf("receipt acknowledgement failed: %#v %v", acknowledged, err)
	}
	// Retrying receipt delivery with a later timestamp is idempotent.
	service.now = func() time.Time { return acknowledged.Acknowledgement.AcknowledgedAt.Add(time.Minute) }
	replayed, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptReceived)
	if err != nil || replayed.Acknowledgement.AcknowledgedAt != acknowledged.Acknowledgement.AcknowledgedAt {
		t.Fatalf("same receipt replay must return original acknowledgement: %#v %v", replayed, err)
	}
	if _, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptDeclined); !errors.Is(err, ErrHandoffConflict) {
		t.Fatalf("contradictory receipt must conflict, got %v", err)
	}
}

func TestDeclinedHandoffCannotContinue(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	declined, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptDeclined)
	if err != nil || declined.State != HandoffStateDeclined {
		t.Fatalf("decline failed: %#v %v", declined, err)
	}
	pack := continuationEntryPack(t, handoff.HandoffID, record.Digest, declined.Acknowledgement.AcknowledgedAt.Add(time.Second))
	service.now = func() time.Time { return pack.CreatedAt.Add(time.Second) }
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-session", pack); !errors.Is(err, ErrHandoffDeclined) {
		t.Fatalf("declined handoff must not continue: %v", err)
	}
}

func TestContinuationRequiresAcknowledgedHandoffAndCreatesNewSession(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	pack := continuationEntryPack(t, handoff.HandoffID, record.Digest, service.now().Add(time.Second))
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-session-1", pack); !errors.Is(err, ErrHandoffNotAcknowledged) {
		t.Fatalf("unacknowledged handoff must not continue: %v", err)
	}
	ack, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptReceived)
	if err != nil {
		t.Fatal(err)
	}
	pack = continuationEntryPack(t, handoff.HandoffID, record.Digest, ack.Acknowledgement.AcknowledgedAt.Add(time.Second))
	service.now = func() time.Time { return pack.CreatedAt.Add(time.Second) }
	continued, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-session-1", pack)
	if err != nil {
		t.Fatal(err)
	}
	if continued.State != HandoffStateContinued || continued.Continuation == nil {
		t.Fatalf("continuation not recorded: %#v", continued)
	}
	newSession := continued.Continuation.Session
	if newSession.SessionID == sender.SessionID || newSession.State != SessionRequested ||
		newSession.EntryPackID != pack.PackID || continued.Continuation.EntryPackDigest != pack.Digest {
		t.Fatalf("continuation did not create a distinct requested session: %#v", newSession)
	}
	replayed, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-session-1", pack)
	if err != nil || replayed.Continuation.Session.SessionID != newSession.SessionID {
		t.Fatalf("same continuation retry must be idempotent: %#v %v", replayed, err)
	}
}

func TestContinuationRejectsTaskSessionAndHandoffSubstitution(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	ack, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", HandoffReceiptReceived)
	if err != nil {
		t.Fatal(err)
	}
	pack := continuationEntryPack(t, handoff.HandoffID, record.Digest, ack.Acknowledgement.AcknowledgedAt.Add(time.Second))
	service.now = func() time.Time { return pack.CreatedAt.Add(time.Second) }
	wrongTask := pack
	wrongTask.TaskID = "other-task"
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-1", wrongTask); err == nil {
		t.Fatal("entry pack task substitution must be rejected")
	}
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", sender.SessionID, pack); err == nil {
		t.Fatal("sender session reuse must be rejected")
	}
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-1", pack); err != nil {
		t.Fatal(err)
	}
	otherHandoff := continuationEntryPack(t, handoff.HandoffID, record.Digest, ack.Acknowledgement.AcknowledgedAt.Add(time.Second))
	otherHandoff.ContinuationHandoff = "other-handoff"
	otherHandoff.PackID, otherHandoff.Digest = calculateEntryPackDigest(otherHandoff)
	service.now = func() time.Time { return otherHandoff.CreatedAt.Add(time.Second) }
	if _, err := service.StartContinuation(ctx, handoff.HandoffID, record.Digest, "recipient-agent-1", "new-2", otherHandoff); err == nil {
		t.Fatal("entry pack referencing another handoff must be rejected")
	}
}

func TestHandoffArtifactReviewIsSeparateFromReceiptAndApply(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	submissionID := strings.Repeat("b", 32)
	candidateDigest := strings.Repeat("c", 64)
	handoff.ChangedArtifacts = []HandoffArtifact{{
		Reference: "staging:submission:" + submissionID, ChangeType: "proposed", Digest: candidateDigest,
	}}
	store := NewInMemoryHandoffLifecycleStore()
	verifier := &testStagedSubmissionVerifier{}
	service, err := NewHandoffLifecycleService(store, verifier)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 12, 14, 12, 2, 0, 0, time.UTC) }
	published, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	declined, err := service.Acknowledge(ctx, handoff.HandoffID, published.Digest, "recipient-agent-1", HandoffReceiptDeclined)
	if err != nil || declined.State != HandoffStateDeclined {
		t.Fatalf("receipt decline should be recorded independently of artifact review: %#v %v", declined, err)
	}
	reviewed, err := service.ReviewStagedArtifact(ctx, handoff.HandoffID, published.Digest, submissionID,
		candidateDigest, "human-reviewer-1", HandoffArtifactApproved)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviewed.ArtifactReviews) != 1 || reviewed.ArtifactReviews[0].Disposition != HandoffArtifactApproved ||
		reviewed.Continuation != nil || reviewed.Acknowledgement == nil ||
		reviewed.Acknowledgement.Disposition != HandoffReceiptDeclined || reviewed.State != HandoffStateDeclined {
		t.Fatalf("artifact review was incorrectly conflated with declined receipt or continuation: %#v", reviewed)
	}
	if verifier.calls != 1 || verifier.projectID != sender.ProjectID || verifier.taskID != sender.TaskID ||
		verifier.actorID != handoff.Actor.ID || verifier.submissionID != submissionID || verifier.digest != candidateDigest {
		t.Fatalf("staged artifact was not verified against handoff identity: %#v", verifier)
	}
	replayed, err := service.ReviewStagedArtifact(ctx, handoff.HandoffID, published.Digest, submissionID,
		candidateDigest, "human-reviewer-1", HandoffArtifactApproved)
	if err != nil || len(replayed.ArtifactReviews) != 1 {
		t.Fatalf("same review replay must be idempotent: %#v %v", replayed, err)
	}
	if _, err := service.ReviewStagedArtifact(ctx, handoff.HandoffID, published.Digest, submissionID,
		candidateDigest, "human-reviewer-2", HandoffArtifactRejected); !errors.Is(err, ErrHandoffConflict) {
		t.Fatalf("contradictory review must conflict: %v", err)
	}
}

func TestReviewRejectsUnlinkedStaleOrUnverifiedStagedArtifacts(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	submissionID := strings.Repeat("b", 32)
	candidateDigest := strings.Repeat("c", 64)
	handoff.ChangedArtifacts = []HandoffArtifact{{
		Reference: "staging:submission:" + submissionID, ChangeType: "proposed", Digest: candidateDigest,
	}}
	store := NewInMemoryHandoffLifecycleStore()
	verifier := &testStagedSubmissionVerifier{err: errors.New("submission digest mismatch")}
	service, err := NewHandoffLifecycleService(store, verifier)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 12, 14, 12, 2, 0, 0, time.UTC) }
	published, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ReviewStagedArtifact(ctx, handoff.HandoffID, published.Digest, submissionID,
		candidateDigest, "reviewer", HandoffArtifactApproved); err == nil {
		t.Fatal("unverified staging candidate must not be reviewable")
	}
	if _, err := service.ReviewStagedArtifact(ctx, handoff.HandoffID, published.Digest, strings.Repeat("d", 32),
		candidateDigest, "reviewer", HandoffArtifactApproved); err == nil {
		t.Fatal("artifact not linked to the handoff must not be reviewable")
	}
}

func continuationEntryPack(t *testing.T, handoffID, handoffDigest string, requestedAt time.Time) EntryPack {
	t.Helper()
	project, request, role, adapter := testEntryInputs()
	for i := range project.Handoffs {
		if project.Handoffs[i].Source.ID == handoffID {
			project.Handoffs[i].Source.Digest = handoffDigest
		}
	}
	request.Mode = TaskModeContinue
	request.ContinuationHandoffID = handoffID
	request.RequestedAt = requestedAt
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	return pack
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

func (verifier *testStagedSubmissionVerifier) VerifyStagedSubmission(ctx context.Context, projectID, taskID, actorID, submissionID, candidateDigest string) error {
	verifier.calls++
	verifier.projectID = projectID
	verifier.taskID = taskID
	verifier.actorID = actorID
	verifier.submissionID = submissionID
	verifier.digest = candidateDigest
	return verifier.err
}

func TestHandoffLifecycleStoreRejectsMalformedContinuationEnvelope(t *testing.T) {
	ctx := context.Background()
	service, store, sender, handoff, _ := newHandoffLifecycleFixture(t)
	record, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	acknowledged, err := service.Acknowledge(ctx, handoff.HandoffID, record.Digest,
		"recipient-agent-1", HandoffReceiptReceived)
	if err != nil {
		t.Fatal(err)
	}
	ackTime := acknowledged.Acknowledgement.AcknowledgedAt
	badSession := SessionLifecycle{
		SessionID: "new-session", ProjectID: sender.ProjectID, TaskID: sender.TaskID,
		EntryPackID: "entry-1", State: SessionRequested, UpdatedAt: ackTime.Add(time.Second),
		History: []SessionTransition{{From: SessionRequested, To: SessionResolved, At: ackTime}},
	}
	_, err = store.Continue(ctx, HandoffContinuation{
		HandoffID: handoff.HandoffID, HandoffDigest: record.Digest, ReceiverID: "recipient-agent-1",
		Session: badSession, EntryPackID: "entry-1", EntryPackDigest: strings.Repeat("d", 64),
		CreatedAt: ackTime.Add(2 * time.Second),
	})
	if !errors.Is(err, ErrHandoffConflict) {
		t.Fatalf("session history/updated time mismatch must be rejected by store: %v", err)
	}
}

// Concurrent receipt requests must produce one immutable disposition. The
// in-memory store serializes the transition; the losing contradictory request
// must observe a conflict rather than overwrite the winner.
func TestConcurrentHandoffReceiptsCannotOverwriteEachOther(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	published, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}

	dispositions := []HandoffReceiptDisposition{HandoffReceiptReceived, HandoffReceiptDeclined}
	errs := make([]error, len(dispositions))
	var wg sync.WaitGroup
	for i, disposition := range dispositions {
		wg.Add(1)
		go func(i int, disposition HandoffReceiptDisposition) {
			defer wg.Done()
			_, errs[i] = service.Acknowledge(ctx, handoff.HandoffID, published.Digest, "recipient-agent-1", disposition)
		}(i, disposition)
	}
	wg.Wait()

	successes, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrHandoffConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent receipt error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("want one successful receipt and one conflict, got successes=%d conflicts=%d errors=%v", successes, conflicts, errs)
	}
	record, err := service.store.Get(ctx, handoff.HandoffID)
	if err != nil || record.Acknowledgement == nil {
		t.Fatalf("winning receipt was not persisted in store: %#v %v", record, err)
	}
	if record.State != HandoffStateAcknowledged && record.State != HandoffStateDeclined {
		t.Fatalf("unexpected final receipt state %q", record.State)
	}
	if record.Acknowledgement.Disposition != HandoffReceiptReceived && record.Acknowledgement.Disposition != HandoffReceiptDeclined {
		t.Fatalf("unexpected final receipt disposition %q", record.Acknowledgement.Disposition)
	}
}

// Two concurrent continuation attempts may not bind one handoff to different
// new sessions. Exactly one requested session becomes the recorded continuation.
func TestConcurrentHandoffContinuationsChooseOneNewSession(t *testing.T) {
	ctx := context.Background()
	service, _, sender, handoff, _ := newHandoffLifecycleFixture(t)
	published, err := service.Publish(ctx, sender, "recipient-agent-1", handoff)
	if err != nil {
		t.Fatal(err)
	}
	acknowledged, err := service.Acknowledge(ctx, handoff.HandoffID, published.Digest, "recipient-agent-1", HandoffReceiptReceived)
	if err != nil {
		t.Fatal(err)
	}
	pack := continuationEntryPack(t, handoff.HandoffID, published.Digest, acknowledged.Acknowledgement.AcknowledgedAt.Add(time.Second))
	service.now = func() time.Time { return pack.CreatedAt.Add(time.Second) }

	sessionIDs := []string{"continuation-session-a", "continuation-session-b"}
	errs := make([]error, len(sessionIDs))
	var wg sync.WaitGroup
	for i, sessionID := range sessionIDs {
		wg.Add(1)
		go func(i int, sessionID string) {
			defer wg.Done()
			_, errs[i] = service.StartContinuation(ctx, handoff.HandoffID, published.Digest, "recipient-agent-1", sessionID, pack)
		}(i, sessionID)
	}
	wg.Wait()

	successes, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrHandoffConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent continuation error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("want one successful continuation and one conflict, got successes=%d conflicts=%d errors=%v", successes, conflicts, errs)
	}
	record, err := service.store.Get(ctx, handoff.HandoffID)
	if err != nil || record.Continuation == nil || record.State != HandoffStateContinued {
		t.Fatalf("winning continuation was not recorded: %#v %v", record, err)
	}
	winner := record.Continuation.Session.SessionID
	if winner != sessionIDs[0] && winner != sessionIDs[1] {
		t.Fatalf("unexpected continuation session ID %q", winner)
	}
}
