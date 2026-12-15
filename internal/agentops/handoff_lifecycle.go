package agentops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type HandoffLifecycleState string

const (
	HandoffStatePublished    HandoffLifecycleState = "published"
	HandoffStateAcknowledged HandoffLifecycleState = "acknowledged"
	HandoffStateDeclined     HandoffLifecycleState = "declined"
	HandoffStateContinued    HandoffLifecycleState = "continued"
)

type HandoffReceiptDisposition string

const (
	HandoffReceiptReceived HandoffReceiptDisposition = "received"
	HandoffReceiptDeclined HandoffReceiptDisposition = "declined"
)

type HandoffArtifactReviewDisposition string

const (
	HandoffArtifactApproved     HandoffArtifactReviewDisposition = "approved"
	HandoffArtifactRejected     HandoffArtifactReviewDisposition = "rejected"
	HandoffArtifactNeedsChanges HandoffArtifactReviewDisposition = "needs_changes"
	HandoffArtifactStale        HandoffArtifactReviewDisposition = "stale"
)

var (
	ErrHandoffNotFound         = errors.New("handoff not found")
	ErrHandoffConflict         = errors.New("handoff lifecycle conflict")
	ErrHandoffNotAcknowledged  = errors.New("handoff has not been acknowledged")
	ErrHandoffDeclined         = errors.New("handoff receipt was declined")
	ErrStagedSubmissionMissing = errors.New("staged submission verifier is unavailable")
)

// HandoffAcknowledgement records receipt by the intended recipient. It is not
// approval of artifacts, acceptance of work, or a permission grant.
type HandoffAcknowledgement struct {
	HandoffID      string                    `json:"handoff_id"`
	HandoffDigest  string                    `json:"handoff_digest"`
	ReceiverID     string                    `json:"receiver_id"`
	Disposition    HandoffReceiptDisposition `json:"disposition"`
	AcknowledgedAt time.Time                 `json:"acknowledged_at"`
}

// HandoffContinuation binds a reviewed context handoff to a new requested session.
// It does not start an adapter or grant any permissions.
type HandoffContinuation struct {
	HandoffID       string           `json:"handoff_id"`
	HandoffDigest   string           `json:"handoff_digest"`
	ReceiverID      string           `json:"receiver_id"`
	Session         SessionLifecycle `json:"session"`
	EntryPackID     string           `json:"entry_pack_id"`
	EntryPackDigest string           `json:"entry_pack_digest"`
	EntryPack       EntryPack        `json:"entry_pack"`
	CreatedAt       time.Time        `json:"created_at"`
}

// HandoffArtifactReview is a review decision over one immutable staged submission.
// Approval means ready for a separate authority-specific apply step; it never applies.
type HandoffArtifactReview struct {
	HandoffID         string                           `json:"handoff_id"`
	HandoffDigest     string                           `json:"handoff_digest"`
	ArtifactReference string                           `json:"artifact_reference"`
	SubmissionID      string                           `json:"submission_id"`
	CandidateDigest   string                           `json:"candidate_digest"`
	ReviewerID        string                           `json:"reviewer_id"`
	Disposition       HandoffArtifactReviewDisposition `json:"disposition"`
	ReviewedAt        time.Time                        `json:"reviewed_at"`
}

type HandoffLifecycleRecord struct {
	Handoff         Handoff                 `json:"handoff"`
	Digest          string                  `json:"digest"`
	SenderSessionID string                  `json:"sender_session_id"`
	RecipientID     string                  `json:"recipient_id"`
	PublishedAt     time.Time               `json:"published_at"`
	State           HandoffLifecycleState   `json:"state"`
	Acknowledgement *HandoffAcknowledgement `json:"acknowledgement,omitempty"`
	Continuation    *HandoffContinuation    `json:"continuation,omitempty"`
	ArtifactReviews []HandoffArtifactReview `json:"artifact_reviews"`
}

// StagedSubmissionVerifier must load the submission from the trusted Staging
// boundary and verify project, task, actor, ID and exact candidate digest.
type StagedSubmissionVerifier interface {
	VerifyStagedSubmission(ctx context.Context, projectID, taskID, actorID, submissionID, candidateDigest string) error
}

