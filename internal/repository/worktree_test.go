package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

func newTestWorktreeManager(t *testing.T, authorizer *agentops.PermissionAuthorizer, registration RepositoryRegistration) (*WorktreeManager, error) {
	t.Helper()
	registry := NewInMemoryRepositoryRegistry()
	if err := registry.Register(context.Background(), registration); err != nil {
		t.Fatal(err)
	}
	return NewWorktreeManager(authorizer, registry)
}

func newAuthorizedWorktreeManager(t *testing.T, session agentops.SessionLifecycle, operation agentops.PermissionOperation, target TaskWorktree, registration RepositoryRegistration) (*WorktreeManager, *agentops.InMemoryPermissionGrantStore) {
	t.Helper()
	store := agentops.NewInMemoryPermissionGrantStore()
	grant := agentops.PermissionGrant{
		GrantID: "grant-" + string(operation), SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:  agentops.PermissionResource{Kind: "git_repository", ID: target.RepositoryID},
		Operation: operation, ConfigurationDigest: target.ConfigurationDigest,
		ApprovedAt: time.Now().UTC().Add(-time.Minute), ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	if err := store.Add(context.Background(), grant); err != nil {
		t.Fatal(err)
	}
	authorizer, err := agentops.NewPermissionAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := newTestWorktreeManager(t, authorizer, registration)
	if err != nil {
		t.Fatal(err)
	}
	return manager, store
}

func newWorktreeFixture(t *testing.T) (string, RepositoryRegistration, agentops.SessionLifecycle, TaskWorktreeSpec) {
	t.Helper()
	repo := initRepo(t)
	write(t, filepath.Join(repo, "README.md"), "base content\n")
	git(t, repo, "add", "README.md")
	git(t, repo, "commit", "-m", "base")
	workspace := filepath.Join(t.TempDir(), "approved-workspaces")
	if err := os.Mkdir(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	registration := RepositoryRegistration{
		ProjectID: "project-1", RepositoryID: "repo-1", Path: repo, WorktreeRoot: workspace,
	}
	session := agentops.SessionLifecycle{
		SessionID: "session-1", ProjectID: "project-1", State: agentops.SessionRunning,
	}
	spec := TaskWorktreeSpec{
		Path: filepath.Join(workspace, "task-1"), Branch: "switchboard/task-1", BaseCommit: "HEAD",
	}
	return repo, registration, session, spec
}

func TestPrepareTaskWorktreeBindsExactCanonicalConfiguration(t *testing.T) {
	_, registration, _, spec := newWorktreeFixture(t)
	manager, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := manager.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	if target.RepositoryID != registration.RepositoryID || target.ProjectID != registration.ProjectID ||
		target.Path != spec.Path || !validObjectID(target.BaseCommit) || len(target.ConfigurationDigest) != 64 {
		t.Fatalf("unexpected prepared task worktree: %#v", target)
	}
	other, err := manager.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, TaskWorktreeSpec{
		Path: spec.Path + "-other", Branch: spec.Branch, BaseCommit: target.BaseCommit,
	})
	if err != nil {
		t.Fatal(err)
	}
	if other.ConfigurationDigest == target.ConfigurationDigest {
		t.Fatal("different worktree path must produce a different configuration digest")
	}
}

func TestCreateTaskWorktreeRequiresExactGrantAndPreservesSourceWorktree(t *testing.T) {
	repo, registration, session, spec := newWorktreeFixture(t)
	authorizer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := authorizer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	manager, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	decision, err := manager.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target)
	if err != nil || !decision.Allowed || decision.Operation != agentops.PermissionGitWorktreeCreate {
		t.Fatalf("authorized worktree create failed: %#v %v", decision, err)
	}
	snapshot, err := Inspect(context.Background(), target.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.HasCommit || snapshot.Head != target.BaseCommit || snapshot.Branch != target.Branch || snapshot.Dirty {
		t.Fatalf("task worktree does not match its authorized base: %#v", snapshot)
	}
	source, err := Inspect(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if source.Branch != "main" || source.Head != target.BaseCommit || source.Dirty {
		t.Fatalf("source worktree changed while creating task worktree: %#v", source)
	}
}

func TestCreateTaskWorktreeRejectsConfigurationDigestMismatch(t *testing.T) {
	_, registration, session, spec := newWorktreeFixture(t)
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	other, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, TaskWorktreeSpec{
		Path: spec.Path + "-different", Branch: spec.Branch, BaseCommit: target.BaseCommit,
	})
	if err != nil {
		t.Fatal(err)
	}
	manager, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, other, registration)
	if _, err := manager.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); !errors.Is(err, agentops.ErrPermissionDenied) {
		t.Fatalf("configuration digest mismatch must deny: %v", err)
	}
	if _, err := os.Lstat(target.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unauthorized worktree path should not exist: %v", err)
	}
}

