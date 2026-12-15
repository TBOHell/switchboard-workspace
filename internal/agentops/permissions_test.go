package agentops

import (
	"strings"
	"testing"
	"time"
)

func TestResolvePermissionDeniesByDefaultAndMatchesExactGrant(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "file", ID: "projects/p1/README.md"},
		Operation: PermissionFileWrite, At: now,
	}
	decision, err := ResolvePermission(session, nil, request)
	if err != nil || decision.Allowed || decision.Reason != "no_matching_grant" {
		t.Fatalf("empty grant set must deny: %#v %v", decision, err)
	}
	grant := PermissionGrant{
		GrantID: "approval-1", SessionID: "session-1", ProjectID: "project-1",
		Resource: request.Resource, Operation: PermissionFileWrite,
		ApprovedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
	}
	decision, err = ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || !decision.Allowed || decision.GrantID != "approval-1" {
		t.Fatalf("exact grant was not accepted: %#v %v", decision, err)
	}
}

func TestResolvePermissionRequiresExactSessionProjectResourceAndOperation(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	grant := PermissionGrant{
		GrantID: "approval-1", SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "file", ID: "docs/a.md"},
		Operation: PermissionFileRead, ApprovedAt: now.Add(-time.Minute),
	}
	tests := []struct {
		name    string
		request AuthorizationRequest
	}{
		{"other session", AuthorizationRequest{SessionID: "session-2", ProjectID: "project-1", Resource: grant.Resource, Operation: PermissionFileRead, At: now}},
		{"other project", AuthorizationRequest{SessionID: "session-1", ProjectID: "project-2", Resource: grant.Resource, Operation: PermissionFileRead, At: now}},
		{"other resource", AuthorizationRequest{SessionID: "session-1", ProjectID: "project-1", Resource: PermissionResource{Kind: "file", ID: "docs/b.md"}, Operation: PermissionFileRead, At: now}},
		{"other operation", AuthorizationRequest{SessionID: "session-1", ProjectID: "project-1", Resource: grant.Resource, Operation: PermissionFileWrite, At: now}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision, err := ResolvePermission(session, []PermissionGrant{grant}, test.request)
			if err != nil || decision.Allowed {
				t.Fatalf("scope mismatch must deny: %#v %v", decision, err)
			}
		})
	}
}

func TestResolvePermissionRejectsExpiredFutureAndMalformedGrants(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionPrepared}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "git_repository", ID: "repo-1"},
		Operation: PermissionGitPush, At: now,
	}
	base := PermissionGrant{
		GrantID: "approval-1", SessionID: "session-1", ProjectID: "project-1",
		Resource: request.Resource, Operation: request.Operation,
		ApprovedAt: now.Add(-time.Hour), ExpiresAt: now,
	}
	decision, err := ResolvePermission(session, []PermissionGrant{base}, request)
	if err != nil || decision.Allowed {
		t.Fatalf("grant expiring at evaluation time must deny: %#v %v", decision, err)
	}
	future := base
	future.ExpiresAt = time.Time{}
	future.ApprovedAt = now.Add(time.Minute)
	decision, err = ResolvePermission(session, []PermissionGrant{future}, request)
	if err != nil || decision.Allowed {
		t.Fatalf("future grant must deny: %#v %v", decision, err)
	}
	malformed := base
	malformed.GrantID = "bad"
	malformed.ExpiresAt = malformed.ApprovedAt
	if _, err := ResolvePermission(session, []PermissionGrant{malformed}, request); err == nil {
		t.Fatal("invalid expiry interval must be rejected")
	}
	duplicate := base
	duplicate.GrantID = base.GrantID
	if _, err := ResolvePermission(session, []PermissionGrant{base, duplicate}, request); err == nil {
		t.Fatal("duplicate grant IDs must be rejected")
	}
}

func TestResolvePermissionDeniesTerminalSessionsAndRejectsWildcards(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionCompleted}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "file", ID: "docs/a.md"},
		Operation: PermissionFileRead, At: now,
	}
	grant := PermissionGrant{
		GrantID: "approval-1", SessionID: "session-1", ProjectID: "project-1",
		Resource: request.Resource, Operation: request.Operation, ApprovedAt: now.Add(-time.Minute),
	}
	decision, err := ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || decision.Allowed || decision.Reason != "session_not_active" {
		t.Fatalf("terminal session must deny: %#v %v", decision, err)
	}
	request.Resource.ID = "*"
	if _, err := ResolvePermission(SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}, nil, request); err == nil {
		t.Fatal("wildcard resource must be rejected")
	}
	request.Resource.ID = "docs/a.md"
	request.Operation = PermissionOperation("git.*")
	if _, err := ResolvePermission(SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}, nil, request); err == nil {
		t.Fatal("wildcard operation must be rejected")
	}
}

func TestPermissionDecisionDoesNotDependOnRoleOrAdapter(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "network_destination", ID: "api.example.test"},
		Operation: PermissionNetworkRequest, At: now,
	}
	grant := PermissionGrant{
		GrantID: "approval-network", SessionID: "session-1", ProjectID: "project-1",
		Resource: request.Resource, Operation: request.Operation, ApprovedAt: now.Add(-time.Minute),
	}
	decision, err := ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || !decision.Allowed || strings.Contains(decision.Reason, "role") || strings.Contains(decision.Reason, "adapter") {
		t.Fatalf("authorization should be independent of role/adapter: %#v %v", decision, err)
	}
}

