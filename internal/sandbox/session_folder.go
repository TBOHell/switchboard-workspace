//go:build linux && (amd64 || arm64)

package sandbox

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"syscall"
	"unsafe"
)

// A session's disk-backed overlay folders live under the Switchboard work
// folder (ADR-0028):
//
//	<work>/sessions/<id>/changes  the overlay's changes folder: the session's diff
//	<work>/sessions/<id>/overlay  the overlay's internal work folder
//
// The kernel leaves a folder inside "overlay" with mode 000, and a session
// can leave folders in "changes" that the owner cannot write, so removal
// restores permissions as it goes. Every step works through descriptors
// opened without following symlinks, starting from the work folder.

const (
	sessionsDir       = "sessions"
	sessionChanges    = "changes"
	sessionOverlay    = "overlay"
	maxRemoveDepth    = 4096
	atRemoveDir       = 0x200 // AT_REMOVEDIR
	sessionFolderMode = 0o700
	sessionOPath      = 0x200000 // O_PATH on amd64 and arm64; not in package syscall
)

var sessionIDPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// ErrSessionInUse is returned when a session folder's lock is held, which
// means a session may still be writing to it.
var ErrSessionInUse = errors.New("session folder is in use")

// SessionFolder names one session's folders under a work folder.
type SessionFolder struct {
	Work string // the Switchboard work folder (absolute, clean)
	ID   string // 16 lowercase hex digits
}

// Dir is the session's folder.
func (s SessionFolder) Dir() string { return filepath.Join(s.Work, sessionsDir, s.ID) }

// Changes is the overlay's changes folder (upper layer).
func (s SessionFolder) Changes() string { return filepath.Join(s.Dir(), sessionChanges) }

// OverlayWork is the overlay's internal work folder.
func (s SessionFolder) OverlayWork() string { return filepath.Join(s.Dir(), sessionOverlay) }

// Overlay returns the overlay that puts original at dest with this
// session's changes on disk.
func (s SessionFolder) Overlay(original, dest string) Overlay {
	return Overlay{Lower: original, Upper: s.Changes(), Work: s.OverlayWork(), Dest: dest}
}

// NewSessionFolder creates a new, empty session folder under work. The
// work folder must be an existing private directory owned by the current
// user and not a symlink; "sessions" is created private if missing and
// held to the same checks if present. The new session folder must not
// exist already.
func NewSessionFolder(work string) (SessionFolder, error) {
	id, err := newSessionID()
	if err != nil {
		return SessionFolder{}, err
	}
	s := SessionFolder{Work: work, ID: id}
	sessions, err := openSessions(work, true)
	if err != nil {
		return SessionFolder{}, err
	}
	defer syscall.Close(sessions)
	if err := syscall.Mkdirat(sessions, id, sessionFolderMode); err != nil {
		return SessionFolder{}, fmt.Errorf("create session folder: %w", err)
	}
	dir, err := openPrivateDir(sessions, id)
	if err != nil {
		return SessionFolder{}, fmt.Errorf("session folder: %w", err)
	}
	defer syscall.Close(dir)
	for _, name := range []string{sessionChanges, sessionOverlay} {
		if err := syscall.Mkdirat(dir, name, sessionFolderMode); err != nil {
			return SessionFolder{}, fmt.Errorf("create session %s folder: %w", name, err)
		}
		fd, err := openPrivateDir(dir, name)
		if err != nil {
			return SessionFolder{}, fmt.Errorf("session %s folder: %w", name, err)
		}
		syscall.Close(fd)
	}
	return s, nil
}

// SessionLock is a held lock on a session folder. While it is held,
// RemoveSessionFolder refuses the folder.
type SessionLock struct{ fd int }

// Lock takes the session folder's lock without waiting. It returns
// ErrSessionInUse if another holder has it.
func (s SessionFolder) Lock() (*SessionLock, error) {
	dir, err := s.open()
	if err != nil {
		return nil, err
	}
	if err := flockNB(dir); err != nil {
		syscall.Close(dir)
		return nil, err
	}
	return &SessionLock{fd: dir}, nil
}

// Release drops the lock. It is safe to call more than once.
func (l *SessionLock) Release() error {
	if l == nil || l.fd < 0 {
		return nil
	}
	err := syscall.Close(l.fd)
	l.fd = -1
	return err
}

// RemoveSessionFolder deletes a session folder and everything in it. It
// takes the folder's lock first and returns ErrSessionInUse if a session
// holds it. Symlinks are removed, never followed; folders the owner
// cannot read or write (including the kernel's mode-000 overlay folder)
// are made 0700 before their contents are removed. A missing folder is
// not an error.
func RemoveSessionFolder(s SessionFolder) error {
	if !sessionIDPattern.MatchString(s.ID) {
		return fmt.Errorf("bad session id %q", s.ID)
	}
	sessions, err := openSessions(s.Work, false)
	if errors.Is(err, syscall.ENOENT) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.Close(sessions)
	dir, err := openPrivateDir(sessions, s.ID)
	if errors.Is(err, syscall.ENOENT) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("session folder: %w", err)
	}
	if err := flockNB(dir); err != nil {
		syscall.Close(dir)
		return err
	}
	// The lock stays held on dir while its contents go; the folder itself
	// is removed last.
	err = removeContents(dir, 0)
	syscall.Close(dir)
	if err != nil {
		return fmt.Errorf("remove session folder: %w", err)
	}
	if err := unlinkat(sessions, s.ID, atRemoveDir); err != nil {
		return fmt.Errorf("remove session folder: %w", err)
	}
	return nil
}

