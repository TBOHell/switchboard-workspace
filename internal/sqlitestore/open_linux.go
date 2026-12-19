package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
)

// OpenExisting opens a Core-owned database without CREATE. Keep the driver
// name in trusted configuration. A recognized filesystem is a prerequisite,
// not evidence that the device honors sync or that the volume is permanent.
func OpenExisting(ctx context.Context, driver, path string, limits Limits) (*Store, error) {
	return openFile(ctx, driver, path, limits, current)
}

// Create reserves a new private file exclusively. A failed initialization
// leaves evidence for inspection. No existing database is ever repurposed.
func Create(ctx context.Context, driver, path string, limits Limits) (*Store, error) {
	return openFile(ctx, driver, path, limits, initialize)
}
func openFile(ctx context.Context, driver, path string, limits Limits, mode openMode) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !limits.valid() {
		return nil, errors.New("invalid SQLite limits")
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, errors.New("expected an absolute database path")
	}
	parent := filepath.Dir(path)
	real, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return nil, err
	}
	if real != parent {
		return nil, errors.New("database path contains symlinks")
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	if !dir.IsDir() || !private(dir) {
		return nil, errors.New("expected private database directory")
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(parent, &fs); err != nil {
		return nil, err
	}
	if !localFilesystem(uint32(fs.Type)) {
		return nil, errors.New("unsupported SQLite filesystem")
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		info, err := os.Lstat(path + suffix)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if mode == initialize || !info.Mode().IsRegular() || !private(info) {
			return nil, errors.New("unexpected SQLite sidecar")
		}
	}
	if mode != initialize {
		if err := checkFile(path, dir, false); err != nil {
			return nil, err
		}
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw"}
	db, err := sql.Open(driver, uri.String())
	if err != nil {
		return nil, err
	}
	if mode == initialize {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			db.Close()
			return nil, err
		}
		if err := f.Close(); err != nil {
			db.Close()
			return nil, err
		}
	}
	if mode == initialize {
		if err := checkFile(path, dir, true); err != nil {
			db.Close()
			return nil, err
		}
	}
	return openPool(ctx, db, limits, mode)
}
func private(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Uid == uint32(os.Getuid()) && info.Mode().Perm()&0077 == 0 && (!info.Mode().IsRegular() || st.Nlink == 1)
}

func localFilesystem(magic uint32) bool {
	switch magic {
	case 0xef53, 0x9123683e, 0x58465342, 0xf2f52010:
		// ext family, btrfs, XFS and F2FS.
		return true
	default:
		return false
	}
}

func checkFile(path string, dir os.FileInfo, empty bool) error {
	file, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !file.Mode().IsRegular() || !private(file) || (file.Size() == 0) != empty || file.Sys().(*syscall.Stat_t).Dev != dir.Sys().(*syscall.Stat_t).Dev {
		return errors.New("unsafe or unexpected SQLite database file")
	}
	return nil
}
