// Package repository manages isolated task worktrees after explicit, configuration-bound authorization.
package repository

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
)

type RepositoryRegistration struct {
	ProjectID    string
	RepositoryID string
	Path         string
	WorktreeRoot string
}

var (
	ErrRepositoryRegistrationNotFound = errors.New("repository registration not found")
	ErrRepositoryRegistrationConflict = errors.New("repository registration already exists with different paths")
)

// RepositoryRegistry resolves repository paths from trusted Core-owned registration
// state. Agent-facing worktree operations accept only project/repository IDs.
type RepositoryRegistry interface {
	Resolve(ctx context.Context, projectID, repositoryID string) (RepositoryRegistration, error)
}

// InMemoryRepositoryRegistry is a process-local Core registration prototype.
// Register must be called only by trusted project/authority provisioning code.
type InMemoryRepositoryRegistry struct {
	mu            sync.RWMutex
	registrations map[string]RepositoryRegistration
	admit         func(paths ...string) error
}

// NewInMemoryRepositoryRegistry has no admission check. It is for tests and
// tools that run no agent sessions; a Core registry must be built with
// NewAdmittingRegistry (no production code builds a registry yet).
func NewInMemoryRepositoryRegistry() *InMemoryRepositoryRegistry {
	return &InMemoryRepositoryRegistry{registrations: make(map[string]RepositoryRegistration)}
}

// NewAdmittingRegistry passes the canonical repository root and worktree
// root of every new registration to admit before it is stored. Core passes
// Sessions.AdmitOriginal, so a registration that overlaps the work folder
// agents write to is refused (core: work folder check at registration).
func NewAdmittingRegistry(admit func(paths ...string) error) (*InMemoryRepositoryRegistry, error) {
	if admit == nil {
		return nil, errors.New("admission check is required")
	}
	return &InMemoryRepositoryRegistry{registrations: make(map[string]RepositoryRegistration), admit: admit}, nil
}

