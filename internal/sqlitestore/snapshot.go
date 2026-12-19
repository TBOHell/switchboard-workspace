package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Snapshot prepares a standalone SQLite file for the backup service inside
// an existing private Core directory. VACUUM INTO sees a consistent database
// including committed WAL pages. Readers continue; other writers queue.
// A failed attempt never replaces a previous snapshot. Keep incomplete
// artifacts for explicit recovery/cleanup and never return them as backups.
func (s *Store) Snapshot(ctx context.Context, dir string) (string, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return "", errors.New("expected an absolute private snapshot directory")
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil || real != dir {
		return "", errors.New("snapshot directory unavailable or aliased")
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm()&0077 != 0 || stat.Uid != uint32(os.Getuid()) {
		return "", errors.New("unsafe snapshot directory")
	}
	var path string
	err = s.Write(ctx, func(c *sql.Conn) error {
		f, err := os.CreateTemp(dir, "snapshot-*.db")
		if err != nil {
			return err
		}
		path = f.Name()
		if err := f.Close(); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
			return fmt.Errorf("snapshot incomplete at %s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() == 0 || st.Mode().Perm()&0077 != 0 {
		return "", errors.New("invalid snapshot output")
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	parent, err := os.Open(dir)
	if err != nil {
		return "", err
	}
	defer parent.Close()
	if err := parent.Sync(); err != nil {
		return "", err
	}
	return path, nil
}