func TestRemoveTaskWorktreeRequiresSeparateGrantAndLeavesBranch(t *testing.T) {
	repo, registration, session, spec := newWorktreeFixture(t)
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	creator, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	if _, err := creator.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err != nil {
		t.Fatal(err)
	}
	remover, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeRemove, target, registration)
	decision, err := remover.RemoveTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target)
	if err != nil || !decision.Allowed || decision.Operation != agentops.PermissionGitWorktreeRemove {
		t.Fatalf("authorized worktree removal failed: %#v %v", decision, err)
	}
	if _, err := os.Stat(target.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("worktree path should be removed: %v", err)
	}
	branch := git(t, repo, "show-ref", "--verify", "refs/heads/"+target.Branch)
	if !strings.Contains(branch, target.Branch) {
		t.Fatalf("worktree removal unexpectedly removed branch: %q", branch)
	}
}

func TestRemoveTaskWorktreeRefusesDirtyWorkAndDoesNotForce(t *testing.T) {
	_, registration, session, spec := newWorktreeFixture(t)
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	creator, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	if _, err := creator.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(target.Path, "unfinished.txt"), "keep this work\n")
	remover, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeRemove, target, registration)
	if _, err := remover.RemoveTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err == nil {
		t.Fatal("dirty worktree removal must be refused")
	}
	if _, err := os.Stat(filepath.Join(target.Path, "unfinished.txt")); err != nil {
		t.Fatalf("dirty work was not preserved: %v", err)
	}
}

func TestCreateTaskWorktreeDisablesHooksAndRequiresApprovedWorkspaceRoot(t *testing.T) {
	repo, registration, session, spec := newWorktreeFixture(t)
	marker := filepath.Join(repo, "hook-ran")
	hook := filepath.Join(repo, ".git", "hooks", "post-checkout")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	manager, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	if _, err := manager.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("repository hook unexpectedly executed: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if _, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, TaskWorktreeSpec{
		Path: outside, Branch: "switchboard/outside", BaseCommit: target.BaseCommit,
	}); err == nil {
		t.Fatal("worktree outside approved root must be rejected")
	}
}

func TestRemoveTaskWorktreeRejectsTamperedDescriptor(t *testing.T) {
	_, registration, session, spec := newWorktreeFixture(t)
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	creator, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	if _, err := creator.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err != nil {
		t.Fatal(err)
	}
	target.BaseCommit = strings.Repeat("a", 40)
	remover, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeRemove, target, registration)
	if _, err := remover.RemoveTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err == nil {
		t.Fatal("tampered worktree descriptor must be rejected")
	}
	if _, err := os.Stat(target.Path); err != nil {
		t.Fatalf("tampered descriptor must not remove worktree: %v", err)
	}
}

func testAuthorizer(t *testing.T) *agentops.PermissionAuthorizer {
	t.Helper()
	store := agentops.NewInMemoryPermissionGrantStore()
	authorizer, err := agentops.NewPermissionAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	return authorizer
}

func TestPrepareTaskWorktreeRejectsWorldWritableWorkspaceRoot(t *testing.T) {
	_, registration, _, _ := newWorktreeFixture(t)
	if err := os.Chmod(registration.WorktreeRoot, 0o777); err != nil {
		t.Fatal(err)
	}
	registry := NewInMemoryRepositoryRegistry()
	if err := registry.Register(context.Background(), registration); err == nil {
		t.Fatal("world-writable workspace root must be rejected during trusted registration")
	}
}

func TestCreateTaskWorktreeRejectsRepositoryFromAnotherProject(t *testing.T) {
	_, registration, session, spec := newWorktreeFixture(t)
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	manager, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	registration.ProjectID = "other-project"
	if _, err := manager.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target); err == nil {
		t.Fatal("repository registered to another project must be rejected")
	}
	if _, err := os.Lstat(target.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cross-project worktree must not be created: %v", err)
	}
}

