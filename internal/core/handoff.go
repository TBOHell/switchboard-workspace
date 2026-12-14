// Package core contains trusted Local Core orchestration services.
// It composes authenticated identity and canonical records with provider-neutral domain services.
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

var (
	ErrUnauthenticated = errors.New("authenticated principal is unavailable")
	ErrNotAuthorized   = errors.New("principal is not authorized for this handoff operation")
	ErrSessionMissing  = errors.New("managed session was not found")
)

// Principal is produced only by the trusted authentication boundary. Request
// payloads must never be used to construct this value.
type Principal struct {
	ID string
}

type AuthenticatedPrincipalSource interface {
	CurrentPrincipal(ctx context.Context) (Principal, error)
}

type ManagedSession struct {
	Lifecycle agentops.SessionLifecycle
	OwnerID   string
}

type ManagedSessionRepository interface {
	GetManagedSession(ctx context.Context, sessionID string) (ManagedSession, error)
	// RegisterRequestedSession must be idempotent for the same session ID,
	// Entry Pack ID and owner. A conflicting reuse must fail.
	RegisterRequestedSession(ctx context.Context, ownerID string, session agentops.SessionLifecycle, pack agentops.EntryPack) error
}

type RecipientDirectory interface {
	// ResolveRecipient maps a user/agent selector to a canonical principal ID.
	ResolveRecipient(ctx context.Context, selector string) (string, error)
}

type ContinueEntryPackFactory interface {
	BuildContinueEntryPack(ctx context.Context, handoff agentops.HandoffLifecycleRecord, createdAt time.Time) (agentops.EntryPack, error)
}

type ContinuationSessionIDSource interface {
	// SessionIDForHandoff must return the same ID for retries of one handoff.
	SessionIDForHandoff(ctx context.Context, handoffID string) (string, error)
}

type HandoffReviewAuthorization struct {
	PrincipalID     string
	ProjectID       string
	HandoffID       string
	SubmissionID    string
	CandidateDigest string
}

// HandoffReviewAuthorizer evaluates the reviewer against the exact project,
// handoff, submission and candidate digest. Implementations must fail closed.
type HandoffReviewAuthorizer interface {
	AuthorizeHandoffReview(ctx context.Context, request HandoffReviewAuthorization) error
}

type HandoffCore struct {
	principals AuthenticatedPrincipalSource
	sessions   ManagedSessionRepository
	recipients RecipientDirectory
	packs      ContinueEntryPackFactory
	sessionIDs ContinuationSessionIDSource
	reviewAuth HandoffReviewAuthorizer
	lifecycle  *agentops.HandoffLifecycleService
	now        func() time.Time
}

type HandoffCoreDependencies struct {
	Principals AuthenticatedPrincipalSource
	Sessions   ManagedSessionRepository
	Recipients RecipientDirectory
	Packs      ContinueEntryPackFactory
	SessionIDs ContinuationSessionIDSource
	ReviewAuth HandoffReviewAuthorizer
	Lifecycle  *agentops.HandoffLifecycleService
	Clock      func() time.Time
}

func NewHandoffCore(deps HandoffCoreDependencies) (*HandoffCore, error) {
	if deps.Principals == nil || deps.Sessions == nil || deps.Recipients == nil ||
		deps.Packs == nil || deps.SessionIDs == nil || deps.ReviewAuth == nil || deps.Lifecycle == nil {
		return nil, errors.New("handoff Core requires principal, session, recipient, pack, session ID, review authorization and lifecycle dependencies")
	}
	clock := deps.Clock
	if clock == nil {
		clock = time.Now
	}
	return &HandoffCore{
		principals: deps.Principals, sessions: deps.Sessions, recipients: deps.Recipients,
		packs: deps.Packs, sessionIDs: deps.SessionIDs, reviewAuth: deps.ReviewAuth,
		lifecycle: deps.Lifecycle, now: clock,
	}, nil
}

func (core *HandoffCore) principal(ctx context.Context) (Principal, error) {
	if ctx == nil {
		return Principal{}, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return Principal{}, err
	}
	principal, err := core.principals.CurrentPrincipal(ctx)
	if err != nil || strings.TrimSpace(principal.ID) == "" || strings.TrimSpace(principal.ID) != principal.ID {
		return Principal{}, ErrUnauthenticated
	}
	return principal, nil
}

