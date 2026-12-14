package journal

import (
	"errors"
	"testing"
)

func TestBeginIsIdempotentAndCompleteIsStable(t *testing.T) {
	j, err := Open(t.TempDir() + "/ops.jsonl")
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
