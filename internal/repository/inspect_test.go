package repository

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInspectCleanRepositoryWithoutUpstream(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "README.md"), "initial\n")
	git(t, root, "add", "README.md")
	git(t, root, "commit", "-m", "initial")

	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Root != root || !snapshot.HasCommit || snapshot.Head == "" {
		t.Fatalf("unexpected repository identity: %#v", snapshot)
	}
	if snapshot.Branch != "main" || snapshot.Detached {
		t.Fatalf("unexpected branch state: %#v", snapshot)
	}
	if snapshot.Dirty || snapshot.Staged || snapshot.Unstaged || snapshot.Untracked {
		t.Fatalf("clean repository reported dirty: %#v", snapshot)
	}
	if snapshot.Relationship != RelationshipNoUpstream || snapshot.ComparisonFreshness != FreshnessNone {
		t.Fatalf("unexpected upstream state: %#v", snapshot)
	}
}

func TestInspectReportsStagedUnstagedAndUntrackedPaths(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "tracked.txt"), "initial\n")
	git(t, root, "add", "tracked.txt")
	git(t, root, "commit", "-m", "initial")

	write(t, filepath.Join(root, "tracked.txt"), "modified\n")
	write(t, filepath.Join(root, "staged.txt"), "staged\n")
	git(t, root, "add", "staged.txt")
	write(t, filepath.Join(root, "untracked with space.txt"), "untracked\n")
	write(t, filepath.Join(root, "line\nbreak.txt"), "newline path\n")

	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.Dirty || !snapshot.Staged || !snapshot.Unstaged || !snapshot.Untracked {
		t.Fatalf("dirty states not represented: %#v", snapshot)
	}
	want := map[string]bool{"staged.txt": false, "tracked.txt": false, "untracked with space.txt": false, "line\nbreak.txt": false}
	for _, path := range snapshot.ChangedPaths {
		if _, ok := want[path]; ok {
			want[path] = true
		}
	}
	for path, found := range want {
		if !found {
			t.Errorf("changed path %q missing from %#v", path, snapshot.ChangedPaths)
		}
	}
}

func TestInspectUsesCachedUpstreamStateAndNeverFetches(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "base.txt"), "base\n")
	git(t, root, "add", "base.txt")
	git(t, root, "commit", "-m", "base")

	remote := filepath.Join(t.TempDir(), "remote.git")
	git(t, t.TempDir(), "init", "--bare", remote)
	git(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	git(t, root, "remote", "add", "origin", remote)
	git(t, root, "push", "-u", "origin", "HEAD:main")

	other := filepath.Join(t.TempDir(), "other")
	git(t, t.TempDir(), "clone", remote, other)
	git(t, other, "config", "user.name", "Test User")
	git(t, other, "config", "user.email", "test@example.invalid")
	write(t, filepath.Join(other, "remote.txt"), "remote\n")
	git(t, other, "add", "remote.txt")
	git(t, other, "commit", "-m", "remote change")
	git(t, other, "push", "origin", "HEAD:main")

	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Relationship != RelationshipEqual || snapshot.Ahead != 0 || snapshot.Behind != 0 {
		t.Fatalf("Inspect unexpectedly refreshed remote state: %#v", snapshot)
	}
	if snapshot.ComparisonFreshness != FreshnessCached {
		t.Fatalf("expected cached comparison, got %#v", snapshot)
	}

	git(t, root, "fetch", "origin")
	snapshot, err = Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Relationship != RelationshipBehind || snapshot.Behind != 1 || snapshot.Ahead != 0 {
		t.Fatalf("expected one commit behind, got %#v", snapshot)
	}

	write(t, filepath.Join(root, "local.txt"), "local\n")
	git(t, root, "add", "local.txt")
	git(t, root, "commit", "-m", "local change")
	snapshot, err = Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Relationship != RelationshipDiverged || snapshot.Ahead != 1 || snapshot.Behind != 1 {
		t.Fatalf("expected diverged state, got %#v", snapshot)
	}
}

