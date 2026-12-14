package instance

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestLockExcludesSecondProcessLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime", "core.lock")
	first, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if _, err := Acquire(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second lock error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	third, err := Acquire(path)
	if err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	third.Close()
}
