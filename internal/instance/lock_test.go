package instance

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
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

func TestLockExcludesSeparateProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime", "core.lock")
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelperProcess$")
	cmd.Env = append(os.Environ(), "SWITCHBOARD_LOCK_HELPER=1", "SWITCHBOARD_LOCK_HELPER_PATH="+path)
	stdout, err := cmd.StdoutPipe()
	if err != nil { t.Fatal(err) }
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil { t.Fatal(err) }
	stopped := false
	defer func() {
		if !stopped {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() || scanner.Text() != "LOCKED" {
		t.Fatalf("lock helper did not acquire lock: %v", scanner.Err())
	}
	if _, err := Acquire(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second process lock error = %v", err)
	}
	if err := cmd.Process.Kill(); err != nil { t.Fatal(err) }
	_ = cmd.Wait()
	stopped = true
	lock, err := Acquire(path)
	if err != nil { t.Fatalf("lock after helper exit: %v", err) }
	lock.Close()
}

func TestLockHelperProcess(t *testing.T) {
	if os.Getenv("SWITCHBOARD_LOCK_HELPER") != "1" { return }
	lock, err := Acquire(os.Getenv("SWITCHBOARD_LOCK_HELPER_PATH"))
	if err != nil { fmt.Fprintln(os.Stdout, "LOCK_ERROR:", err); os.Exit(2) }
	defer lock.Close()
	fmt.Fprintln(os.Stdout, "LOCKED")
	select {}
}