func TestInspectDetectsDetachedHeadAndSubdirectory(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "file.txt"), "initial\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "initial")
	git(t, root, "checkout", "--detach", "HEAD")
	subdir := filepath.Join(root, "nested")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	snapshot, err := Inspect(context.Background(), subdir)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.Detached || snapshot.Branch != "" || snapshot.Root != root {
		t.Fatalf("detached/subdirectory state incorrect: %#v", snapshot)
	}
}

func TestInspectRejectsNonRepository(t *testing.T) {
	if _, err := Inspect(context.Background(), t.TempDir()); err == nil {
		t.Fatal("expected non-repository path to fail")
	}
}

func TestInspectHandlesUnbornRepository(t *testing.T) {
	root := initRepo(t)
	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.HasCommit || snapshot.Head != "(initial)" || snapshot.Branch != "main" {
		t.Fatalf("unexpected unborn branch state: %#v", snapshot)
	}
}

func TestInspectDetectsMergeConflictAndOperation(t *testing.T) {
	root := initRepo(t)
	file := filepath.Join(root, "conflict.txt")
	write(t, file, "base\n")
	git(t, root, "add", "conflict.txt")
	git(t, root, "commit", "-m", "base")
	git(t, root, "checkout", "-b", "side")
	write(t, file, "side\n")
	git(t, root, "commit", "-am", "side change")
	git(t, root, "checkout", "main")
	write(t, file, "main\n")
	git(t, root, "commit", "-am", "main change")
	cmd := exec.Command("git", "-C", root, "merge", "side")
	if err := cmd.Run(); err == nil {
		t.Fatal("expected merge conflict")
	}
	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.Conflicted || snapshot.ActiveOperation != "MERGE_HEAD" {
		t.Fatalf("conflict/operation not detected: %#v", snapshot)
	}
}

func TestInspectDoesNotRefreshGitIndex(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "tracked.txt"), "initial\n")
	git(t, root, "add", "tracked.txt")
	git(t, root, "commit", "-m", "initial")
	write(t, filepath.Join(root, "tracked.txt"), "changed\n")
	index := filepath.Join(root, ".git", "index")
	before, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Inspect(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("Inspect modified index timestamp: before %v after %v", before.ModTime(), after.ModTime())
	}
}

func initRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-b", "main")
	git(t, root, "config", "user.name", "Test User")
	git(t, root, "config", "user.email", "test@example.invalid")
	return root
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
	return string(output)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInspectIgnoresGitEnvironmentOverrides(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "file.txt"), "initial\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "initial")
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "not-a-repository"))
	t.Setenv("GIT_WORK_TREE", t.TempDir())
	t.Setenv("GIT_INDEX_FILE", filepath.Join(t.TempDir(), "wrong-index"))
	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Root != root || !snapshot.HasCommit {
		t.Fatalf("environment overrode repository path: %#v", snapshot)
	}
}

func TestInspectListsRemoteNamesWithoutExposingURLs(t *testing.T) {
	root := initRepo(t)
	write(t, filepath.Join(root, "file.txt"), "initial\n")
	git(t, root, "add", "file.txt")
	git(t, root, "commit", "-m", "initial")
	first := filepath.Join(t.TempDir(), "first.git")
	second := filepath.Join(t.TempDir(), "second.git")
	git(t, t.TempDir(), "init", "--bare", first)
	git(t, t.TempDir(), "init", "--bare", second)
	git(t, root, "remote", "add", "origin", first)
	git(t, root, "remote", "add", "backup", second)
	snapshot, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Remotes) != 2 || snapshot.Remotes[0] != "backup" || snapshot.Remotes[1] != "origin" {
		t.Fatalf("unexpected remote names: %#v", snapshot.Remotes)
	}
}

func TestCappedBufferBoundsCapturedOutput(t *testing.T) {
	buffer := &cappedBuffer{limit: 4}
	n, err := buffer.Write([]byte("123456"))
	if err != nil || n != 6 {
		t.Fatalf("Write = %d, %v; want 6, nil", n, err)
	}
	if buffer.String() != "1234" || !buffer.exceeded {
		t.Fatalf("unexpected bounded output: %q exceeded=%v", buffer.String(), buffer.exceeded)
	}
}
