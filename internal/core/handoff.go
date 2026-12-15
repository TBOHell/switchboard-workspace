// Package core contains trusted Local Core orchestration services.
// It composes authenticated identity and canonical records with provider-neutral domain services.
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

var (
	ErrUnauthenticated   = errors.New("authenticated principal is unavailable")
	ErrNotAuthorized     = errors.New("principal is not authorized for this handoff operation")
	ErrSessionMissing    = errors.New("managed session was not found")
	ErrSessionIDConflict = errors.New("continuation session ID is already in use")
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
	// GetManagedSession resolves registered sessions; ErrSessionMissing means
	// no managed session is registered. ID availability is enforced by the
	// atomic reservation operation below, not by a separate lookup.
	GetManagedSession(ctx context.Context, sessionID string) (ManagedSession, error)
	// ReserveContinuationSessionID atomically reserves a globally unique session
	// ID for one owner/handoff pair. Repeating the same reservation is idempotent;
	// a different handoff or an existing session must return ErrSessionIDConflict.
	ReserveContinuationSessionID(ctx context.Context, ownerID, handoffID, sessionID string) error
	// RegisterRequestedSession promotes that reservation and must be idempotent
	// for the same session ID, Entry Pack ID and owner. A conflicting reuse fails.
	RegisterRequestedSession(ctx context.Context, ownerID string, session agentops.SessionLifecycle, pack agentops.EntryPack) error
}

type RecipientDirectory interface {
	// ResolveRecipient maps a selector to a canonical principal eligible for
	// this exact project/task. Implementations must not resolve the sender as recipient.
	ResolveRecipient(ctx context.Context, selector, projectID, taskID string) (string, error)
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
	TaskID          string
	HandoffID       string
	HandoffDigest   string
	HandoffActorID  string
	SubmissionID    string
	CandidateDigest string
}

// HandoffReviewAuthorizer evaluates the reviewer against the exact project,
// task, handoff, submission and candidate digest. Implementations must resolve
// the reviewer's trusted managed session and delegate to agentops.ResolvePermission
// using PermissionHandoffReview and resource handoff:<HandoffID>. Broad capability
// lists and wildcard resources/operations are not valid review authority.
type HandoffReviewAuthorizer interface {
	AuthorizeHandoffReview(ctx context.Context, request HandoffReviewAuthorization) error
}

// HandoffReviewPermissionSource resolves the reviewer's currently active
// managed session and exact grants from trusted Core-owned records. It must
// prove that the canonical session belongs to principalID and exactly matches
// projectID/taskID; it must never fall back to a role or wildcard capability.
type HandoffReviewPermissionSource interface {
	GetHandoffReviewSession(ctx context.Context, principalID, projectID, taskID string) (agentops.SessionLifecycle, []agentops.PermissionGrant, error)
}

// PermissionGrantHandoffReviewAuthorizer adapts the ADR-0025 resolver to the
// handoff review boundary. It accepts only an exact handoff.review grant.
type PermissionGrantHandoffReviewAuthorizer struct {
	source HandoffReviewPermissionSource
	now    func() time.Time
}

func NewPermissionGrantHandoffReviewAuthorizer(source HandoffReviewPermissionSource, clock func() time.Time) (*PermissionGrantHandoffReviewAuthorizer, error) {
	if source == nil {
		return nil, errors.New("handoff review permission source is required")
	}
	if clock == nil {
		clock = time.Now
	}
	return &PermissionGrantHandoffReviewAuthorizer{source: source, now: clock}, nil
}

