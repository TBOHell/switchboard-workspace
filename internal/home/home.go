// Package home resolves and initializes the private local Switchboard home.
package home

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Resolve returns the configured Switchboard home without creating it.
func Resolve() (string, error) {
	if configured := os.Getenv("SWITCHBOARD_HOME"); configured != "" {
		return filepath.Abs(filepath.Clean(configured))
	}
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		var err error
		base, err = os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve user home: %w", err)
		}
		base = filepath.Join(base, ".local", "state")
	}
	return filepath.Abs(filepath.Join(base, "switchboard"))
}

// Ensure creates the initial private directory layout. Existing symlink roots
// and roots owned by another user are not silently accepted.
func Ensure(root string) error {
	if root == "" {
		return errors.New("empty Switchboard home")
	}
	abs, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return err
	}
	if userHome, err := os.UserHomeDir(); err == nil && abs == filepath.Clean(userHome) {
		return errors.New("Switchboard home cannot be the user's home directory")
	}
	if abs == string(filepath.Separator) || abs == filepath.Clean(os.TempDir()) || abs == "/var/tmp" {
		return errors.New("Switchboard home cannot be a shared system directory")
	}
	info, err := os.Lstat(abs)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("Switchboard home must not be a symlink")
		}
		if !info.IsDir() {
			return errors.New("Switchboard home is not a directory")
		}
		if err := requireCurrentOwner(info); err != nil {
			return fmt.Errorf("unsafe Switchboard home: %w", err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			return errors.New("existing Switchboard home is not private; restrict it to mode 0700 before use")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect Switchboard home: %w", err)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return fmt.Errorf("create Switchboard home: %w", err)
	}
	if err := os.Chmod(abs, 0o700); err != nil {
		return fmt.Errorf("restrict Switchboard home permissions: %w", err)
	}
	for _, name := range []string{"config", "db", "projects", "runtime", "staging", "audit", "backups", "tmp"} {
		path := filepath.Join(abs, name)
		if info, err := os.Lstat(path); err == nil {
			if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return fmt.Errorf("refusing non-directory or symlink in Switchboard home: %s", name)
			}
			if err := requireCurrentOwner(info); err != nil {
				return fmt.Errorf("unsafe Switchboard directory %s: %w", name, err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		if err := os.MkdirAll(path, 0o700); err != nil {
			return fmt.Errorf("create %s: %w", name, err)
		}
		if err := os.Chmod(path, 0o700); err != nil {
			return fmt.Errorf("restrict %s permissions: %w", name, err)
		}
	}
	return nil
}

// Inspect checks an existing home without creating or changing anything. It
// rejects a missing home, a symlink, a non-directory, another owner, or a
// home that is not private.
func Inspect(root string) error {
	if root == "" {
		return errors.New("empty Switchboard home")
	}
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("Switchboard home does not exist; run \"sb check\" or \"sb serve\" first")
	}
	if err != nil {
		return fmt.Errorf("inspect Switchboard home: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("Switchboard home must not be a symlink")
	}
	if !info.IsDir() {
		return errors.New("Switchboard home is not a directory")
	}
	if err := requireCurrentOwner(info); err != nil {
		return fmt.Errorf("unsafe Switchboard home: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return errors.New("existing Switchboard home is not private; restrict it to mode 0700 before use")
	}
	return nil
}

func requireCurrentOwner(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify directory owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("directory is not owned by the current user")
	}
	return nil
}
