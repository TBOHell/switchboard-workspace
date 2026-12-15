package staging

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// Flags for renameat2(2). The syscall has no wrapper in the standard library;
// its number is in renameat2_<arch>.go.
const (
	renameNoReplace = 1 // fail with EEXIST if the new name exists
	renameExchange  = 2 // atomically swap the two names
)

func renameat2(olddir int, oldname string, newdir int, newname string, flags uint) error {
	o, err := syscall.BytePtrFromString(oldname)
	if err != nil {
		return err
	}
	n, err := syscall.BytePtrFromString(newname)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(sysRenameat2, uintptr(olddir), uintptr(unsafe.Pointer(o)),
		uintptr(newdir), uintptr(unsafe.Pointer(n)), uintptr(flags), 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// readlinkFd reads the target of the symlink that fd (opened with
// O_PATH|O_NOFOLLOW) refers to.
func readlinkFd(fd int) (string, error) {
	empty := []byte{0}
	for size := 256; size <= 1<<16; size *= 2 {
		buf := make([]byte, size)
		n, _, errno := syscall.Syscall6(syscall.SYS_READLINKAT, uintptr(fd), uintptr(unsafe.Pointer(&empty[0])),
			uintptr(unsafe.Pointer(&buf[0])), uintptr(size), 0, 0)
		if errno != 0 {
			return "", errno
		}
		if int(n) < size {
			return string(buf[:n]), nil
		}
	}
	return "", errors.New("symlink target too long")
}

// errGone marks a path whose parent folders no longer lead to it without
// following a symlink: the originals changed shape.
var errGone = errors.New("path no longer exists as recorded")

// openParent opens the folder that holds rel under root, walking each parent
// with O_NOFOLLOW. A missing parent, a parent that is not a folder and a
// parent that is a symlink all return errGone.
func openParent(root int, rel string) (int, string, error) {
	parts := strings.Split(rel, "/")
	dir, err := syscall.Dup(root)
	if err != nil {
		return -1, "", err
	}
	syscall.CloseOnExec(dir)
	for _, p := range parts[:len(parts)-1] {
		next, err := syscall.Openat(dir, p, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(dir)
		if err != nil {
			if goneErr(err) {
				return -1, "", fmt.Errorf("%w: parent folder %s: %v", errGone, p, err)
			}
			return -1, "", fmt.Errorf("parent folder %s: %w", p, err)
		}
		dir = next
	}
	return dir, parts[len(parts)-1], nil
}

// goneErr reports errors that mean "not there as a real folder or entry".
func goneErr(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ELOOP)
}

// fdIdentity returns the device and inode of an open file.
func fdIdentity(fd int) (uint64, uint64, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return 0, 0, err
	}
	return uint64(st.Dev), uint64(st.Ino), nil
}

// openRoot opens an originals folder without following a symlink at its
// final component.
func openRoot(path string) (int, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("open originals: %w", err)
	}
	return fd, nil
}

// openPrivateDir opens a Core-owned folder (lock or evidence storage) and
// checks that it is a real folder owned by this user with no group or other
// access. The checks are made on the opened folder, not on the path.
func openPrivateDir(path, what string) (int, error) {
	if path == "" {
		return -1, fmt.Errorf("%s folder required", what)
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("%s folder: %w", what, err)
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	if int(st.Uid) != os.Geteuid() || st.Mode&0o077 != 0 {
		syscall.Close(fd)
		return -1, fmt.Errorf("%s folder must be owned by this user with no group or other access", what)
	}
	return fd, nil
}
