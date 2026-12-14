package agentops

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	ErrGrantNotFound       = errors.New("permission grant not found")
	ErrGrantAlreadyExists  = errors.New("permission grant already exists")
	ErrGrantAlreadyRevoked = errors.New("permission grant is already revoked")
)

// PermissionGrantStore is the replaceable boundary for approved grants.
// Implementations must return only grants in the requested session/project scope.
type PermissionGrantStore interface {
	List(ctx context.Context, sessionID, projectID string) ([]PermissionGrant, error)
	Add(ctx context.Context, grant PermissionGrant) error
	Revoke(ctx context.Context, sessionID, projectID, grantID string) error
}

// InMemoryPermissionGrantStore is a process-local prototype for tests and
// wiring work. It is not durable: grants disappear when the process exits.
type InMemoryPermissionGrantStore struct {
	mu     sync.RWMutex
	grants map[string]PermissionGrant
}

func NewInMemoryPermissionGrantStore() *InMemoryPermissionGrantStore {
	return &InMemoryPermissionGrantStore{grants: make(map[string]PermissionGrant)}
}

func (store *InMemoryPermissionGrantStore) List(ctx context.Context, sessionID, projectID string) ([]PermissionGrant, error) {
	if err := validateStoreContext(ctx); err != nil {
		return nil, err
	}
	if sessionID == "" || projectID == "" {
		return nil, errors.New("session and project IDs are required to list permission grants")
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	grants := make([]PermissionGrant, 0)
	for _, grant := range store.grants {
		if grant.SessionID == sessionID && grant.ProjectID == projectID {
			grants = append(grants, grant)
		}
	}
	sort.Slice(grants, func(i, j int) bool { return grants[i].GrantID < grants[j].GrantID })
	return grants, nil
}

func (store *InMemoryPermissionGrantStore) Add(ctx context.Context, grant PermissionGrant) error {
	if err := validateStoreContext(ctx); err != nil {
		return err
	}
	if err := validatePermissionGrant(grant); err != nil {
		return err
	}
	if !grant.RevokedAt.IsZero() {
		return errors.New("a new permission grant cannot already be revoked")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.grants[grant.GrantID]; exists {
		return ErrGrantAlreadyExists
	}
	grant.ApprovedAt = grant.ApprovedAt.UTC()
	if !grant.ExpiresAt.IsZero() {
		grant.ExpiresAt = grant.ExpiresAt.UTC()
	}
	store.grants[grant.GrantID] = grant
	return nil
}

func (store *InMemoryPermissionGrantStore) Revoke(ctx context.Context, sessionID, projectID, grantID string) error {
	if err := validateStoreContext(ctx); err != nil {
		return err
	}
	if sessionID == "" || projectID == "" || grantID == "" {
		return errors.New("session, project and grant IDs are required")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	grant, exists := store.grants[grantID]
	if !exists || grant.SessionID != sessionID || grant.ProjectID != projectID {
		return ErrGrantNotFound
	}
	if !grant.RevokedAt.IsZero() {
		return ErrGrantAlreadyRevoked
	}
	grant.RevokedAt = time.Now().UTC()
	store.grants[grantID] = grant
	return nil
}

// PermissionAuthorizer resolves grants for trusted Local Core session state.
// The session argument must come from Core-owned state, never an agent request.
type PermissionAuthorizer struct {
	store PermissionGrantStore
	now   func() time.Time
}

func NewPermissionAuthorizer(store PermissionGrantStore) (*PermissionAuthorizer, error) {
	if store == nil {
		return nil, errors.New("permission grant store is required")
	}
	return &PermissionAuthorizer{store: store, now: time.Now}, nil
}

func (authorizer *PermissionAuthorizer) Authorize(ctx context.Context, session SessionLifecycle, request AuthorizationRequest) (AuthorizationDecision, error) {
	if authorizer == nil || authorizer.store == nil {
		return AuthorizationDecision{}, errors.New("permission authorizer is unavailable")
	}
	if err := validateStoreContext(ctx); err != nil {
		return AuthorizationDecision{}, err
	}
	// The evaluation time comes from the trusted Core clock, not the requesting
	// agent. This prevents timestamp backdating to bypass expiry or revocation.
	request.At = authorizer.now().UTC()
	// Do not query the store when the caller's requested scope differs from the
	// trusted session identity. The pure resolver returns the explicit denial.
	if request.SessionID != session.SessionID || request.ProjectID != session.ProjectID {
		return ResolvePermission(session, nil, request)
	}
	grants, err := authorizer.store.List(ctx, session.SessionID, session.ProjectID)
	if err != nil {
		return AuthorizationDecision{}, fmt.Errorf("load session permission grants: %w", err)
	}
	return ResolvePermission(session, grants, request)
}

// Execute is the in-process enforcement seam for an operation handler. A denied
// request never invokes action. Callers must derive Resource from trusted,
// canonical authority data and must not expose an unguarded alternate path.
func (authorizer *PermissionAuthorizer) Execute(ctx context.Context, session SessionLifecycle, request AuthorizationRequest, action func(context.Context) error) (AuthorizationDecision, error) {
	if action == nil {
		return AuthorizationDecision{}, errors.New("authorized action callback is required")
	}
	decision, err := authorizer.Authorize(ctx, session, request)
	if err != nil {
		return decision, err
	}
	if !decision.Allowed {
		return decision, ErrPermissionDenied
	}
	if err := action(ctx); err != nil {
		return decision, err
	}
	return decision, nil
}

func validateStoreContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	return ctx.Err()
}
