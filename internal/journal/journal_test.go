package journal

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBeginIsIdempotentAndCompleteIsStable(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal", "ops.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	digest := Digest([]byte(`{"action":"create"}`))
	first, created, err := j.Begin("req-1", digest)
	if err != nil || !created {
		t.Fatalf("first Begin: %v %v", created, err)
	}
	second, created, err := j.Begin("req-1", digest)
	if err != nil || created || second.State != first.State {
		t.Fatalf("duplicate Begin: %#v %v %v", second, created, err)
	}
	if _, _, err := j.Begin("req-1", Digest([]byte(`{"action":"delete"}`))); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	completed, err := j.Complete("req-1", []byte(`{"ok":true}`))
	if err != nil || completed.State != "completed" {
		t.Fatalf("Complete: %#v %v", completed, err)
	}
	if _, err := j.Complete("req-1", []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Complete("req-1", []byte(`{"ok":false}`)); !errors.Is(err, ErrAlreadyCompleted) {
		t.Fatalf("expected completed conflict, got %v", err)
	}
}

func TestConcurrentBeginCreatesExactlyOnePendingRecord(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal", "ops.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	const workers = 24
	var created atomic.Int32
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, fresh, err := j.Begin("same-request", Digest([]byte("same-payload")))
			if err != nil {
				errs <- err
				return
			}
			if fresh {
				created.Add(1)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if got := created.Load(); got != 1 {
		t.Fatalf("created count = %d, want 1", got)
	}
}

func TestJournalFailsClosedOnCorruptRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal", "ops.jsonl")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("first", Digest([]byte("one"))); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("{truncated\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("second", Digest([]byte("two"))); err == nil {
		t.Fatal("expected corrupt journal to fail closed")
	}
}

func TestBeginRejectsInvalidDigest(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal", "ops.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("key", "not-a-digest"); err == nil {
		t.Fatal("expected invalid digest rejection")
	}
}

func TestJournalRejectsIncompleteFinalRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal", "ops.jsonl")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("first", Digest([]byte("one"))); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(info.Size() - 1); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("second", Digest([]byte("two"))); err == nil {
		t.Fatal("expected incomplete final record to fail closed")
	}
}

func TestOpenRejectsPermissiveOrSymlinkParent(t *testing.T) {
	root := t.TempDir()
	permissive := filepath.Join(root, "permissive")
	if err := os.Mkdir(permissive, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(filepath.Join(permissive, "ops.jsonl")); err == nil {
		t.Fatal("expected permissive parent to be rejected")
	}
	link := filepath.Join(root, "parent-link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Skip(err)
	}
	if _, err := Open(filepath.Join(link, "ops.jsonl")); err == nil {
		t.Fatal("expected symlink parent to be rejected")
	}
}

func TestBeginRejectsSymlinkJournalAndLockFiles(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	journalPath := filepath.Join(parent, "ops.jsonl")
	if err := os.Symlink(target, journalPath); err != nil {
		t.Skip(err)
	}
	j, err := Open(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Begin("key", Digest([]byte("payload"))); err == nil {
		t.Fatal("expected symlink journal file to be rejected")
	}
	if err := os.Remove(journalPath); err != nil {
		t.Fatal(err)
	}
	lockPath := journalPath + ".lock"
	if err := os.Symlink(target, lockPath); err != nil {
		t.Skip(err)
	}
	if _, _, err := j.Begin("key", Digest([]byte("payload"))); err == nil {
		t.Fatal("expected symlink lock file to be rejected")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "preserve" {
		t.Fatalf("symlink target changed: %q, %v", got, err)
	}
}

func TestConcurrentBeginAcrossProcessesCreatesOneRecord(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "journal", "ops.jsonl")
	if _, err := Open(path); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	commands := make([]*exec.Cmd, 0, workers)
	outputs := make([]string, 0, workers)
	for i := 0; i < workers; i++ {
		output := filepath.Join(root, fmt.Sprintf("worker-%d.result", i))
		cmd := exec.Command(os.Args[0], "-test.run=^TestJournalHelperProcess$")
		cmd.Env = append(os.Environ(), "SWITCHBOARD_JOURNAL_HELPER=1", "SWITCHBOARD_JOURNAL_PATH="+path, "SWITCHBOARD_JOURNAL_OUTPUT="+output)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, cmd)
		outputs = append(outputs, output)
	}
	for _, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("journal helper process failed: %v", err)
		}
	}
	created := 0
	for _, output := range outputs {
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) == "created" {
			created++
		} else if string(data) != "existing" {
			t.Fatalf("unexpected helper result: %q", data)
		}
	}
	if created != 1 {
		t.Fatalf("created results = %d, want exactly one", created)
	}
}

func TestJournalHelperProcess(t *testing.T) {
	if os.Getenv("SWITCHBOARD_JOURNAL_HELPER") != "1" {
		return
	}
	j, err := Open(os.Getenv("SWITCHBOARD_JOURNAL_PATH"))
	if err != nil {
		os.Exit(2)
	}
	_, created, err := j.Begin("shared-request", Digest([]byte("shared-payload")))
	if err != nil {
		os.Exit(3)
	}
	result := "existing"
	if created {
		result = "created"
	}
	if err := os.WriteFile(os.Getenv("SWITCHBOARD_JOURNAL_OUTPUT"), []byte(result), 0o600); err != nil {
		os.Exit(4)
	}
}

func TestLookupNeverCreates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal", "ops.jsonl")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := j.Lookup(""); err == nil {
		t.Fatal("empty key accepted")
	}
	if _, ok, err := j.Lookup("req-1"); err != nil || ok {
		t.Fatalf("missing key: %v %v", ok, err)
	}
	// Lookup must not have begun the operation.
	if _, created, err := j.Begin("req-1", Digest([]byte("a"))); err != nil || !created {
		t.Fatalf("Begin after Lookup: %v %v", created, err)
	}
	rec, ok, err := j.Lookup("req-1")
	if err != nil || !ok || rec.State != "pending" {
		t.Fatalf("pending: %#v %v %v", rec, ok, err)
	}
	if _, err := j.Complete("req-1", []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	rec, ok, err = j.Lookup("req-1")
	if err != nil || !ok || rec.State != "completed" || string(rec.Result) != `{"ok":true}` {
		t.Fatalf("completed: %#v %v %v", rec, ok, err)
	}
}