func TestCreateTaskWorktreeDoesNotExecuteConfiguredCheckoutFilter(t *testing.T) {
	repo := initRepo(t)
	write(t, filepath.Join(repo, "README.md"), "base\n")
	write(t, filepath.Join(repo, ".gitattributes"), "payload.txt filter=unsafe\n")
	write(t, filepath.Join(repo, "payload.txt"), "payload\n")
	git(t, repo, "add", "README.md", ".gitattributes", "payload.txt")
	git(t, repo, "commit", "-m", "base with filter attribute")
	marker := filepath.Join(t.TempDir(), "filter-ran")
	git(t, repo, "config", "filter.unsafe.smudge", "touch "+marker)
	git(t, repo, "config", "filter.unsafe.required", "true")
	workspace := filepath.Join(t.TempDir(), "approved-workspaces")
	if err := os.Mkdir(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	registration := RepositoryRegistration{
		ProjectID: "project-1", RepositoryID: "repo-1", Path: repo, WorktreeRoot: workspace,
	}
	session := agentops.SessionLifecycle{SessionID: "session-1", ProjectID: "project-1", State: agentops.SessionRunning}
	spec := TaskWorktreeSpec{
		Path: filepath.Join(workspace, "task-filter"), Branch: "switchboard/task-filter", BaseCommit: "HEAD",
	}
	preparer, err := newTestWorktreeManager(t, testAuthorizer(t), registration)
	if err != nil {
		t.Fatal(err)
	}
	target, err := preparer.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	manager, _ := newAuthorizedWorktreeManager(t, session, agentops.PermissionGitWorktreeCreate, target, registration)
	decision, err := manager.CreateTaskWorktree(context.Background(), session, registration.ProjectID, registration.RepositoryID, target)
	if err == nil || !decision.Allowed {
		t.Fatalf("repository with a configured checkout filter must fail closed after authorization: %#v %v", decision, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("configured checkout filter unexpectedly executed: %v", err)
	}
	if _, err := os.Lstat(target.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("filter preflight should reject before creating a partial worktree: %v", err)
	}
}

func TestRepositoryRegistryPreventsCallerPathSubstitution(t *testing.T) {
	originalRepo, registration, _, spec := newWorktreeFixture(t)
	otherRepo := initRepo(t)
	write(t, filepath.Join(otherRepo, "OTHER.md"), "other repository\n")
	git(t, otherRepo, "add", "OTHER.md")
	git(t, otherRepo, "commit", "-m", "other repository")
	registry := NewInMemoryRepositoryRegistry()
	if err := registry.Register(context.Background(), registration); err != nil {
		t.Fatal(err)
	}
	// A conflicting re-registration cannot replace the Core-owned path.
	substituted := registration
	substituted.Path = otherRepo
	if err := registry.Register(context.Background(), substituted); !errors.Is(err, ErrRepositoryRegistrationConflict) {
		t.Fatalf("path substitution registration error = %v", err)
	}
	authorizer := testAuthorizer(t)
	manager, err := NewWorktreeManager(authorizer, registry)
	if err != nil {
		t.Fatal(err)
	}
	target, err := manager.PrepareTaskWorktree(context.Background(), registration.ProjectID, registration.RepositoryID, spec)
	if err != nil {
		t.Fatal(err)
	}
	originalHead := strings.TrimSpace(git(t, originalRepo, "rev-parse", "HEAD"))
	if !pathWithin(registration.WorktreeRoot, target.Path) || pathWithin(otherRepo, target.Path) || target.BaseCommit != originalHead {
		t.Fatalf("worktree preparation did not use the stored repository/workspace registration: %#v", target)
	}
	if _, err := registry.Resolve(context.Background(), "other-project", registration.RepositoryID); !errors.Is(err, ErrRepositoryRegistrationNotFound) {
		t.Fatalf("cross-project registry lookup error = %v", err)
	}
}

func TestNewWorktreeManagerRequiresTrustedRegistry(t *testing.T) {
	if _, err := NewWorktreeManager(testAuthorizer(t), nil); err == nil {
		t.Fatal("worktree manager must require a trusted repository registry")
	}
}

func TestAdmittingRegistryRefusesBeforeStoring(t *testing.T) {
	if _, err := NewAdmittingRegistry(nil); err == nil {
		t.Fatal("admitting registry accepted a nil admission check")
	}
	_, registration, _, _ := newWorktreeFixture(t)
	refuse := errors.New("overlaps the work folder")
	var got []string
	registry, err := NewAdmittingRegistry(func(paths ...string) error {
		got = append([]string(nil), paths...)
		return refuse
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(context.Background(), registration); !errors.Is(err, refuse) {
		t.Fatalf("register error = %v, want admission refusal", err)
	}
	if len(got) != 2 || !filepath.IsAbs(got[0]) || !filepath.IsAbs(got[1]) {
		t.Fatalf("admission saw %v, want canonical repository and worktree roots", got)
	}
	if _, err := registry.Resolve(context.Background(), registration.ProjectID, registration.RepositoryID); !errors.Is(err, ErrRepositoryRegistrationNotFound) {
		t.Fatalf("refused registration was stored: %v", err)
	}

	// Negative control: the same registration is stored when admitted, and
	// an identical re-registration is not re-admitted.
	calls := 0
	registry, err = NewAdmittingRegistry(func(...string) error { calls++; return nil })
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := registry.Register(context.Background(), registration); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := registry.Resolve(context.Background(), registration.ProjectID, registration.RepositoryID); err != nil {
		t.Fatalf("admitted registration not stored: %v", err)
	}
	if calls != 1 {
		t.Fatalf("admission calls = %d, want 1", calls)
	}
}