// HandoffLifecycleStore is the replaceable persistence boundary. The prototype
// implementation below is in-memory; it is not durable.
type HandoffLifecycleStore interface {
	Create(ctx context.Context, record HandoffLifecycleRecord) error
	Get(ctx context.Context, handoffID string) (HandoffLifecycleRecord, error)
	Acknowledge(ctx context.Context, acknowledgement HandoffAcknowledgement) (HandoffLifecycleRecord, error)
	Continue(ctx context.Context, continuation HandoffContinuation) (HandoffLifecycleRecord, error)
	ReviewArtifact(ctx context.Context, review HandoffArtifactReview) (HandoffLifecycleRecord, error)
}

type InMemoryHandoffLifecycleStore struct {
	mu                 sync.RWMutex
	records            map[string]HandoffLifecycleRecord
	continuationOwners map[string]string
}

func NewInMemoryHandoffLifecycleStore() *InMemoryHandoffLifecycleStore {
	return &InMemoryHandoffLifecycleStore{
		records:            make(map[string]HandoffLifecycleRecord),
		continuationOwners: make(map[string]string),
	}
}

func (store *InMemoryHandoffLifecycleStore) Create(ctx context.Context, record HandoffLifecycleRecord) error {
	if err := validateHandoffStoreContext(ctx); err != nil {
		return err
	}
	if err := validateHandoffLifecycleRecord(record); err != nil {
		return err
	}
	copy, err := cloneHandoffLifecycleRecord(record)
	if err != nil {
		return err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if existing, ok := store.records[record.Handoff.HandoffID]; ok {
		if existing.Digest == record.Digest && existing.SenderSessionID == record.SenderSessionID &&
			existing.RecipientID == record.RecipientID {
			return nil
		}
		return ErrHandoffConflict
	}
	store.records[record.Handoff.HandoffID] = copy
	return nil
}

func (store *InMemoryHandoffLifecycleStore) Get(ctx context.Context, handoffID string) (HandoffLifecycleRecord, error) {
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	record, ok := store.records[handoffID]
	if !ok {
		return HandoffLifecycleRecord{}, ErrHandoffNotFound
	}
	return cloneHandoffLifecycleRecord(record)
}

func (store *InMemoryHandoffLifecycleStore) Acknowledge(ctx context.Context, acknowledgement HandoffAcknowledgement) (HandoffLifecycleRecord, error) {
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	record, ok := store.records[acknowledgement.HandoffID]
	if !ok {
		return HandoffLifecycleRecord{}, ErrHandoffNotFound
	}
	if acknowledgement.HandoffDigest != record.Digest || acknowledgement.ReceiverID != record.RecipientID ||
		!validHandoffReceiptDisposition(acknowledgement.Disposition) ||
		acknowledgement.AcknowledgedAt.IsZero() || acknowledgement.AcknowledgedAt.Before(record.PublishedAt) {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	if record.Acknowledgement != nil {
		old := record.Acknowledgement
		if old.HandoffDigest == acknowledgement.HandoffDigest &&
			old.ReceiverID == acknowledgement.ReceiverID && old.Disposition == acknowledgement.Disposition {
			return cloneHandoffLifecycleRecord(record)
		}
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	copy := acknowledgement
	copy.AcknowledgedAt = copy.AcknowledgedAt.UTC()
	record.Acknowledgement = &copy
	if copy.Disposition == HandoffReceiptReceived {
		record.State = HandoffStateAcknowledged
	} else {
		record.State = HandoffStateDeclined
	}
	store.records[acknowledgement.HandoffID] = record
	return cloneHandoffLifecycleRecord(record)
}

func (store *InMemoryHandoffLifecycleStore) Continue(ctx context.Context, continuation HandoffContinuation) (HandoffLifecycleRecord, error) {
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	record, ok := store.records[continuation.HandoffID]
	if !ok {
		return HandoffLifecycleRecord{}, ErrHandoffNotFound
	}
	pack := continuation.EntryPack
	if ValidateEntryPack(pack) != nil || len(pack.StaleReferences) != 0 ||
		pack.Mode != TaskModeContinue || pack.ContinuationHandoff != record.Handoff.HandoffID ||
		pack.ProjectID != record.Handoff.ProjectID || pack.TaskID != record.Handoff.TaskID ||
		pack.PackID != continuation.EntryPackID || pack.Digest != continuation.EntryPackDigest ||
		!pack.CreatedAt.UTC().Equal(continuation.CreatedAt.UTC()) {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	handoffBound := false
	for _, item := range pack.Handoffs {
		if item.Source.ID == record.Handoff.HandoffID && item.Source.Digest == record.Digest {
			handoffBound = true
			break
		}
	}
	if !handoffBound || continuation.HandoffDigest != record.Digest || record.Acknowledgement == nil ||
		record.Acknowledgement.Disposition != HandoffReceiptReceived ||
		continuation.ReceiverID != record.RecipientID ||
		continuation.Session.ProjectID != record.Handoff.ProjectID ||
		continuation.Session.TaskID != record.Handoff.TaskID ||
		!canonicalHandoffIdentity(continuation.Session.SessionID) || continuation.Session.SessionID == record.SenderSessionID ||
		continuation.Session.State != SessionRequested ||
		continuation.Session.EntryPackID != continuation.EntryPackID ||
		continuation.Session.UpdatedAt.IsZero() || !continuation.Session.UpdatedAt.Equal(continuation.CreatedAt) ||
		len(continuation.Session.History) != 0 ||
		continuation.EntryPackID == "" || !validSHA256(continuation.EntryPackDigest) ||
		continuation.CreatedAt.IsZero() ||
		continuation.CreatedAt.Before(record.Acknowledgement.AcknowledgedAt) {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	if record.Continuation != nil {
		old := record.Continuation
		if old.ReceiverID == continuation.ReceiverID &&
			old.Session.SessionID == continuation.Session.SessionID &&
			old.EntryPackDigest == continuation.EntryPackDigest &&
			old.HandoffDigest == continuation.HandoffDigest {
			return cloneHandoffLifecycleRecord(record)
		}
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	if owner, exists := store.continuationOwners[continuation.Session.SessionID]; exists && owner != continuation.HandoffID {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	copy := continuation
	copy.CreatedAt = copy.CreatedAt.UTC()
	record.Continuation = &copy
	record.State = HandoffStateContinued
	store.continuationOwners[continuation.Session.SessionID] = continuation.HandoffID
	store.records[continuation.HandoffID] = record
	return cloneHandoffLifecycleRecord(record)
}

func (store *InMemoryHandoffLifecycleStore) ReviewArtifact(ctx context.Context, review HandoffArtifactReview) (HandoffLifecycleRecord, error) {
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	record, ok := store.records[review.HandoffID]
	if !ok {
		return HandoffLifecycleRecord{}, ErrHandoffNotFound
	}
	if review.HandoffDigest != record.Digest || !canonicalHandoffIdentity(review.ReviewerID) ||
		!validSubmissionID(review.SubmissionID) || !validSHA256(review.CandidateDigest) ||
		review.ArtifactReference != "staging:submission:"+review.SubmissionID ||
		review.ReviewedAt.IsZero() || !validArtifactReviewDisposition(review.Disposition) {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	matched := false
	for _, artifact := range record.Handoff.ChangedArtifacts {
		if artifact.Reference == review.ArtifactReference && artifact.Digest == review.CandidateDigest &&
			artifact.ChangeType != "deleted" {
			matched = true
			break
		}
	}
	if !matched {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	for _, old := range record.ArtifactReviews {
		if old.SubmissionID == review.SubmissionID {
			if old.HandoffDigest == review.HandoffDigest &&
				old.ArtifactReference == review.ArtifactReference &&
				old.CandidateDigest == review.CandidateDigest &&
				old.ReviewerID == review.ReviewerID && old.Disposition == review.Disposition {
				return cloneHandoffLifecycleRecord(record)
			}
			return HandoffLifecycleRecord{}, ErrHandoffConflict
		}
	}
	review.ReviewedAt = review.ReviewedAt.UTC()
	record.ArtifactReviews = append(record.ArtifactReviews, review)
	sort.Slice(record.ArtifactReviews, func(i, j int) bool {
		return record.ArtifactReviews[i].SubmissionID < record.ArtifactReviews[j].SubmissionID
	})
	store.records[review.HandoffID] = record
	return cloneHandoffLifecycleRecord(record)
}

// HandoffLifecycleService keeps receipt, continuation and staged-artifact review
// separate. Its clock and caller identities must be supplied by trusted Core code.
type HandoffLifecycleService struct {
	store    HandoffLifecycleStore
	verifier StagedSubmissionVerifier
	now      func() time.Time
}

// NewHandoffLifecycleService accepts at most one injected clock. The same
// trusted UTC clock should be shared with Core orchestration in composition.
func NewHandoffLifecycleService(store HandoffLifecycleStore, verifier StagedSubmissionVerifier, clocks ...func() time.Time) (*HandoffLifecycleService, error) {
	if store == nil {
		return nil, errors.New("handoff lifecycle store is required")
	}
	if len(clocks) > 1 {
		return nil, errors.New("handoff lifecycle service accepts one clock")
	}
	clock := time.Now
	if len(clocks) == 1 && clocks[0] != nil {
		clock = clocks[0]
	}
	return &HandoffLifecycleService{store: store, verifier: verifier, now: clock}, nil
}

// Publish creates an immutable handoff from a terminal sender session. It does
// not transfer authority or approve any changed artifact.
func (service *HandoffLifecycleService) Publish(ctx context.Context, sender SessionLifecycle, recipientID string, handoff Handoff) (HandoffLifecycleRecord, error) {
	if service == nil || service.store == nil {
		return HandoffLifecycleRecord{}, errors.New("handoff lifecycle service is unavailable")
	}
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	if !handoffSessionTerminal(sender.State) ||
		!canonicalHandoffIdentity(sender.SessionID) || !canonicalHandoffIdentity(sender.ProjectID) ||
		!canonicalHandoffIdentity(sender.TaskID) || sender.UpdatedAt.IsZero() ||
		!canonicalHandoffIdentity(handoff.HandoffID) || !canonicalHandoffIdentity(handoff.ProjectID) ||
		!canonicalHandoffIdentity(handoff.TaskID) || !canonicalHandoffIdentity(handoff.Actor.ID) ||
		handoff.ProjectID != sender.ProjectID || handoff.TaskID != sender.TaskID ||
		!canonicalHandoffIdentity(recipientID) {
		return HandoffLifecycleRecord{}, errors.New("handoff must bind to a terminal sender session, matching project/task and intended recipient")
	}
	if handoff.CreatedAt.IsZero() || handoff.CreatedAt.Before(sender.UpdatedAt) {
		return HandoffLifecycleRecord{}, errors.New("handoff creation time must not predate the terminal sender session")
	}
	if handoff.Actor.SessionID != "" && handoff.Actor.SessionID != sender.SessionID {
		return HandoffLifecycleRecord{}, errors.New("handoff actor session does not match the sender session")
	}
	if handoff.Actor.Kind == "managed_agent" && handoff.Actor.SessionID != sender.SessionID {
		return HandoffLifecycleRecord{}, errors.New("managed-agent handoff must explicitly bind its sender session")
	}
	digest, err := handoff.Digest()
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	now := service.now().UTC()
	if now.Before(handoff.CreatedAt) {
		return HandoffLifecycleRecord{}, errors.New("handoff publication time predates handoff creation")
	}
	record := HandoffLifecycleRecord{
		Handoff: handoff, Digest: digest, SenderSessionID: sender.SessionID,
		RecipientID: recipientID, PublishedAt: now, State: HandoffStatePublished,
		ArtifactReviews: []HandoffArtifactReview{},
	}
	if err := service.store.Create(ctx, record); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	return service.store.Get(ctx, handoff.HandoffID)
}

// Get returns a detached lifecycle record from the authoritative lifecycle store.
// Core orchestration must use this accessor rather than injecting a second store
// that could disagree about handoff state.
func (service *HandoffLifecycleService) Get(ctx context.Context, handoffID string) (HandoffLifecycleRecord, error) {
	if service == nil || service.store == nil {
		return HandoffLifecycleRecord{}, errors.New("handoff lifecycle service is unavailable")
	}
	if err := validateHandoffStoreContext(ctx); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	if !canonicalHandoffIdentity(handoffID) {
		return HandoffLifecycleRecord{}, errors.New("canonical handoff ID is required")
	}
	return service.store.Get(ctx, handoffID)
}

// Acknowledge records receipt by the exact intended recipient. The receiver ID
// must be resolved from trusted Core identity, not copied from an agent payload.
func (service *HandoffLifecycleService) Acknowledge(ctx context.Context, handoffID, handoffDigest, receiverID string, disposition HandoffReceiptDisposition) (HandoffLifecycleRecord, error) {
	if service == nil || service.store == nil {
		return HandoffLifecycleRecord{}, errors.New("handoff lifecycle service is unavailable")
	}
	record, err := service.store.Get(ctx, handoffID)
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	if record.Digest != handoffDigest || record.RecipientID != receiverID {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	now := service.now().UTC()
	return service.store.Acknowledge(ctx, HandoffAcknowledgement{
		HandoffID: handoffID, HandoffDigest: handoffDigest, ReceiverID: receiverID,
		Disposition: disposition, AcknowledgedAt: now,
	})
}

// StartContinuation creates a new Requested session from an acknowledged handoff.
// It requires a validated Continue Entry Pack which explicitly contains the same
// handoff. It does not launch an adapter or grant permissions.
func (service *HandoffLifecycleService) StartContinuation(ctx context.Context, handoffID, handoffDigest, receiverID, newSessionID string, pack EntryPack) (HandoffLifecycleRecord, error) {
	if service == nil || service.store == nil {
		return HandoffLifecycleRecord{}, errors.New("handoff lifecycle service is unavailable")
	}
	record, err := service.store.Get(ctx, handoffID)
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	if record.Digest != handoffDigest {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	if record.Acknowledgement == nil {
		return HandoffLifecycleRecord{}, ErrHandoffNotAcknowledged
	}
	if record.Acknowledgement.Disposition == HandoffReceiptDeclined {
		return HandoffLifecycleRecord{}, ErrHandoffDeclined
	}
	if record.RecipientID != receiverID || record.Acknowledgement.ReceiverID != receiverID {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	if err := ValidateEntryPack(pack); err != nil {
		return HandoffLifecycleRecord{}, fmt.Errorf("validate continuation Entry Pack: %w", err)
	}
	if pack.Mode != TaskModeContinue || pack.ContinuationHandoff != handoffID ||
		pack.ProjectID != record.Handoff.ProjectID || pack.TaskID != record.Handoff.TaskID {
		return HandoffLifecycleRecord{}, errors.New("continuation Entry Pack does not match the acknowledged handoff project/task")
	}
	if len(pack.StaleReferences) != 0 {
		return HandoffLifecycleRecord{}, errors.New("stale source context blocks handoff continuation")
	}
	found := false
	for _, item := range pack.Handoffs {
		if item.Source.ID == handoffID && item.Source.Digest == record.Digest {
			found = true
			break
		}
	}
	if !found {
		return HandoffLifecycleRecord{}, errors.New("continuation Entry Pack does not contain the exact acknowledged handoff digest")
	}
	if !canonicalHandoffIdentity(newSessionID) || newSessionID == record.SenderSessionID {
		return HandoffLifecycleRecord{}, errors.New("continuation requires a new session ID distinct from the sender session")
	}
	now := service.now().UTC()
	createdAt := pack.CreatedAt.UTC()
	if createdAt.Before(record.Acknowledgement.AcknowledgedAt) || now.Before(createdAt) {
		return HandoffLifecycleRecord{}, errors.New("continuation Entry Pack must be created after receipt and not in the future")
	}
	session, err := NewSessionLifecycle(newSessionID, pack.ProjectID, pack.TaskID, pack.PackID, createdAt)
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	return service.store.Continue(ctx, HandoffContinuation{
		HandoffID: handoffID, HandoffDigest: handoffDigest, ReceiverID: receiverID,
		Session: session, EntryPackID: pack.PackID, EntryPackDigest: pack.Digest,
		EntryPack: pack, CreatedAt: createdAt,
	})
}

// ReviewStagedArtifact records a review decision only after the exact immutable
// staging submission has been verified. An approved review is not an apply.
func (service *HandoffLifecycleService) ReviewStagedArtifact(ctx context.Context, handoffID, handoffDigest, submissionID, candidateDigest, reviewerID string, disposition HandoffArtifactReviewDisposition) (HandoffLifecycleRecord, error) {
	if service == nil || service.store == nil {
		return HandoffLifecycleRecord{}, errors.New("handoff lifecycle service is unavailable")
	}
	if service.verifier == nil {
		return HandoffLifecycleRecord{}, ErrStagedSubmissionMissing
	}
	if !validSubmissionID(submissionID) || !validSHA256(candidateDigest) || !canonicalHandoffIdentity(reviewerID) ||
		!validArtifactReviewDisposition(disposition) {
		return HandoffLifecycleRecord{}, errors.New("staged artifact review requires canonical submission/digest/reviewer and disposition")
	}
	record, err := service.store.Get(ctx, handoffID)
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	if record.Digest != handoffDigest {
		return HandoffLifecycleRecord{}, ErrHandoffConflict
	}
	reference := "staging:submission:" + submissionID
	matched := false
	for _, artifact := range record.Handoff.ChangedArtifacts {
		if artifact.Reference == reference && artifact.Digest == candidateDigest &&
			artifact.ChangeType != "deleted" {
			matched = true
			break
		}
	}
	if !matched {
		return HandoffLifecycleRecord{}, errors.New("handoff does not declare this exact staged submission and digest")
	}
	if err := service.verifier.VerifyStagedSubmission(ctx, record.Handoff.ProjectID, record.Handoff.TaskID,
		record.Handoff.Actor.ID, submissionID, candidateDigest); err != nil {
		return HandoffLifecycleRecord{}, fmt.Errorf("verify staged submission before review: %w", err)
	}
	review := HandoffArtifactReview{
		HandoffID: handoffID, HandoffDigest: handoffDigest,
		ArtifactReference: reference, SubmissionID: submissionID, CandidateDigest: candidateDigest,
		ReviewerID: reviewerID, Disposition: disposition, ReviewedAt: service.now().UTC(),
	}
	return service.store.ReviewArtifact(ctx, review)
}

func validateHandoffLifecycleRecord(record HandoffLifecycleRecord) error {
	digest, err := record.Handoff.Digest()
	if err != nil {
		return err
	}
	if digest != record.Digest || !canonicalHandoffIdentity(record.SenderSessionID) ||
		!canonicalHandoffIdentity(record.RecipientID) || record.PublishedAt.IsZero() ||
		record.PublishedAt.Before(record.Handoff.CreatedAt) ||
		(record.Handoff.Actor.SessionID != "" && record.Handoff.Actor.SessionID != record.SenderSessionID) ||
		(record.Handoff.Actor.Kind == "managed_agent" && record.Handoff.Actor.SessionID != record.SenderSessionID) ||
		record.State != HandoffStatePublished || record.Acknowledgement != nil ||
		record.Continuation != nil || record.ArtifactReviews == nil {
		return errors.New("initial handoff lifecycle record is invalid")
	}
	return nil
}

func cloneHandoffLifecycleRecord(record HandoffLifecycleRecord) (HandoffLifecycleRecord, error) {
	data, err := json.Marshal(record)
	if err != nil {
		return HandoffLifecycleRecord{}, err
	}
	var clone HandoffLifecycleRecord
	if err := json.Unmarshal(data, &clone); err != nil {
		return HandoffLifecycleRecord{}, err
	}
	return clone, nil
}

func validateHandoffStoreContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	return ctx.Err()
}

func canonicalHandoffIdentity(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsRune(value, 0)
}

func handoffSessionTerminal(state SessionState) bool {
	return state == SessionCompleted || state == SessionFailed ||
		state == SessionCancelled || state == SessionInterrupted
}

func validHandoffReceiptDisposition(value HandoffReceiptDisposition) bool {
	return value == HandoffReceiptReceived || value == HandoffReceiptDeclined
}

func validArtifactReviewDisposition(value HandoffArtifactReviewDisposition) bool {
	return value == HandoffArtifactApproved || value == HandoffArtifactRejected ||
		value == HandoffArtifactNeedsChanges || value == HandoffArtifactStale
}
