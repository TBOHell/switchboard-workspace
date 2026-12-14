// Package instance provides Linux process ownership for the local Core.
package instance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

var ErrAlreadyRunning = errors.New("Switchboard Core is already running")

type Lock struct {
	file *os.File
}

func Acquire(path string) (*Lock, error) {
	if path == "" {
		return nil, errors.New("empty lock path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	parent := filepath.Dir(abs)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return nil, fmt.Errorf("create runtime directory: %w", err)
	}
	dirInfo, err := os.Lstat(parent)
	if err != nil {
		return nil, err
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return nil, errors.New("runtime directory must be a real directory")
	}
	if err := requireOwner(dirInfo); err != nil {
		return nil, fmt.Errorf("unsafe runtime directory: %w", err)
	}
	if dirInfo.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("runtime directory must be private (mode 0700)")
	}
	fd, err := syscall.Open(abs, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open Core lock without following symlinks: %w", err)
	}
	f := os.NewFile(uintptr(fd), abs)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("instance lock must be a regular file")
	}
	if err := requireOwner(info); err != nil {
		f.Close()
		return nil, fmt.Errorf("unsafe instance lock: %w", err)
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("acquire Core lock: %w", err)
	}
	return &Lock{file: f}, nil
}

func (l *Lock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if err != nil {
		return err
	}
	return closeErr
}

func requireOwner(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify owner on this platform")
	}
	if stat.Uid != uint32(os.Getuid()) {
		return errors.New("path is not owned by the current user")
	}
	return nil
}
