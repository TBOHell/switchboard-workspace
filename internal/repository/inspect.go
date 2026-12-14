// Package repository inspects local Git state without fetching or integrating remotes.
package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Relationship string

const (
	RelationshipNoUpstream Relationship = "no_upstream"
	RelationshipUnknown    Relationship = "unknown"
	RelationshipEqual      Relationship = "equal"
	RelationshipAhead      Relationship = "ahead"
	RelationshipBehind     Relationship = "behind"
	RelationshipDiverged   Relationship = "diverged"
)

type Freshness string

const (
	FreshnessNone    Freshness = "none"
	FreshnessUnknown Freshness = "unknown"
	FreshnessCached  Freshness = "cached"
)

type Snapshot struct {
	Root                string       `json:"root"`
	Head                string       `json:"head,omitempty"`
	HasCommit           bool         `json:"has_commit"`
	Branch              string       `json:"branch,omitempty"`
	Detached            bool         `json:"detached"`
	Upstream            string       `json:"upstream,omitempty"`
	Remotes             []string     `json:"remotes"`
	Relationship        Relationship `json:"relationship"`
	ComparisonFreshness Freshness    `json:"comparison_freshness"`
	Ahead               int          `json:"ahead"`
	Behind              int          `json:"behind"`
	Dirty               bool         `json:"dirty"`
	Staged              bool         `json:"staged"`
	Unstaged            bool         `json:"unstaged"`
	Untracked           bool         `json:"untracked"`
	Conflicted          bool         `json:"conflicted"`
	ChangedPaths        []string     `json:"changed_paths"`
	ActiveOperation     string       `json:"active_operation,omitempty"`
}

// Inspect reads only local repository metadata. It never fetches, merges, rebases,
// switches branches, writes refs, or changes working files.
func Inspect(ctx context.Context, path string) (Snapshot, error) {
	if path == "" {
		return Snapshot{}, errors.New("empty repository path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return Snapshot{}, err
	}
	rootOutput, err := runGit(ctx, abs, "rev-parse", "--show-toplevel")
	if err != nil {
		return Snapshot{}, fmt.Errorf("not a Git working tree: %w", err)
	}
	root := strings.TrimSpace(string(rootOutput))
	if root == "" {
		return Snapshot{}, errors.New("Git returned an empty working-tree root")
	}
	root, err = filepath.Abs(filepath.Clean(root))
	if err != nil {
		return Snapshot{}, err
	}
	status, err := runGit(ctx, root, "status", "--porcelain=v2", "--branch", "--untracked-files=normal")
	if err != nil {
		return Snapshot{}, fmt.Errorf("inspect Git status: %w", err)
	}
	snapshot, err := parseV2Status(root, status)
	if err != nil {
		return Snapshot{}, err
	}
	remotes, err := runGit(ctx, root, "remote")
	if err != nil {
		return Snapshot{}, fmt.Errorf("inspect Git remote names: %w", err)
	}
	for _, remote := range strings.Split(strings.TrimSpace(string(remotes)), "\n") {
		if remote != "" {
			snapshot.Remotes = append(snapshot.Remotes, remote)
		}
	}
	sort.Strings(snapshot.Remotes)
	paths, err := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=normal")
	if err != nil {
		return Snapshot{}, fmt.Errorf("inspect changed paths: %w", err)
	}
	snapshot.ChangedPaths, err = parseV1Paths(paths)
	if err != nil {
		return Snapshot{}, err
	}
	snapshot.ActiveOperation = activeOperation(ctx, root)
	return snapshot, nil
}

const maxGitOutput = 8 << 20
const maxGitError = 64 << 10

func runGit(ctx context.Context, root string, args ...string) ([]byte, error) {
	gitArgs := []string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false", "-C", root}
	gitArgs = append(gitArgs, args...)
	cmd := exec.CommandContext(ctx, "git", gitArgs...)
	cmd.Env = gitEnvironment()
	stdout := &cappedBuffer{limit: maxGitOutput}
	stderr := &cappedBuffer{limit: maxGitError}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git command failed: %w", err)
	}
	if stdout.exceeded || stderr.exceeded {
		return nil, errors.New("Git inspection output exceeded the configured size limit")
	}
	return stdout.Bytes(), nil
}

type cappedBuffer struct {
	bytes.Buffer
	limit    int
	exceeded bool
}

func (b *cappedBuffer) Write(data []byte) (int, error) {
	originalLength := len(data)
	remaining := b.limit - b.Len()
	if remaining <= 0 {
		b.exceeded = true
		return originalLength, nil
	}
	if len(data) > remaining {
		_, _ = b.Buffer.Write(data[:remaining])
		b.exceeded = true
		return originalLength, nil
	}
	return b.Buffer.Write(data)
}

