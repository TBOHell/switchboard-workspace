package journal

import (
	"errors"
	"os"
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
