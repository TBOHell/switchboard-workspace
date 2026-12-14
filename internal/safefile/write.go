// Package safefile provides same-directory atomic replacement for small records.
package safefile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// Write replaces path with data using a temporary sibling, file sync, rename,
// and parent-directory sync. It refuses to follow a symlink at the target.
type writeHooks struct {
	beforeRename func() error
	afterRename  func() error
}

func Write(path string, data []byte, mode os.FileMode) error {
	return writeWithHooks(path, data, mode, writeHooks{})
}

func writeWithHooks(path string, data []byte, mode os.FileMode, hooks writeHooks) error {
	if path == "" {
		return errors.New("empty target path")
	}
	path, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create parent: %w", err)
	}
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return errors.New("safe-write parent must be a real directory")
	}
	stat, ok := dirInfo.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) {
		return errors.New("safe-write parent must be owned by the current user")
	}
	if dirInfo.Mode().Perm()&0o077 != 0 {
		return errors.New("safe-write parent must be private (mode 0700)")
	}
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return errors.New("refusing to replace symlink target")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect target: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".switchboard-write-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(mode.Perm()); err != nil {
		tmp.Close()
		return fmt.Errorf("set mode: %w", err)
	}
	if _, err := io.Copy(tmp, bytesReader(data)); err != nil {
		tmp.Close()
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	if hooks.beforeRename != nil {
		if err := hooks.beforeRename(); err != nil {
			return fmt.Errorf("pre-rename hook: %w", err)
		}
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace target: %w", err)
	}
	if hooks.afterRename != nil {
		if err := hooks.afterRename(); err != nil {
			return fmt.Errorf("post-rename hook: %w", err)
		}
	}
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open parent for sync: %w", err)
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("sync parent directory: %w", err)
	}
	return nil
}

type byteReader struct {
	data   []byte
	offset int
}

func bytesReader(data []byte) *byteReader { return &byteReader{data: data} }
func (r *byteReader) Read(p []byte) (int, error) {
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.offset:])
	r.offset += n
	return n, nil
}
