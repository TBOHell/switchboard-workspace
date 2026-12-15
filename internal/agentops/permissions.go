package agentops

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PermissionOperation is a concrete action. Broad capability levels are not operations.
type PermissionOperation string

const (
	PermissionFileRead          PermissionOperation = "file.read"
	PermissionFileWrite         PermissionOperation = "file.write"
	PermissionAssetRead         PermissionOperation = "asset.read"
	PermissionAssetWrite        PermissionOperation = "asset.write"
	PermissionKnowledgeRead     PermissionOperation = "knowledge.read"
	PermissionKnowledgeWrite    PermissionOperation = "knowledge.write"
	PermissionToolInvoke        PermissionOperation = "tool.invoke"
	PermissionNetworkRequest    PermissionOperation = "network.request"
	PermissionGitInspect        PermissionOperation = "git.inspect"
	PermissionGitFetch          PermissionOperation = "git.fetch"
	PermissionGitBranch         PermissionOperation = "git.branch.create"
	PermissionGitCommit         PermissionOperation = "git.commit"
	PermissionGitPush           PermissionOperation = "git.push"
	PermissionGitWorktreeCreate PermissionOperation = "git.worktree.create"
	PermissionGitWorktreeRemove PermissionOperation = "git.worktree.remove"
	PermissionHandoffReview     PermissionOperation = "handoff.review"
	// PermissionSandboxRun starts one agent command in the Sandbox Manager
	// over a registered project target. Its configuration digest binds the
	// target's canonical path and the sandbox profile, so a grant for one
	// profile never authorizes another.
	PermissionSandboxRun PermissionOperation = "sandbox.run"
)

type PermissionResource struct {
	Kind string
	ID   string
}

// PermissionGrant is an explicit approval for one operation on one exact resource
// within one managed session and project. It is not inferred from role or adapter.
type PermissionGrant struct {
	GrantID             string
	SessionID           string
	ProjectID           string
	Resource            PermissionResource
	Operation           PermissionOperation
	ApprovedAt          time.Time
	ExpiresAt           time.Time
	RevokedAt           time.Time
	ConfigurationDigest string
}

type AuthorizationRequest struct {
	SessionID           string
	ProjectID           string
	Resource            PermissionResource
	Operation           PermissionOperation
	At                  time.Time
	ConfigurationDigest string
}

type AuthorizationDecision struct {
	Allowed     bool
	Reason      string
	GrantID     string
	SessionID   string
	ProjectID   string
	Resource    PermissionResource
	Operation   PermissionOperation
	EvaluatedAt time.Time
}

var ErrPermissionDenied = errors.New("permission denied")

// ResolvePermission evaluates an exact, session-scoped grant set. An empty grant
// set denies every operation. This pure resolver does not persist approvals or
// enforce a decision at an OS, tool, repository or network boundary.
func ResolvePermission(session SessionLifecycle, grants []PermissionGrant, request AuthorizationRequest) (AuthorizationDecision, error) {
	decision := AuthorizationDecision{
		SessionID: request.SessionID, ProjectID: request.ProjectID,
		Resource: request.Resource, Operation: request.Operation,
		EvaluatedAt: request.At.UTC(),
	}
	deny := func(reason string) (AuthorizationDecision, error) {
		decision.Allowed = false
		decision.Reason = reason
		return decision, nil
	}
	if session.SessionID == "" || session.ProjectID == "" ||
		request.SessionID == "" || request.ProjectID == "" ||
		request.SessionID != session.SessionID || request.ProjectID != session.ProjectID {
		return deny("session_or_project_mismatch")
	}
	if !permissionSessionActive(session.State) {
		return deny("session_not_active")
	}
	if request.At.IsZero() {
		return AuthorizationDecision{}, errors.New("authorization evaluation timestamp is required")
	}
	if err := validatePermissionResource(request.Resource); err != nil {
		return AuthorizationDecision{}, err
	}
	if !validPermissionOperation(request.Operation) {
		return AuthorizationDecision{}, fmt.Errorf("unsupported permission operation %q", request.Operation)
	}
	if err := validatePermissionTarget(request.Resource, request.Operation); err != nil {
		return AuthorizationDecision{}, err
	}
	if err := validatePermissionBinding(request.Operation, request.ConfigurationDigest); err != nil {
		return AuthorizationDecision{}, err
	}

	seen := make(map[string]bool, len(grants))
	for _, grant := range grants {
		if err := validatePermissionGrant(grant); err != nil {
			return AuthorizationDecision{}, err
		}
		if seen[grant.GrantID] {
			return AuthorizationDecision{}, errors.New("permission grants require unique grant IDs")
		}
		seen[grant.GrantID] = true
		if grant.SessionID != request.SessionID || grant.ProjectID != request.ProjectID ||
			grant.Resource != request.Resource || grant.Operation != request.Operation ||
			grant.ConfigurationDigest != request.ConfigurationDigest {
			continue
		}
		if request.At.Before(grant.ApprovedAt) {
			continue
		}
		if !grant.ExpiresAt.IsZero() && !request.At.Before(grant.ExpiresAt) {
			continue
		}
		if !grant.RevokedAt.IsZero() && !request.At.Before(grant.RevokedAt) {
			continue
		}
		decision.Allowed = true
		decision.Reason = "exact_session_scoped_grant"
		decision.GrantID = grant.GrantID
		return decision, nil
	}
	return deny("no_matching_grant")
}

