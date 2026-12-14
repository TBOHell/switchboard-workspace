package agentops

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestInMemoryPermissionGrantStoreScopesListsAndOrders(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	now := time.Now().UTC()
	grants := []PermissionGrant{
		testPermissionGrant("grant-b", "session-1", "project-1", now),
		testPermissionGrant("grant-a", "session-1", "project-1", now),
		testPermissionGrant("grant-other", "session-2", "project-1", now),
	}
	for _, grant := range grants {
		if err := store.Add(ctx, grant); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.List(ctx, "session-1", "project-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].GrantID != "grant-a" || got[1].GrantID != "grant-b" {
		t.Fatalf("unexpected scoped/sorted grants: %#v", got)
	}
}

func TestInMemoryPermissionGrantStoreRejectsInvalidAndDuplicateGrants(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	now := time.Now().UTC()
	grant := testPermissionGrant("grant-1", "session-1", "project-1", now)
	if err := store.Add(ctx, grant); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(ctx, grant); !errors.Is(err, ErrGrantAlreadyExists) {
		t.Fatalf("duplicate grant error = %v", err)
	}
	invalid := testPermissionGrant("grant-2", "session-1", "project-1", now)
	invalid.Resource.Kind = "network_destination"
	if err := store.Add(ctx, invalid); err == nil {
		t.Fatal("mismatched operation/resource grant should be rejected")
	}
	revoked := testPermissionGrant("grant-3", "session-1", "project-1", now)
	revoked.RevokedAt = now.Add(time.Minute)
	if err := store.Add(ctx, revoked); err == nil {
		t.Fatal("new grant must not be pre-revoked")
	}
}

func TestPermissionAuthorizerExecuteDeniesWithoutCallingAction(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	authorizer, err := NewPermissionAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "file", ID: "project/docs/a.md"},
		Operation: PermissionFileWrite, At: now,
	}
	called := false
	decision, err := authorizer.Execute(ctx, session, request, func(context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrPermissionDenied) || decision.Allowed || called {
		t.Fatalf("denied operation was not blocked: decision=%#v called=%t err=%v", decision, called, err)
	}
}

func TestPermissionAuthorizerExecuteRunsOnlyAfterExactGrant(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	authorizer, err := NewPermissionAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "git_repository", ID: "repo-1"},
		Operation: PermissionGitCommit, At: now,
	}
	grant := PermissionGrant{
		GrantID: "grant-commit", SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource: request.Resource, Operation: request.Operation,
		ApprovedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
	}
	if err := store.Add(ctx, grant); err != nil {
		t.Fatal(err)
	}
	calls := 0
	decision, err := authorizer.Execute(ctx, session, request, func(context.Context) error {
		calls++
		return nil
	})
	if err != nil || !decision.Allowed || decision.GrantID != grant.GrantID || calls != 1 {
		t.Fatalf("authorized operation did not execute exactly once: decision=%#v calls=%d err=%v", decision, calls, err)
	}
}

func TestPermissionAuthorizerRevocationBlocksSubsequentOperations(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	authorizer, err := NewPermissionAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "network_destination", ID: "https://api.example.test:443"},
		Operation: PermissionNetworkRequest, At: now,
	}
	grant := PermissionGrant{
		GrantID: "grant-network", SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource: request.Resource, Operation: request.Operation, ApprovedAt: now.Add(-time.Minute),
	}
	if err := store.Add(ctx, grant); err != nil {
		t.Fatal(err)
	}
	if err := store.Revoke(ctx, session.SessionID, session.ProjectID, grant.GrantID); err != nil {
		t.Fatal(err)
	}
	// A caller-supplied earlier timestamp must not bypass revocation; the
	// authorizer replaces it with the trusted Core clock.
	request.At = now.Add(-time.Hour)
	called := false
	decision, err := authorizer.Execute(ctx, session, request, func(context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrPermissionDenied) || decision.Allowed || called {
		t.Fatalf("revoked permission was not blocked: decision=%#v called=%t err=%v", decision, called, err)
	}
	if err := store.Revoke(ctx, session.SessionID, session.ProjectID, grant.GrantID); !errors.Is(err, ErrGrantAlreadyRevoked) {
		t.Fatalf("second revoke error = %v", err)
	}
	if err := store.Revoke(ctx, "other-session", session.ProjectID, grant.GrantID); !errors.Is(err, ErrGrantNotFound) {
		t.Fatalf("cross-session revoke should look like missing grant, got %v", err)
	}
}

func TestInMemoryPermissionGrantStoreRejectsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := NewInMemoryPermissionGrantStore()
	if _, err := store.List(ctx, "session-1", "project-1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled list error = %v", err)
	}
	if err := store.Add(ctx, testPermissionGrant("grant", "session-1", "project-1", time.Now())); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled add error = %v", err)
	}
}

func TestInMemoryPermissionGrantStoreConcurrentAddList(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPermissionGrantStore()
	now := time.Now().UTC()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			grant := testPermissionGrant("grant-"+string(rune('a'+i)), "session-1", "project-1", now)
			if err := store.Add(ctx, grant); err != nil {
				t.Errorf("add grant: %v", err)
			}
			if _, err := store.List(ctx, "session-1", "project-1"); err != nil {
				t.Errorf("list grants: %v", err)
			}
		}(i)
	}
	wg.Wait()
	grants, err := store.List(ctx, "session-1", "project-1")
	if err != nil || len(grants) != 16 {
		t.Fatalf("concurrent grants count=%d err=%v", len(grants), err)
	}
}

func testPermissionGrant(id, sessionID, projectID string, now time.Time) PermissionGrant {
	return PermissionGrant{
		GrantID: id, SessionID: sessionID, ProjectID: projectID,
		Resource:  PermissionResource{Kind: "file", ID: "project/docs/a.md"},
		Operation: PermissionFileRead, ApprovedAt: now.Add(-time.Minute),
	}
}