func (authorizer *PermissionGrantHandoffReviewAuthorizer) AuthorizeHandoffReview(ctx context.Context, request HandoffReviewAuthorization) error {
	if authorizer == nil || authorizer.source == nil || ctx == nil {
		return ErrNotAuthorized
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if request.PrincipalID == "" || request.ProjectID == "" || request.TaskID == "" ||
		request.HandoffID == "" || request.HandoffDigest == "" {
		return ErrNotAuthorized
	}
	session, grants, err := authorizer.source.GetHandoffReviewSession(ctx, request.PrincipalID, request.ProjectID, request.TaskID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return ErrNotAuthorized
	}
	if session.ProjectID != request.ProjectID || session.TaskID != request.TaskID || session.SessionID == "" {
		return ErrNotAuthorized
	}
	decision, err := agentops.ResolvePermission(session, grants, agentops.AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: request.ProjectID,
		Resource:  agentops.PermissionResource{Kind: "handoff", ID: request.HandoffID},
		Operation: agentops.PermissionHandoffReview, At: authorizer.now().UTC(),
	})
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return ErrNotAuthorized
	}
	if !decision.Allowed {
		return ErrNotAuthorized
	}
	return nil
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
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Principal{}, ctxErr
		}
		return Principal{}, ErrUnauthenticated
	}
	if strings.TrimSpace(principal.ID) == "" || strings.TrimSpace(principal.ID) != principal.ID ||
		strings.IndexFunc(principal.ID, unicode.IsControl) >= 0 {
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
	recipientID, err := core.recipients.ResolveRecipient(ctx, recipientSelector, handoff.ProjectID, handoff.TaskID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	if strings.TrimSpace(recipientID) == "" || strings.TrimSpace(recipientID) != recipientID ||
		recipientID == principal.ID {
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

// Continue creates a fresh Entry Pack and a new Requested session. Once the
// lifecycle record contains a continuation, every retry reconciles from its
// persisted session and exact Entry Pack; it never rebuilds context or allocates
// a new continuation identity.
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

	if record.Continuation != nil {
		stored := record.Continuation
		pack := stored.EntryPack
		if stored.HandoffDigest != digest || stored.ReceiverID != principal.ID ||
			stored.EntryPackDigest != pack.Digest || stored.EntryPackID != pack.PackID ||
			stored.Session.EntryPackID != pack.PackID {
			return agentops.HandoffLifecycleRecord{}, agentops.ErrHandoffConflict
		}
		if err := agentops.ValidateEntryPack(pack); err != nil {
			return agentops.HandoffLifecycleRecord{}, fmt.Errorf("stored continuation Entry Pack is invalid: %w", err)
		}
		if len(pack.StaleReferences) != 0 {
			return agentops.HandoffLifecycleRecord{}, errors.New("stored continuation Entry Pack is stale")
		}
		if err := core.sessions.RegisterRequestedSession(ctx, principal.ID, stored.Session, pack); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return agentops.HandoffLifecycleRecord{}, ctxErr
			}
			return agentops.HandoffLifecycleRecord{}, fmt.Errorf("reconcile requested continuation session from stored handoff record: %w", err)
		}
		return record, nil
	}

	if record.Acknowledgement == nil {
		return agentops.HandoffLifecycleRecord{}, agentops.ErrHandoffNotAcknowledged
	}
	if record.Acknowledgement.Disposition == agentops.HandoffReceiptDeclined {
		return agentops.HandoffLifecycleRecord{}, agentops.ErrHandoffDeclined
	}
	if record.Acknowledgement.Disposition != agentops.HandoffReceiptReceived {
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
	if len(pack.StaleReferences) != 0 {
		return agentops.HandoffLifecycleRecord{}, errors.New("stale source context blocks handoff continuation")
	}
	if pack.ProjectID != record.Handoff.ProjectID || pack.TaskID != record.Handoff.TaskID ||
		pack.Mode != agentops.TaskModeContinue || pack.ContinuationHandoff != handoffID {
		return agentops.HandoffLifecycleRecord{}, errors.New("continuation Entry Pack does not match the handoff project/task")
	}
	if pack.CreatedAt.Before(record.Acknowledgement.AcknowledgedAt) || now.Before(pack.CreatedAt) {
		return agentops.HandoffLifecycleRecord{}, errors.New("continuation Entry Pack timestamp is outside the permitted interval")
	}
	sessionID, err := core.sessionIDs.SessionIDForHandoff(ctx, handoffID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("Core could not allocate a continuation session ID: %w", err)
	}
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(sessionID) != sessionID ||
		strings.IndexFunc(sessionID, unicode.IsControl) >= 0 {
		return agentops.HandoffLifecycleRecord{}, errors.New("Core could not allocate a canonical continuation session ID")
	}
	// Reserve the ID atomically before the lifecycle's one-way transition. A
	// read-then-write check alone would leave a collision race with another
	// session creator. The same handoff may safely retry this reservation.
	if err := core.sessions.ReserveContinuationSessionID(ctx, principal.ID, handoffID, sessionID); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		if errors.Is(err, ErrSessionIDConflict) {
			return agentops.HandoffLifecycleRecord{}, ErrSessionIDConflict
		}
		return agentops.HandoffLifecycleRecord{}, fmt.Errorf("reserve continuation session ID: %w", err)
	}
	continued, err := core.lifecycle.StartContinuation(ctx, handoffID, digest, principal.ID, sessionID, pack)
	if err != nil {
		return agentops.HandoffLifecycleRecord{}, err
	}
	if continued.Continuation == nil {
		return agentops.HandoffLifecycleRecord{}, errors.New("lifecycle returned no continuation record")
	}
	storedPack := continued.Continuation.EntryPack
	if err := core.sessions.RegisterRequestedSession(ctx, principal.ID, continued.Continuation.Session, storedPack); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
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
	sender, err := core.sessions.GetManagedSession(ctx, record.SenderSessionID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	if sender.Lifecycle.SessionID != record.SenderSessionID ||
		sender.OwnerID != record.Handoff.Actor.ID ||
		principal.ID == sender.OwnerID {
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	request := HandoffReviewAuthorization{
		PrincipalID: principal.ID, ProjectID: record.Handoff.ProjectID, TaskID: record.Handoff.TaskID,
		HandoffID: handoffID, HandoffDigest: digest, HandoffActorID: record.Handoff.Actor.ID,
		SubmissionID: submissionID, CandidateDigest: candidateDigest,
	}
	if err := core.reviewAuth.AuthorizeHandoffReview(ctx, request); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return agentops.HandoffLifecycleRecord{}, ctxErr
		}
		return agentops.HandoffLifecycleRecord{}, ErrNotAuthorized
	}
	return core.lifecycle.ReviewStagedArtifact(ctx, handoffID, digest, submissionID, candidateDigest, principal.ID, disposition)
}