// Publish resolves sender and recipient identities from trusted Core sources;
// identity fields inside the handoff are assertions to validate, not credentials.
func (core *HandoffCore) Publish(ctx context.Context, senderSessionID, recipientSelector string, handoff agentops.Handoff) (agentops.HandoffLifecycleRecord, error) {
	principal, err := core.principal(ctx)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if strings.TrimSpace(senderSessionID) == "" || strings.TrimSpace(senderSessionID) != senderSessionID {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	sender, err := core.sessions.GetManagedSession(ctx, senderSessionID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("%w: %v", ErrSessionMissing, err)
	}
	if sender.OwnerID != principal.ID || sender.Lifecycle.SessionID != senderSessionID ||
		sender.Lifecycle.ProjectID != handoff.ProjectID || sender.Lifecycle.TaskID != handoff.TaskID ||
		handoff.Actor.ID != principal.ID || handoff.Actor.SessionID != senderSessionID {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	recipientID, err := core.recipients.ResolveRecipient(ctx, recipientSelector)
	if err != nil || strings.TrimSpace(recipientID) == "" || strings.TrimSpace(recipientID) != recipientID {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	return core.lifecycle.Publish(ctx, sender.Lifecycle, recipientID, handoff)
}

// Acknowledge binds receipt to the authenticated recipient, not a caller-supplied ID.
func (core *HandoffCore) Acknowledge(ctx context.Context, handoffID, digest string, disposition agentops.HandoffReceiptDisposition) (agentops.HandoffLifecycleRecord, error) {
	principal, err := core.principal(ctx)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	record, err := core.lifecycle.Get(ctx, handoffID)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if record.RecipientID != principal.ID || record.Digest != digest {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	return core.lifecycle.Acknowledge(ctx, handoffID, digest, principal.ID, disposition)
}

// Continue creates a fresh Entry Pack and a new Requested session. Session IDs
// are stable per handoff so a retry can finish registration after an interrupted
// Core request without creating a competing continuation.
func (core *HandoffCore) Continue(ctx context.Context, handoffID, digest string) (agentops.HandoffLifecycleRecord, error) {
	principal, err := core.principal(ctx)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	record, err := core.lifecycle.Get(ctx, handoffID)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if record.RecipientID != principal.ID || record.Digest != digest {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	if record.Acknowledgement == nil || record.Acknowledgement.Disposition != agentops.HandoffReceiptReceived {
		return agentops.HandoffLifecycleRecord{}, agentops.ErrHandoffNotAcknowledged
	}
	now := core.now().UTC()
	pack, err := core.packs.BuildContinueEntryPack(ctx, record, now)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("build current continuation Entry Pack: %w", err)
	}
	if err := agentops.ValidateEntryPack(pack); err != nil {
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("validate continuation Entry Pack: %w", err)
	}
	if pack.CreatedAt.Before(record.Acknowledgement.AcknowledgedAt) || now.Before(pack.CreatedAt) {
		return agentops.HandoffLifecycleRecord{}, errors.New("continuation Entry Pack timestamp is outside the permitted interval")
	}
	sessionID, err := core.sessionIDs.SessionIDForHandoff(ctx, handoffID)
	if err != nil || strings.TrimSpace(sessionID) == "" || strings.TrimSpace(sessionID) != sessionID {
		return agentops.HandoffLifecycleRecord{}, errors.New("Core could not allocate a canonical continuation session ID")
	}
	continued, err := core.lifecycle.StartContinuation(ctx, handoffID, digest, principal.ID, sessionID, pack)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if continued.Continuation == nil {
		return agentops.HandoffLifecycleRecord{}, errors.New("lifecycle returned no continuation record")
	}
	if err := core.sessions.RegisterRequestedSession(ctx, principal.ID, continued.Continuation.Session, pack); err != nil {
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("register requested continuation session (retry with the same handoff to reconcile): %w", err)
	}
	return continued, nil
}

// ReviewStagedArtifact resolves the handoff from the authoritative lifecycle
// store, authorizes the reviewer against the exact project and candidate, then
// lets Agent Operations re-verify the immutable Staging submission.
func (core *HandoffCore) ReviewStagedArtifact(ctx context.Context, handoffID, digest, submissionID, candidateDigest string, disposition agentops.HandoffArtifactReviewDisposition) (agentops.HandoffLifecycleRecord, error) {
	principal, err := core.principal(ctx)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	record, err := core.lifecycle.Get(ctx, handoffID)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if record.Digest != digest {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	request := HandoffReviewAuthorization{
		PrincipalID: principal.ID, ProjectID: record.Handoff.ProjectID,
		HandoffID: handoffID, SubmissionID: submissionID, CandidateDigest: candidateDigest,
	}
	if err := core.reviewAuth.AuthorizeHandoffReview(ctx, request); err != nil {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	return core.lifecycle.ReviewStagedArtifact(ctx, handoffID, digest, submissionID, candidateDigest, principal.ID, disposition)
}