func (registry *InMemoryRepositoryRegistry) Register(ctx context.Context, registration RepositoryRegistration) error {
	if registry == nil {
		return errors.New("repository registry is unavailable")
	}
	if ctx == nil {
		return errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	root, workspace, err := validateRegistration(ctx, registration)
	if err != nil {
		return err
	}
	registration.Path = root
	registration.WorktreeRoot = workspace
	key := repositoryRegistrationKey(registration.ProjectID, registration.RepositoryID)
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if existing, ok := registry.registrations[key]; ok {
		if existing == registration {
			return nil
		}
		return ErrRepositoryRegistrationConflict
	}
	if registry.admit != nil {
		if err := registry.admit(registration.Path, registration.WorktreeRoot); err != nil {
			return err
		}
	}
	registry.registrations[key] = registration
	return nil
}

func (registry *InMemoryRepositoryRegistry) Resolve(ctx context.Context, projectID, repositoryID string) (RepositoryRegistration, error) {
	if registry == nil {
		return RepositoryRegistration{}, errors.New("repository registry is unavailable")
	}
	if ctx == nil {
		return RepositoryRegistration{}, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return RepositoryRegistration{}, err
	}
	if !canonicalIdentifier(projectID) || !canonicalIdentifier(repositoryID) {
		return RepositoryRegistration{}, errors.New("canonical project and repository IDs are required")
	}
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	registration, ok := registry.registrations[repositoryRegistrationKey(projectID, repositoryID)]
	if !ok {
		return RepositoryRegistration{}, ErrRepositoryRegistrationNotFound
	}
	return registration, nil
}

func repositoryRegistrationKey(projectID, repositoryID string) string {
	return projectID + "\x00" + repositoryID
}

type TaskWorktreeSpec struct {
	Path       string
	Branch     string
	BaseCommit string
}

// TaskWorktree is a prepared, immutable-by-convention description of one task workspace.
// The Core must retain this descriptor in trusted task state for later removal.
type TaskWorktree struct {
	ProjectID           string
	RepositoryID        string
	Path                string
	Branch              string
	BaseCommit          string
	ConfigurationDigest string
}

type WorktreeManager struct {
	authorizer *agentops.PermissionAuthorizer
	registry   RepositoryRegistry
}

var repositoryMutationLocks sync.Map

func NewWorktreeManager(authorizer *agentops.PermissionAuthorizer, registry RepositoryRegistry) (*WorktreeManager, error) {
	if authorizer == nil {
		return nil, errors.New("permission authorizer is required")
	}
	if registry == nil {
		return nil, errors.New("trusted repository registry is required")
	}
	return &WorktreeManager{authorizer: authorizer, registry: registry}, nil
}

func (manager *WorktreeManager) resolveRegisteredRepository(ctx context.Context, projectID, repositoryID string) (RepositoryRegistration, string, string, error) {
	if manager == nil || manager.authorizer == nil || manager.registry == nil {
		return RepositoryRegistration{}, "", "", errors.New("worktree manager is unavailable")
	}
	registration, err := manager.registry.Resolve(ctx, projectID, repositoryID)
	if err != nil {
		return RepositoryRegistration{}, "", "", err
	}
	if registration.ProjectID != projectID || registration.RepositoryID != repositoryID {
		return RepositoryRegistration{}, "", "", errors.New("repository registry returned a mismatched registration")
	}
	root, workspace, err := validateRegistration(ctx, registration)
	if err != nil {
		return RepositoryRegistration{}, "", "", err
	}
	registration.Path = root
	registration.WorktreeRoot = workspace
	return registration, root, workspace, nil
}

// PrepareTaskWorktree resolves the base to an immutable commit and calculates
// the approval digest. It performs read-only validation and does not create files.
func (manager *WorktreeManager) PrepareTaskWorktree(ctx context.Context, projectID, repositoryID string, spec TaskWorktreeSpec) (TaskWorktree, error) {
	registration, root, workspace, err := manager.resolveRegisteredRepository(ctx, projectID, repositoryID)
	if err != nil {
		return TaskWorktree{}, err
	}
	path, err := normalizeWorktreePath(workspace, spec.Path, root)
	if err != nil {
		return TaskWorktree{}, err
	}
	branch, err := validateBranch(ctx, root, spec.Branch)
	if err != nil {
		return TaskWorktree{}, err
	}
	base, err := resolveCommit(ctx, root, spec.BaseCommit)
	if err != nil {
		return TaskWorktree{}, err
	}
	digest, err := WorktreeConfigurationDigest(path, branch, base)
	if err != nil {
		return TaskWorktree{}, err
	}
	return TaskWorktree{
		ProjectID: registration.ProjectID, RepositoryID: registration.RepositoryID,
		Path: path, Branch: branch, BaseCommit: base, ConfigurationDigest: digest,
	}, nil
}

// WorktreeConfigurationDigest binds approval to the canonical absolute path,
// branch name and full base commit ID. Repository ID is bound separately by the
// permission resource; project and session are bound by the permission grant.
func WorktreeConfigurationDigest(path, branch, baseCommit string) (string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.TrimSpace(branch) != branch ||
		branch == "" || !validObjectID(baseCommit) {
		return "", errors.New("worktree configuration requires a canonical absolute path, branch and full commit ID")
	}
	payload, err := json.Marshal(struct {
		Path       string
		Branch     string
		BaseCommit string
	}{Path: path, Branch: branch, BaseCommit: baseCommit})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}

// CreateTaskWorktree creates one branch/worktree only after the exact configuration
// digest is authorized for the trusted session and registered repository.
func (manager *WorktreeManager) CreateTaskWorktree(ctx context.Context, session agentops.SessionLifecycle, projectID, repositoryID string, target TaskWorktree) (agentops.AuthorizationDecision, error) {
	if projectID != session.ProjectID {
		return agentops.AuthorizationDecision{}, errors.New("repository does not belong to the trusted session project")
	}
	registration, root, _, err := manager.resolveRegisteredRepository(ctx, projectID, repositoryID)
	if err != nil {
		return agentops.AuthorizationDecision{}, err
	}
	prepared, err := manager.PrepareTaskWorktree(ctx, projectID, repositoryID, TaskWorktreeSpec{
		Path: target.Path, Branch: target.Branch, BaseCommit: target.BaseCommit,
	})
	if err != nil {
		return agentops.AuthorizationDecision{}, err
	}
	if target.ProjectID != projectID || target.RepositoryID != repositoryID ||
		target.ConfigurationDigest == "" || target.ConfigurationDigest != prepared.ConfigurationDigest {
		return agentops.AuthorizationDecision{}, errors.New("task worktree descriptor does not match the registered repository or its configuration digest")
	}
	unlock := lockRepositoryMutation(root)
	defer unlock()

	request := agentops.AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:            agentops.PermissionResource{Kind: "git_repository", ID: registration.RepositoryID},
		Operation:           agentops.PermissionGitWorktreeCreate,
		ConfigurationDigest: prepared.ConfigurationDigest,
	}
	decision, err := manager.authorizer.Execute(ctx, session, request, func(actionCtx context.Context) error {
		if _, err := os.Lstat(prepared.Path); err == nil {
			return fmt.Errorf("worktree target already exists: %s", prepared.Path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect worktree target: %w", err)
		}
		filterOverrides, err := checkoutFilterOverrides(actionCtx, root)
		if err != nil {
			return err
		}
		if len(filterOverrides) > 0 {
			return errors.New("repository has configured checkout smudge/process filters; task worktree creation is disabled for this repository until those filters are reviewed")
		}
		snapshot, err := Inspect(actionCtx, root)
		if err != nil {
			return fmt.Errorf("inspect repository before worktree creation: %w", err)
		}
		if snapshot.Conflicted || snapshot.ActiveOperation != "" {
			return errors.New("cannot create task worktree while the repository has a conflict or active Git operation")
		}
		output, err := runWorktreeGit(actionCtx, root, "worktree", "add", "-b", prepared.Branch, prepared.Path, prepared.BaseCommit)
		if err != nil {
			return fmt.Errorf("create task worktree at %q (a failed Git checkout may leave partial worktree state): %w: %s", prepared.Path, err, strings.TrimSpace(string(output)))
		}
		created, err := Inspect(actionCtx, prepared.Path)
		if err != nil {
			return fmt.Errorf("worktree at %q was created but initial inspection failed; inspect before cleanup: %w", prepared.Path, err)
		}
		if !created.HasCommit || created.Head != prepared.BaseCommit || created.Branch != prepared.Branch {
			return fmt.Errorf("worktree at %q was created but does not match the approved base commit and branch; inspect before cleanup", prepared.Path)
		}
		return nil
	})
	return decision, err
}

// RemoveTaskWorktree removes only a clean, registered task worktree. It never
// forces removal and never deletes the task branch.
func (manager *WorktreeManager) RemoveTaskWorktree(ctx context.Context, session agentops.SessionLifecycle, projectID, repositoryID string, target TaskWorktree) (agentops.AuthorizationDecision, error) {
	if projectID != session.ProjectID {
		return agentops.AuthorizationDecision{}, errors.New("repository does not belong to the trusted session project")
	}
	registration, root, workspace, err := manager.resolveRegisteredRepository(ctx, projectID, repositoryID)
	if err != nil {
		return agentops.AuthorizationDecision{}, err
	}
	prepared, err := manager.PrepareTaskWorktree(ctx, projectID, repositoryID, TaskWorktreeSpec{
		Path: target.Path, Branch: target.Branch, BaseCommit: target.BaseCommit,
	})
	if err != nil {
		return agentops.AuthorizationDecision{}, err
	}
	if target.ProjectID != registration.ProjectID || target.RepositoryID != registration.RepositoryID ||
		target.ConfigurationDigest == "" || target.ConfigurationDigest != prepared.ConfigurationDigest {
		return agentops.AuthorizationDecision{}, errors.New("task worktree descriptor does not match the registered repository or its configuration digest")
	}
	unlock := lockRepositoryMutation(root)
	defer unlock()

	request := agentops.AuthorizationRequest{
		SessionID: session.SessionID, ProjectID: session.ProjectID,
		Resource:            agentops.PermissionResource{Kind: "git_repository", ID: registration.RepositoryID},
		Operation:           agentops.PermissionGitWorktreeRemove,
		ConfigurationDigest: prepared.ConfigurationDigest,
	}
	return manager.authorizer.Execute(ctx, session, request, func(actionCtx context.Context) error {
		if err := validateExistingWorktree(actionCtx, root, workspace, prepared); err != nil {
			return err
		}
		output, err := runWorktreeGit(actionCtx, root, "worktree", "remove", "--", prepared.Path)
		if err != nil {
			return fmt.Errorf("remove task worktree without force: %w: %s", err, strings.TrimSpace(string(output)))
		}
		if _, err := os.Lstat(prepared.Path); !errors.Is(err, os.ErrNotExist) {
			return errors.New("Git reported worktree removal but the path still exists")
		}
		return nil
	})
}

func validateExistingWorktree(ctx context.Context, repoRoot, workspaceRoot string, target TaskWorktree) error {
	path, err := normalizeExistingWorktreePath(workspaceRoot, target.Path, repoRoot)
	if err != nil {
		return err
	}
	records, err := listWorktrees(ctx, repoRoot)
	if err != nil {
		return err
	}
	record, found := records[path]
	if !found || record.Branch != "refs/heads/"+target.Branch {
		return errors.New("target path is not the approved branch worktree for this repository")
	}
	if _, err := runWorktreeGit(ctx, repoRoot, "merge-base", "--is-ancestor", target.BaseCommit, record.Head); err != nil {
		return errors.New("task worktree no longer descends from its approved base commit")
	}
	snapshot, err := Inspect(ctx, path)
	if err != nil {
		return fmt.Errorf("inspect task worktree before removal: %w", err)
	}
	if snapshot.Dirty || snapshot.Conflicted || snapshot.ActiveOperation != "" {
		return errors.New("refusing to remove a dirty, conflicted or active task worktree")
	}
	return nil
}

type worktreeRecord struct {
	Path   string
	Head   string
	Branch string
}

func listWorktrees(ctx context.Context, root string) (map[string]worktreeRecord, error) {
	output, err := runWorktreeGit(ctx, root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, fmt.Errorf("list repository worktrees: %w", err)
	}
	records := make(map[string]worktreeRecord)
	var current worktreeRecord
	flush := func() {
		if current.Path != "" {
			records[current.Path] = current
		}
		current = worktreeRecord{}
	}
	for _, field := range bytes.Split(output, []byte{0}) {
		value := string(field)
		switch {
		case value == "":
			flush()
		case strings.HasPrefix(value, "worktree "):
			flush()
			current.Path = strings.TrimPrefix(value, "worktree ")
		case strings.HasPrefix(value, "HEAD "):
			current.Head = strings.TrimPrefix(value, "HEAD ")
		case strings.HasPrefix(value, "branch "):
			current.Branch = strings.TrimPrefix(value, "branch ")
		}
	}
	flush()
	return records, nil
}

func validateRegistration(ctx context.Context, registration RepositoryRegistration) (string, string, error) {
	if ctx == nil {
		return "", "", errors.New("context is required")
	}
	if !canonicalIdentifier(registration.ProjectID) || !canonicalIdentifier(registration.RepositoryID) ||
		registration.Path == "" || registration.WorktreeRoot == "" {
		return "", "", errors.New("repository registration requires project, repository, path and approved worktree root")
	}
	root, err := canonicalExistingDirectory(registration.Path)
	if err != nil {
		return "", "", fmt.Errorf("repository registration path: %w", err)
	}
	output, err := runWorktreeGit(ctx, root, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", fmt.Errorf("inspect registered repository identity: %w", err)
	}
	reportedRoot := filepath.Clean(strings.TrimSpace(string(output)))
	if reportedRoot != root {
		return "", "", errors.New("registered path is not the canonical repository root")
	}
	workspace, err := canonicalExistingDirectory(registration.WorktreeRoot)
	if err != nil {
		return "", "", fmt.Errorf("approved worktree root: %w", err)
	}
	if workspace == root || pathWithin(root, workspace) {
		return "", "", errors.New("approved worktree root must be outside the source repository")
	}
	return root, workspace, nil
}

func normalizeWorktreePath(worktreeRoot, candidate, repoRoot string) (string, error) {
	root, err := canonicalExistingDirectory(worktreeRoot)
	if err != nil {
		return "", err
	}
	if candidate == "" {
		return "", errors.New("worktree path is required")
	}
	path, err := filepath.Abs(filepath.Clean(candidate))
	if err != nil {
		return "", err
	}
	parent := filepath.Dir(path)
	resolvedParent, err := canonicalExistingDirectory(parent)
	if err != nil {
		return "", fmt.Errorf("worktree parent must be an owned, non-writable, real directory: %w", err)
	}
	if resolvedParent != parent {
		return "", errors.New("worktree path parent resolves through a symlink")
	}
	if !pathWithin(root, path) || path == root || pathWithin(repoRoot, path) {
		return "", errors.New("worktree path must be inside the approved workspace root and outside the source repository")
	}
	return path, nil
}

func normalizeExistingWorktreePath(worktreeRoot, candidate, repoRoot string) (string, error) {
	root, err := canonicalExistingDirectory(worktreeRoot)
	if err != nil {
		return "", err
	}
	path, err := filepath.Abs(filepath.Clean(candidate))
	if err != nil {
		return "", err
	}
	if !pathWithin(root, path) || path == root || pathWithin(repoRoot, path) {
		return "", errors.New("worktree path is outside its approved workspace root")
	}
	resolved, err := canonicalExistingDirectory(path)
	if err != nil {
		return "", err
	}
	if resolved != path {
		return "", errors.New("worktree path resolves through a symlink")
	}
	return path, nil
}

func canonicalExistingDirectory(path string) (string, error) {
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	if resolved != abs {
		return "", errors.New("directory path resolves through a symlink")
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("path is not a directory")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) {
		return "", errors.New("directory must be owned by the current user")
	}
	if info.Mode().Perm()&0o022 != 0 {
		return "", errors.New("directory must not be group/world-writable")
	}
	return abs, nil
}

func resolveCommit(ctx context.Context, root, value string) (string, error) {
	if value == "" || strings.TrimSpace(value) != value {
		return "", errors.New("base commit is required and must be canonical")
	}
	output, err := runWorktreeGit(ctx, root, "rev-parse", "--verify", "--end-of-options", value+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve base commit: %w", err)
	}
	commit := strings.TrimSpace(string(output))
	if !validObjectID(commit) {
		return "", errors.New("Git returned an invalid full base commit ID")
	}
	return commit, nil
}

func validateBranch(ctx context.Context, root, branch string) (string, error) {
	if !canonicalIdentifier(branch) || strings.HasPrefix(branch, "-") {
		return "", errors.New("branch name is required and must be canonical")
	}
	if _, err := runWorktreeGit(ctx, root, "check-ref-format", "--branch", branch); err != nil {
		return "", fmt.Errorf("invalid task branch: %w", err)
	}
	return branch, nil
}

func canonicalIdentifier(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsRune(value, 0)
}

func validObjectID(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, char := range value {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			return false
		}
	}
	return true
}

func pathWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) || rel == ".." {
		return false
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func lockRepositoryMutation(root string) func() {
	value, _ := repositoryMutationLocks.LoadOrStore(root, &sync.Mutex{})
	lock := value.(*sync.Mutex)
	lock.Lock()
	return lock.Unlock
}

var checkoutFilterPattern = regexp.MustCompile(`(?i)^filter\.(.+)\.(smudge|process)$`)

func runWorktreeGit(ctx context.Context, root string, args ...string) ([]byte, error) {
	filterArgs, err := checkoutFilterOverrides(ctx, root)
	if err != nil {
		return nil, err
	}
	gitArgs := []string{
		"-c", "core.hooksPath=/dev/null",
		"-c", "core.fsmonitor=false",
		"-c", "core.untrackedCache=false",
		"-c", "submodule.recurse=false",
		"-C", root,
	}
	gitArgs = append(gitArgs, filterArgs...)
	gitArgs = append(gitArgs, args...)
	cmd := exec.CommandContext(ctx, "git", gitArgs...)
	cmd.Env = append(gitEnvironment(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
	stdout := &cappedBuffer{limit: maxGitOutput}
	stderr := &cappedBuffer{limit: maxGitError}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return stdout.Bytes(), fmt.Errorf("Git worktree command failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if stdout.exceeded || stderr.exceeded {
		return nil, errors.New("Git worktree command output exceeded the configured size limit")
	}
	return stdout.Bytes(), nil
}

// checkoutFilterOverrides disables configured smudge/process filters so creating
// a task worktree cannot execute repository-configured filter programs on the host.
// Required filters may cause creation to fail; callers must then investigate the
// limitation rather than silently enabling an arbitrary filter executable.
func checkoutFilterOverrides(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "config", "--local", "--name-only", "--null", "--get-regexp", `^filter\..*\.(smudge|process)$`)
	cmd.Env = append(gitEnvironment(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
	var stdout, stderr cappedBuffer
	stdout.limit, stderr.limit = 64<<10, maxGitError
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && stdout.Len() == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("inspect repository checkout filters: %w", err)
	}
	if stdout.exceeded || stderr.exceeded {
		return nil, errors.New("repository checkout filter configuration exceeds the size limit")
	}
	drivers := make(map[string]bool)
	for _, key := range bytes.Split(stdout.Bytes(), []byte{0}) {
		if len(key) == 0 {
			continue
		}
		match := checkoutFilterPattern.FindSubmatch(key)
		if len(match) != 3 {
			return nil, errors.New("unsupported checkout filter configuration key")
		}
		driver := string(match[1])
		if strings.ContainsAny(driver, " \t\r\n") || driver == "" {
			return nil, errors.New("non-canonical checkout filter driver name")
		}
		drivers[driver] = true
	}
	var args []string
	for driver := range drivers {
		args = append(args, "-c", "filter."+driver+".smudge=", "-c", "filter."+driver+".process=")
	}
	return args, nil
}
