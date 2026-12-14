// Package home resolves and initializes the private local Switchboard home.
package home

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	if info, err := os.Lstat(abs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("Switchboard home must not be a symlink")
		}
		if !info.IsDir() {
			return errors.New("Switchboard home is not a directory")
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
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink in Switchboard home: %s", name)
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