func TestResolvePermissionRejectsOperationResourceTypeConfusion(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "network_destination", ID: "api.example.test"},
		Operation: PermissionFileWrite, At: now,
	}
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("file write against a network destination must be rejected")
	}
	grant := PermissionGrant{
		GrantID: "bad-target", SessionID: "session-1", ProjectID: "project-1",
		Resource:  PermissionResource{Kind: "file", ID: "README.md"},
		Operation: PermissionNetworkRequest, ApprovedAt: now.Add(-time.Minute),
	}
	request.Resource = PermissionResource{Kind: "file", ID: "README.md"}
	request.Operation = PermissionFileRead
	if _, err := ResolvePermission(session, []PermissionGrant{grant}, request); err == nil {
		t.Fatal("malformed grant target/operation pairing must be rejected")
	}
}

func TestWorktreePermissionsRequireExactConfigurationDigest(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "git_repository", ID: "repo-1"},
		Operation: PermissionGitWorktreeCreate, At: now,
		ConfigurationDigest: strings.Repeat("a", 64),
	}
	grant := PermissionGrant{
		GrantID: "worktree-create", SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource: request.Resource, Operation: request.Operation,
		ConfigurationDigest: request.ConfigurationDigest, ApprovedAt: now.Add(-time.Minute),
	}
	decision, err := ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || !decision.Allowed {
		t.Fatalf("exact worktree configuration grant should allow: %#v %v", decision, err)
	}
	request.ConfigurationDigest = strings.Repeat("b", 64)
	decision, err = ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || decision.Allowed {
		t.Fatalf("different worktree configuration must deny: %#v %v", decision, err)
	}
	request.ConfigurationDigest = ""
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("worktree operation without configuration digest must fail closed")
	}
	request.ConfigurationDigest = strings.Repeat("A", 64)
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("uppercase configuration digest must be rejected")
	}
}

func TestNonWorktreePermissionsRejectConfigurationDigest(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "git_repository", ID: "repo-1"},
		Operation: PermissionGitCommit, At: now,
		ConfigurationDigest: strings.Repeat("a", 64),
	}
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("unrelated Git operation must reject worktree configuration binding")
	}
}

// Handoff review is an exact session/project/resource/operation grant. No
// wildcard or project-wide capability can substitute for this concrete grant.
func TestHandoffReviewPermissionRequiresExactScopeAndRejectsWildcards(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	session := SessionLifecycle{SessionID: "review-session", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: session.SessionID,
		ProjectID: session.ProjectID,
		Resource:  PermissionResource{Kind: "handoff", ID: "handoff-1"},
		Operation: PermissionHandoffReview,
		At:        now,
	}
	grant := PermissionGrant{
		GrantID:    "review-handoff-1",
		SessionID:  session.SessionID,
		ProjectID:  session.ProjectID,
		Resource:   request.Resource,
		Operation:  PermissionHandoffReview,
		ApprovedAt: now.Add(-time.Minute),
	}
	decision, err := ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || !decision.Allowed {
		t.Fatalf("exact handoff review grant should allow: %#v %v", decision, err)
	}

	request.Resource.ID = "handoff-2"
	decision, err = ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || decision.Allowed {
		t.Fatalf("grant for another handoff must deny: %#v %v", decision, err)
	}
	request.Resource.ID = "handoff-1"
	request.ProjectID = "project-2"
	decision, err = ResolvePermission(session, []PermissionGrant{grant}, request)
	if err != nil || decision.Allowed {
		t.Fatalf("grant for another project must deny: %#v %v", decision, err)
	}
	request.ProjectID = session.ProjectID
	request.Resource.ID = "*"
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("wildcard handoff resource must be rejected")
	}
	request.Resource.ID = "handoff-1"
	request.Operation = PermissionOperation("*")
	if _, err := ResolvePermission(session, nil, request); err == nil {
		t.Fatal("wildcard handoff review operation must be rejected")
	}
}

func TestSandboxRunRequiresBoundTargetAndProfile(t *testing.T) {
	now := time.Now().UTC()
	session := SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: SessionRunning}
	request := AuthorizationRequest{
		SessionID: "session-1", ProjectID: "project-1",
		Resource:            PermissionResource{Kind: "project_target", ID: "target-1"},
		Operation:           PermissionSandboxRun,
		At:                  now,
		ConfigurationDigest: strings.Repeat("c", 64),
	}
	grant := PermissionGrant{
		GrantID: "grant-run", SessionID: "session-1", ProjectID: "project-1",
		Resource: request.Resource, Operation: request.Operation,
		ConfigurationDigest: request.ConfigurationDigest, ApprovedAt: now.Add(-time.Minute),
	}
	// Negative control: the exact grant allows.
	if d, err := ResolvePermission(session, []PermissionGrant{grant}, request); err != nil || !d.Allowed {
		t.Fatalf("exact sandbox.run grant should allow: %#v %v", d, err)
	}
	other := request
	other.ConfigurationDigest = strings.Repeat("d", 64)
	if d, err := ResolvePermission(session, []PermissionGrant{grant}, other); err != nil || d.Allowed {
		t.Fatalf("a different profile or target digest must deny: %#v %v", d, err)
	}
	other = request
	other.ConfigurationDigest = ""
	if _, err := ResolvePermission(session, nil, other); err == nil {
		t.Fatal("sandbox.run without a configuration digest must fail closed")
	}
	other = request
	other.Resource = PermissionResource{Kind: "file", ID: "target-1"}
	if _, err := ResolvePermission(session, nil, other); err == nil {
		t.Fatal("sandbox.run on a non-target resource must be refused")
	}
	other = request
	other.Resource.ID = "target-2"
	if d, err := ResolvePermission(session, []PermissionGrant{grant}, other); err != nil || d.Allowed {
		t.Fatalf("a grant for one target must not allow another: %#v %v", d, err)
	}
}