func parseV2Status(root string, output []byte) (Snapshot, error) {
	s := Snapshot{Root: root, Relationship: RelationshipNoUpstream, ComparisonFreshness: FreshnessNone}
	text := strings.TrimSuffix(string(output), "\n")
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# branch.oid ") {
			s.Head = strings.TrimPrefix(line, "# branch.oid ")
			s.HasCommit = s.Head != "" && s.Head != "(initial)"
			continue
		}
		if strings.HasPrefix(line, "# branch.head ") {
			s.Branch = strings.TrimPrefix(line, "# branch.head ")
			s.Detached = s.Branch == "(detached)"
			if s.Detached {
				s.Branch = ""
			}
			continue
		}
		if strings.HasPrefix(line, "# branch.upstream ") {
			s.Upstream = strings.TrimPrefix(line, "# branch.upstream ")
			s.Relationship = RelationshipUnknown
			s.ComparisonFreshness = FreshnessUnknown
			continue
		}
		if strings.HasPrefix(line, "# branch.ab ") {
			fields := strings.Fields(line)
			if len(fields) != 4 || !strings.HasPrefix(fields[2], "+") || !strings.HasPrefix(fields[3], "-") {
				return Snapshot{}, errors.New("malformed Git ahead/behind status")
			}
			ahead, err := strconv.Atoi(strings.TrimPrefix(fields[2], "+"))
			if err != nil {
				return Snapshot{}, fmt.Errorf("parse Git ahead count: %w", err)
			}
			behind, err := strconv.Atoi(strings.TrimPrefix(fields[3], "-"))
			if err != nil {
				return Snapshot{}, fmt.Errorf("parse Git behind count: %w", err)
			}
			s.Ahead, s.Behind = ahead, behind
			s.Relationship = relationship(ahead, behind)
			s.ComparisonFreshness = FreshnessCached
			continue
		}
		if strings.HasPrefix(line, "# ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		s.Dirty = true
		switch fields[0] {
		case "?":
			s.Untracked = true
		case "1", "2", "u":
			if len(fields) < 2 || len(fields[1]) != 2 {
				return Snapshot{}, errors.New("malformed Git porcelain-v2 record")
			}
			x, y := fields[1][0], fields[1][1]
			if x != '.' {
				s.Staged = true
			}
			if y != '.' {
				s.Unstaged = true
			}
			if fields[0] == "u" || x == 'U' || y == 'U' {
				s.Conflicted = true
			}
		default:
			return Snapshot{}, fmt.Errorf("unknown Git porcelain-v2 record type %q", fields[0])
		}
	}
	if s.Upstream == "" {
		s.Relationship = RelationshipNoUpstream
		s.ComparisonFreshness = FreshnessNone
	}
	return s, nil
}

func relationship(ahead, behind int) Relationship {
	switch {
	case ahead > 0 && behind > 0:
		return RelationshipDiverged
	case ahead > 0:
		return RelationshipAhead
	case behind > 0:
		return RelationshipBehind
	default:
		return RelationshipEqual
	}
}

func parseV1Paths(output []byte) ([]string, error) {
	var paths []string
	for offset := 0; offset < len(output); {
		if offset+3 > len(output) || output[offset+2] != ' ' {
			return nil, errors.New("malformed Git porcelain-v1 path record")
		}
		status := string(output[offset : offset+2])
		offset += 3
		path, next, err := nextNULPath(output, offset)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
		offset = next
		if strings.ContainsAny(status, "RC") {
			original, next, err := nextNULPath(output, offset)
			if err != nil {
				return nil, err
			}
			paths = append(paths, original)
			offset = next
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func nextNULPath(output []byte, offset int) (string, int, error) {
	if offset > len(output) {
		return "", offset, errors.New("malformed Git path offset")
	}
	relative := bytes.IndexByte(output[offset:], 0)
	if relative < 0 {
		return "", offset, errors.New("unterminated Git path record")
	}
	end := offset + relative
	return string(output[offset:end]), end + 1, nil
}

func activeOperation(ctx context.Context, root string) string {
	for _, operation := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_LOG"} {
		output, err := runGit(ctx, root, "rev-parse", "--git-path", operation)
		if err != nil {
			continue
		}
		path := strings.TrimSpace(string(output))
		if path == "" {
			continue
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		if _, err := os.Stat(path); err == nil {
			return operation
		}
	}
	return ""
}

func gitEnvironment() []string {
	blocked := map[string]struct{}{
		"GIT_DIR": {}, "GIT_WORK_TREE": {}, "GIT_INDEX_FILE": {}, "GIT_COMMON_DIR": {},
		"GIT_OBJECT_DIRECTORY": {}, "GIT_ALTERNATE_OBJECT_DIRECTORIES": {}, "GIT_CEILING_DIRECTORIES": {},
		"GIT_PREFIX": {}, "GIT_CONFIG": {}, "GIT_CONFIG_COUNT": {}, "GIT_CONFIG_PARAMETERS": {},
		"GIT_CONFIG_GLOBAL": {}, "GIT_CONFIG_SYSTEM": {}, "GIT_TRACE": {}, "GIT_TRACE_SETUP": {},
		"GIT_TRACE2_EVENT": {}, "GIT_SSH_COMMAND": {}, "GIT_ASKPASS": {}, "SSH_ASKPASS": {},
		"GIT_EXTERNAL_DIFF": {}, "GIT_PAGER": {}, "GIT_EDITOR": {}, "GIT_SEQUENCE_EDITOR": {},
	}
	env := make([]string, 0, len(os.Environ())+3)
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		if _, skip := blocked[key]; !skip {
			env = append(env, item)
		}
	}
	return append(env, "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_PAGER=cat")
}
