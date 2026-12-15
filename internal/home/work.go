package home

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveWork returns the configured work folder without creating it. The
// work folder is its own setting, separate from the Switchboard home
// (owner, 2026-12-15): SWITCHBOARD_WORK if set, otherwise ~/Switchboard/work.
func ResolveWork() (string, error) {
	if configured := os.Getenv("SWITCHBOARD_WORK"); configured != "" {
		return filepath.Abs(filepath.Clean(configured))
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	return filepath.Abs(filepath.Join(userHome, "Switchboard", "work"))
}

// CheckWork refuses a work folder that overlaps the Switchboard home (its
// database and Managed store live there) or any registered original, in
// either direction. Paths are compared after resolving symlinks in the part
// of each path that exists, so a symlink cannot hide an overlap. It also
// refuses the filesystem root, the user's home and shared temporary folders.
// It creates and changes nothing.
func CheckWork(work, switchboardHome string, originals []string) error {
	if work == "" {
		return errors.New("empty work folder")
	}
	if !filepath.IsAbs(work) || filepath.Clean(work) != work {
		return fmt.Errorf("work folder %q must be an absolute, clean path", work)
	}
	w, err := canonical(work)
	if err != nil {
		return fmt.Errorf("work folder: %w", err)
	}
	for _, shared := range sharedFolders() {
		if w == shared {
			return fmt.Errorf("work folder cannot be %s", shared)
		}
	}
	if switchboardHome == "" {
		return errors.New("empty Switchboard home")
	}
	h, err := canonical(switchboardHome)
	if err != nil {
		return fmt.Errorf("Switchboard home: %w", err)
	}
	if overlaps(w, h) {
		return errors.New("work folder overlaps the Switchboard home")
	}
	for i, original := range originals {
		if original == "" {
			return fmt.Errorf("registered original %d is empty", i)
		}
		o, err := canonical(original)
		if err != nil {
			return fmt.Errorf("registered original %d: %w", i, err)
		}
		if overlaps(w, o) {
			return fmt.Errorf("work folder overlaps registered original %d", i)
		}
	}
	return nil
}

// EnsureWork runs CheckWork, then creates the work folder as a private
// directory owned by the current user. An existing symlink, non-directory,
// folder owned by another user or folder that is not private is refused and
// left unchanged. The check runs again after creation.
func EnsureWork(work, switchboardHome string, originals []string) error {
	if err := CheckWork(work, switchboardHome, originals); err != nil {
		return err
	}
	info, err := os.Lstat(work)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("work folder must not be a symlink")
		}
		if !info.IsDir() {
			return errors.New("work folder is not a directory")
		}
		if err := requireCurrentOwner(info); err != nil {
			return fmt.Errorf("unsafe work folder: %w", err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			return errors.New("existing work folder is not private; restrict it to mode 0700 before use")
		}
	case errors.Is(err, os.ErrNotExist):
		if err := os.MkdirAll(work, 0o700); err != nil {
			return fmt.Errorf("create work folder: %w", err)
		}
		if err := os.Chmod(work, 0o700); err != nil {
			return fmt.Errorf("restrict work folder permissions: %w", err)
		}
	default:
		return fmt.Errorf("inspect work folder: %w", err)
	}
	return CheckWork(work, switchboardHome, originals)
}

// canonical makes p absolute and resolves symlinks in its longest existing
// ancestor; the missing remainder is appended unchanged.
func canonical(p string) (string, error) {
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		return "", err
	}
	existing, rest := abs, ""
	for {
		if _, err := os.Lstat(existing); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			break
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, rest), nil
}

// overlaps reports whether a and b are the same folder or one contains the
// other. Both must be clean absolute paths.
func overlaps(a, b string) bool {
	return within(a, b) || within(b, a)
}

func within(p, dir string) bool {
	if dir == string(filepath.Separator) {
		return true
	}
	return p == dir || strings.HasPrefix(p, dir+string(filepath.Separator))
}

func sharedFolders() []string {
	list := []string{string(filepath.Separator), "/tmp", "/var/tmp"}
	if tmp, err := canonical(os.TempDir()); err == nil {
		list = append(list, tmp)
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		if c, err := canonical(userHome); err == nil {
			list = append(list, c)
		}
	}
	return list
}

// CheckOriginal refuses an original that overlaps the Switchboard home, in
// either direction and after resolving symlinks. Switchboard's own storage
// (journal, evidence, locks) must never become a folder that apply writes
// to, and an original must never contain it.
func CheckOriginal(original, switchboardHome string) error {
	if original == "" || switchboardHome == "" {
		return errors.New("empty original or Switchboard home")
	}
	o, err := canonical(original)
	if err != nil {
		return fmt.Errorf("original: %w", err)
	}
	h, err := canonical(switchboardHome)
	if err != nil {
		return fmt.Errorf("Switchboard home: %w", err)
	}
	if overlaps(o, h) {
		return errors.New("original overlaps the Switchboard home")
	}
	return nil
}