func (s SessionFolder) open() (int, error) {
	if !sessionIDPattern.MatchString(s.ID) {
		return -1, fmt.Errorf("bad session id %q", s.ID)
	}
	sessions, err := openSessions(s.Work, false)
	if err != nil {
		return -1, err
	}
	defer syscall.Close(sessions)
	dir, err := openPrivateDir(sessions, s.ID)
	if err != nil {
		return -1, fmt.Errorf("session folder: %w", err)
	}
	return dir, nil
}

func newSessionID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b[:])
	if !sessionIDPattern.MatchString(id) {
		return "", fmt.Errorf("bad session id %q", id)
	}
	return id, nil
}

// openSessions opens <work>/sessions, creating it first if create is set.
func openSessions(work string, create bool) (int, error) {
	if !filepath.IsAbs(work) || filepath.Clean(work) != work {
		return -1, fmt.Errorf("work folder must be an absolute clean path: %q", work)
	}
	w, err := syscall.Open(work, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("open work folder: %w", err)
	}
	defer syscall.Close(w)
	if err := requirePrivateOwned(w); err != nil {
		return -1, fmt.Errorf("work folder: %w", err)
	}
	if create {
		if err := syscall.Mkdirat(w, sessionsDir, sessionFolderMode); err != nil && !errors.Is(err, syscall.EEXIST) {
			return -1, fmt.Errorf("create sessions folder: %w", err)
		}
	}
	fd, err := openPrivateDir(w, sessionsDir)
	if err != nil {
		return -1, fmt.Errorf("sessions folder: %w", err)
	}
	return fd, nil
}

// openPrivateDir opens name in dir as a directory without following a
// symlink and requires it to be owned by the current user and private.
func openPrivateDir(dir int, name string) (int, error) {
	fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	if err := requirePrivateOwned(fd); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	return fd, nil
}

func requirePrivateOwned(fd int) error {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return errors.New("not a directory")
	}
	if int(st.Uid) != os.Getuid() {
		return errors.New("not owned by the current user")
	}
	if st.Mode&0o077 != 0 {
		return errors.New("not private (mode must allow only the owner)")
	}
	return nil
}

func flockNB(fd int) error {
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return ErrSessionInUse
		}
		return fmt.Errorf("lock session folder: %w", err)
	}
	return nil
}

// removeContents empties the directory open at dir. Each entry is opened
// with O_PATH|O_NOFOLLOW and checked by descriptor: anything that is not
// a directory (files, symlinks, whiteouts, fifos) is unlinked; a directory
// owned by the current user is made 0700 through its descriptor if needed,
// emptied, then removed. A directory owned by anyone else is refused.
func removeContents(dir, depth int) error {
	if depth > maxRemoveDepth {
		return errors.New("folders nested too deeply")
	}
	names, err := readDirNames(dir)
	if err != nil {
		return err
	}
	for _, name := range names {
		p, err := syscall.Openat(dir, name, sessionOPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if errors.Is(err, syscall.ENOENT) {
			continue
		}
		if err != nil {
			return fmt.Errorf("open %q: %w", name, err)
		}
		var st syscall.Stat_t
		if err := syscall.Fstat(p, &st); err != nil {
			syscall.Close(p)
			return fmt.Errorf("inspect %q: %w", name, err)
		}
		if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
			syscall.Close(p)
			if err := unlinkat(dir, name, 0); err != nil && !errors.Is(err, syscall.ENOENT) {
				return fmt.Errorf("remove %q: %w", name, err)
			}
			continue
		}
		if int(st.Uid) != os.Getuid() {
			syscall.Close(p)
			return fmt.Errorf("folder %q is not owned by the current user", name)
		}
		if st.Mode&0o700 != 0o700 {
			// fchmod does not work on O_PATH descriptors; the /proc link
			// names exactly the object opened above.
			if err := syscall.Chmod("/proc/self/fd/"+strconv.Itoa(p), 0o700); err != nil {
				syscall.Close(p)
				return fmt.Errorf("restore permissions on %q: %w", name, err)
			}
		}
		child, err := syscall.Openat(p, ".", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
		syscall.Close(p)
		if err != nil {
			return fmt.Errorf("open folder %q: %w", name, err)
		}
		err = removeContents(child, depth+1)
		syscall.Close(child)
		if err != nil {
			return fmt.Errorf("%s/%w", name, err)
		}
		if err := unlinkat(dir, name, atRemoveDir); err != nil && !errors.Is(err, syscall.ENOENT) {
			return fmt.Errorf("remove folder %q: %w", name, err)
		}
	}
	return nil
}

// readDirNames lists dir without consuming the caller's descriptor.
func readDirNames(dir int) ([]string, error) {
	dup, err := syscall.Openat(dir, ".", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("list folder: %w", err)
	}
	f := os.NewFile(uintptr(dup), "session-folder")
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, fmt.Errorf("list folder: %w", err)
	}
	return names, nil
}

func unlinkat(dir int, name string, flags int) error {
	p, err := syscall.BytePtrFromString(name)
	if err != nil {
		return err
	}
	_, _, e := syscall.Syscall(syscall.SYS_UNLINKAT, uintptr(dir), uintptr(unsafe.Pointer(p)), uintptr(flags))
	if e != 0 {
		return e
	}
	return nil
}

// ListSessionFolders returns the session folders under work, by name. It
// only reads: nothing is locked, changed or removed. A work folder with no
// sessions folder yet has none. Entries that are not session folders are
// skipped.
func ListSessionFolders(work string) ([]SessionFolder, error) {
	sessions, err := openSessions(work, false)
	if errors.Is(err, syscall.ENOENT) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(sessions), sessionsDir)
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, fmt.Errorf("list session folders: %w", err)
	}
	slices.Sort(names)
	var out []SessionFolder
	for _, name := range names {
		if sessionIDPattern.MatchString(name) {
			out = append(out, SessionFolder{Work: work, ID: name})
		}
	}
	return out, nil
}
