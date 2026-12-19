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
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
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
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	stopped = true
	lock, err := Acquire(path)
	if err != nil {
		t.Fatalf("lock after helper exit: %v", err)
	}
	lock.Close()
}

func TestLockHelperProcess(t *testing.T) {
	if os.Getenv("SWITCHBOARD_LOCK_HELPER") != "1" {
		return
	}
	lock, err := Acquire(os.Getenv("SWITCHBOARD_LOCK_HELPER_PATH"))
	if err != nil {
		fmt.Fprintln(os.Stdout, "LOCK_ERROR:", err)
		os.Exit(2)
	}
	defer lock.Close()
	fmt.Fprintln(os.Stdout, "LOCKED")
	select {}
}

func TestAcquireRejectsSymlinkLockPath(t *testing.T) {
	runtimeDir := filepath.Join(t.TempDir(), "runtime")
	if err := os.Mkdir(runtimeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "protected")
	if err := os.WriteFile(target, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(runtimeDir, "core.lock")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if _, err := Acquire(link); err == nil {
		t.Fatal("expected symlink lock path to be rejected")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "preserve" {
		t.Fatalf("symlink target changed: %q, %v", got, err)
	}
}

func TestAcquireRejectsUnsafeRuntimeDirectory(t *testing.T) {
	root := t.TempDir()
	permissive := filepath.Join(root, "permissive")
	if err := os.Mkdir(permissive, 0o755); err != nil {
		t.Fatal(err)
	}
	// Exercise the intended permissions even under a private umask.
	if err := os.Chmod(permissive, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(filepath.Join(permissive, "core.lock")); err == nil {
		t.Fatal("expected permissive runtime directory to be rejected")
	}
	link := filepath.Join(root, "runtime-link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Skip(err)
	}
	if _, err := Acquire(filepath.Join(link, "core.lock")); err == nil {
		t.Fatal("expected symlink runtime directory to be rejected")
	}
}
