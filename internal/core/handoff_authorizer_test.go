package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

type testHandoffReviewPermissionSource struct {
	session    agentops.SessionLifecycle
	grants     []agentops.PermissionGrant
	err        error
	principal  string
	projectID  string
	taskID     string
	calls      int
}

func (s *testHandoffReviewPermissionSource) GetHandoffReviewSession(_ context.Context, principalID, projectID, taskID string) (agentops.SessionLifecycle, []agentops.PermissionGrant, error) {
	s.calls++
	s.principal, s.projectID, s.taskID = principalID, projectID, taskID
	return s.session, s.grants, s.err
}

func TestPermissionGrantHandoffReviewAuthorizerRequiresExactGrant(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	session := agentops.SessionLifecycle{
		SessionID: "review-session", ProjectID: "project-1", TaskID: "task-1",
		State: agentops.SessionRunning,
	}
	source := &testHandoffReviewPermissionSource{
		session: session,
		grants: []agentops.PermissionGrant{{
			GrantID: "review-handoff-1", SessionID: session.SessionID, ProjectID: session.ProjectID,
			Resource: agentops.PermissionResource{Kind: "handoff", ID: "handoff-1"},
			Operation: agentops.PermissionHandoffReview, ApprovedAt: now.Add(-time.Minute),
		}},
	}
	authorizer, err := NewPermissionGrantHandoffReviewAuthorizer(source, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	request := HandoffReviewAuthorization{
		PrincipalID: "reviewer-1", ProjectID: "project-1", TaskID: "task-1",
		HandoffID: "handoff-1", HandoffDigest: "digest-1", HandoffActorID: "sender-1",
		SubmissionID: "submission-1", CandidateDigest: "candidate-digest",
	}
	if err := authorizer.AuthorizeHandoffReview(context.Background(), request); err != nil {
		t.Fatalf("exact session/project/handoff grant should authorize: %v", err)
	}
	if source.calls != 1 || source.principal != request.PrincipalID ||
		source.projectID != request.ProjectID || source.taskID != request.TaskID {
		t.Fatalf("review session resolution was not bound to authenticated principal and project/task: %#v", source)
	}
}

func TestPermissionGrantHandoffReviewAuthorizerRejectsWrongScopeAndWildcard(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	request := HandoffReviewAuthorization{
		PrincipalID: "reviewer-1", ProjectID: "project-1", TaskID: "task-1",
		HandoffID: "handoff-1", HandoffDigest: "digest-1",
	}
	session := agentops.SessionLifecycle{
		SessionID: "review-session", ProjectID: "project-1", TaskID: "task-1",
		State: agentops.SessionRunning,
	}
	exactGrant := agentops.PermissionGrant{
		GrantID: "review-handoff-1", SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource: agentops.PermissionResource{Kind: "handoff", ID: request.HandoffID},
		Operation: agentops.PermissionHandoffReview, ApprovedAt: now.Add(-time.Minute),
	}
	tests := []struct {
		name    string
		session agentops.SessionLifecycle
		grants  []agentops.PermissionGrant
	}{
		{
			name: "different project", session: agentops.SessionLifecycle{
				SessionID: session.SessionID, ProjectID: "project-2", TaskID: session.TaskID, State: agentops.SessionRunning,
			}, grants: []agentops.PermissionGrant{exactGrant},
		},
		{
			name: "different task", session: agentops.SessionLifecycle{
				SessionID: session.SessionID, ProjectID: session.ProjectID, TaskID: "task-2", State: agentops.SessionRunning,
			}, grants: []agentops.PermissionGrant{exactGrant},
		},
		{
			name: "different handoff", session: session, grants: []agentops.PermissionGrant{{
				GrantID: "other-handoff", SessionID: session.SessionID, ProjectID: session.ProjectID,
				Resource: agentops.PermissionResource{Kind: "handoff", ID: "handoff-2"},
				Operation: agentops.PermissionHandoffReview, ApprovedAt: now.Add(-time.Minute),
			}},
		},
		{
			name: "wildcard resource", session: session, grants: []agentops.PermissionGrant{{
				GrantID: "wildcard-review", SessionID: session.SessionID, ProjectID: session.ProjectID,
				Resource: agentops.PermissionResource{Kind: "handoff", ID: "*"},
				Operation: agentops.PermissionHandoffReview, ApprovedAt: now.Add(-time.Minute),
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := &testHandoffReviewPermissionSource{session: test.session, grants: test.grants}
			authorizer, err := NewPermissionGrantHandoffReviewAuthorizer(source, func() time.Time { return now })
			if err != nil {
				t.Fatal(err)
			}
			if err := authorizer.AuthorizeHandoffReview(context.Background(), request); !errors.Is(err, ErrNotAuthorized) {
				t.Fatalf("mismatched or wildcard grant must deny, got %v", err)
			}
		})
	}
}

func TestPermissionGrantHandoffReviewAuthorizerFailsClosedOnUnavailableSource(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	source := &testHandoffReviewPermissionSource{err: errors.New("grant store unavailable")}
	authorizer, err := NewPermissionGrantHandoffReviewAuthorizer(source, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	request := HandoffReviewAuthorization{
		PrincipalID: "reviewer-1", ProjectID: "project-1", TaskID: "task-1",
		HandoffID: "handoff-1", HandoffDigest: "digest-1",
	}
	if err := authorizer.AuthorizeHandoffReview(context.Background(), request); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("unavailable review grant source must deny, got %v", err)
	}
}
