package staging

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var errManaged = errors.New("unsafe or changed managed copy")

// OpenManagedRoot requires an existing, private local owner folder. Pin every
// path component so a symlink cannot redirect writes into an original.
func OpenManagedRoot(path string) (*os.File, error) {
	if !filepath.IsAbs(path) || path == "/" || filepath.Clean(path) != path {
		return nil, errManaged
	}
	const flags = syscall.O_RDONLY | syscall.O_DIRECTORY | syscall.O_NOFOLLOW | syscall.O_CLOEXEC
	fd, err := syscall.Open("/", flags, 0)
	if err != nil {
		return nil, err
	}
	for _, part := range strings.Split(path[1:], "/") {
		next, e := syscall.Openat(fd, part, flags, 0)
		syscall.Close(fd)
		if e != nil {
			return nil, e
		}
		fd = next
	}
	var st syscall.Stat_t
	if syscall.Fstat(fd, &st) != nil || int(st.Uid) != os.Geteuid() || st.Mode&0077 != 0 {
		syscall.Close(fd)
		return nil, errManaged
	}
	return os.NewFile(uintptr(fd), path), nil
}

func safeLeaf(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !strings.ContainsRune(name, 0)
}

// PublishManaged writes only into a fresh private sibling. Any failure leaves
// evidence for review. Never replace or automatically remove an existing name.
func PublishManaged(root *os.File, folder, name string, data []byte, check func() error) error {
	if root == nil || check == nil || !safeLeaf(folder) || !safeLeaf(name) || strings.HasPrefix(folder, ".") {
		return errManaged
	}
	dir := int(root.Fd())
	pending := ".pending-" + folder
	if err := check(); err != nil {
		return err
	}
	if err := syscall.Mkdirat(dir, pending, 0700); err != nil {
		return err
	}
	if err := root.Sync(); err != nil {
		return err
	}
	fd, err := syscall.Openat(dir, pending, syscall.O_DIRECTORY|syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	file, err := syscall.Openat(fd, name, syscall.O_RDWR|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(file), name)
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = syscall.Fsync(fd); err != nil {
		return err
	}
	if err = check(); err != nil {
		return err
	}
	current, err := OpenManagedRoot(root.Name())
	if err != nil {
		return err
	}
	defer current.Close()
	if !sameEntry(dir, int(current.Fd())) {
		return errManaged
	}
	pinned, err := syscall.Openat(dir, pending, syscall.O_DIRECTORY|syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	stage := os.NewFile(uintptr(pinned), pending)
	defer stage.Close()
	if !sameEntry(fd, pinned) {
		return errManaged
	}
	entries, err := stage.ReadDir(2)
	if err != nil || len(entries) != 1 || entries[0].Name() != name {
		return errManaged
	}
	leaf, err := syscall.Openat(fd, name, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(leaf)
	var st syscall.Stat_t
	if !sameEntry(file, leaf) || syscall.Fstat(file, &st) != nil || st.Nlink != 1 {
		return errManaged
	}
	sum := sha256.Sum256(data)
	hash := sha256.New()
	if n, err := io.Copy(hash, io.NewSectionReader(f, 0, int64(len(data))+1)); err != nil || n != int64(len(data)) || !bytes.Equal(hash.Sum(nil), sum[:]) {
		return errManaged
	}
	if err = renameat2(dir, pending, dir, folder, renameNoReplace); err != nil {
		return err
	}
	return root.Sync()
}

func sameEntry(a, b int) bool {
	da, ia, ea := fdIdentity(a)
	db, ib, eb := fdIdentity(b)
	return ea == nil && eb == nil && da == db && ia == ib
}