func validatePermissionGrant(grant PermissionGrant) error {
	if strings.TrimSpace(grant.GrantID) == "" || strings.TrimSpace(grant.GrantID) != grant.GrantID ||
		strings.TrimSpace(grant.SessionID) == "" || strings.TrimSpace(grant.SessionID) != grant.SessionID ||
		strings.TrimSpace(grant.ProjectID) == "" || strings.TrimSpace(grant.ProjectID) != grant.ProjectID ||
		grant.ApprovedAt.IsZero() || !validPermissionOperation(grant.Operation) {
		return errors.New("permission grant is incomplete or non-canonical")
	}
	if err := validatePermissionResource(grant.Resource); err != nil {
		return fmt.Errorf("permission grant %q: %w", grant.GrantID, err)
	}
	if err := validatePermissionTarget(grant.Resource, grant.Operation); err != nil {
		return fmt.Errorf("permission grant %q: %w", grant.GrantID, err)
	}
	if err := validatePermissionBinding(grant.Operation, grant.ConfigurationDigest); err != nil {
		return fmt.Errorf("permission grant %q: %w", grant.GrantID, err)
	}
	if !grant.ExpiresAt.IsZero() && !grant.ExpiresAt.After(grant.ApprovedAt) {
		return fmt.Errorf("permission grant %q expires before or when it is approved", grant.GrantID)
	}
	if !grant.RevokedAt.IsZero() && grant.RevokedAt.Before(grant.ApprovedAt) {
		return fmt.Errorf("permission grant %q is revoked before it is approved", grant.GrantID)
	}
	return nil
}

func permissionSessionActive(state SessionState) bool {
	switch state {
	case SessionRequested, SessionResolved, SessionPrepared, SessionRunning, SessionWaiting:
		return true
	default:
		return false
	}
}

func validatePermissionResource(resource PermissionResource) error {
	if resource.Kind == "" || resource.ID == "" ||
		strings.TrimSpace(resource.Kind) != resource.Kind ||
		strings.TrimSpace(resource.ID) != resource.ID ||
		resource.Kind == "*" || resource.ID == "*" {
		return errors.New("permission resource requires an exact, canonical kind and ID; wildcards are not supported")
	}
	switch resource.Kind {
	case "file", "asset", "knowledge_record", "tool", "network_destination", "git_repository", "handoff",
		"project_target":
		return nil
	default:
		return fmt.Errorf("unsupported permission resource kind %q", resource.Kind)
	}
}

func validPermissionOperation(operation PermissionOperation) bool {
	switch operation {
	case PermissionFileRead, PermissionFileWrite, PermissionAssetRead, PermissionAssetWrite,
		PermissionKnowledgeRead, PermissionKnowledgeWrite, PermissionToolInvoke,
		PermissionNetworkRequest, PermissionGitInspect, PermissionGitFetch,
		PermissionGitBranch, PermissionGitCommit, PermissionGitPush,
		PermissionGitWorktreeCreate, PermissionGitWorktreeRemove, PermissionHandoffReview,
		PermissionSandboxRun:
		return true
	default:
		return false
	}
}

func validatePermissionTarget(resource PermissionResource, operation PermissionOperation) error {
	expectedKind := ""
	switch operation {
	case PermissionFileRead, PermissionFileWrite:
		expectedKind = "file"
	case PermissionAssetRead, PermissionAssetWrite:
		expectedKind = "asset"
	case PermissionKnowledgeRead, PermissionKnowledgeWrite:
		expectedKind = "knowledge_record"
	case PermissionToolInvoke:
		expectedKind = "tool"
	case PermissionNetworkRequest:
		expectedKind = "network_destination"
	case PermissionGitInspect, PermissionGitFetch, PermissionGitBranch, PermissionGitCommit, PermissionGitPush,
		PermissionGitWorktreeCreate, PermissionGitWorktreeRemove:
		expectedKind = "git_repository"
	case PermissionHandoffReview:
		expectedKind = "handoff"
	case PermissionSandboxRun:
		expectedKind = "project_target"
	}
	if resource.Kind != expectedKind {
		return fmt.Errorf("operation %q requires a %q resource, got %q", operation, expectedKind, resource.Kind)
	}
	return nil
}

func validatePermissionBinding(operation PermissionOperation, digest string) error {
	requiresDigest := operation == PermissionGitWorktreeCreate || operation == PermissionGitWorktreeRemove ||
		operation == PermissionSandboxRun
	if !requiresDigest {
		if digest != "" {
			return fmt.Errorf("operation %q does not accept a configuration digest", operation)
		}
		return nil
	}
	if len(digest) != 64 || strings.ToLower(digest) != digest {
		return fmt.Errorf("operation %q requires a lowercase SHA-256 configuration digest", operation)
	}
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != 32 {
		return fmt.Errorf("operation %q configuration digest must be a lowercase SHA-256 value", operation)
	}
	return nil
}
