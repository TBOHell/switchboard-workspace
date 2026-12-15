package staging

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"syscall"
)

// BaseEntry records the state of one original that a change touches. The
// entries come from the launch base (see LaunchBase), taken before the
// session started, so a change is never applied to originals that moved on
// since the agent saw them (staging-review-contract: stale base).
type BaseEntry struct {
	Path        string    `json:"path"`
	Present     bool      `json:"present"`
	Type        EntryType `json:"type,omitempty"`
	Mode        uint32    `json:"mode,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
}

// budget bounds how much of the originals one fingerprint may read. A tree
// that outgrows the budget cannot match the base it is compared with.
type budget struct {
	entries int
	bytes   int64
}

var errOverBudget = errors.New("originals are larger than the snapshot allows")

func (b *budget) take(entries int, bytes int64) error {
	b.entries -= entries
	b.bytes -= bytes
	if b.entries < 0 || b.bytes < 0 {
		return errOverBudget
	}
	return nil
}

// entryAt fingerprints name in dir through file descriptors only: it never
// follows a symlink and re-checks that each file it opens is the entry it
// examined. An absent entry returns Present false. Special files are
// refused (ErrRefused). If emit is set, every entry below a folder is passed
// to it with its path under rel.
//
// The fingerprint is a content digest: file bytes, symlink target, or for a
// folder the sorted names, types, permissions and fingerprints of its
// children, so a folder's fingerprint covers its whole tree.
func entryAt(dir int, name, rel string, b *budget, emit func(BaseEntry)) (BaseEntry, error) {
	e := BaseEntry{Path: rel}
	fd, err := syscall.Openat(dir, name, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return e, nil
	}
	if err != nil {
		return e, err
	}
	defer syscall.Close(fd)
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return e, err
	}
	e.Present, e.Mode = true, uint32(st.Mode&0o777)
	switch st.Mode & syscall.S_IFMT {
	case syscall.S_IFREG:
		e.Type = File
		if err := b.take(1, st.Size); err != nil {
			return e, err
		}
		sum, err := digestAt(dir, name, &st)
		if err != nil {
			return e, err
		}
		e.Fingerprint = sum
	case syscall.S_IFLNK:
		e.Type = Symlink
		if err := b.take(1, 0); err != nil {
			return e, err
		}
		target, err := readlinkFd(fd)
		if err != nil {
			return e, err
		}
		h := sha256.Sum256([]byte("link\x00" + target))
		e.Fingerprint = hex.EncodeToString(h[:])
	case syscall.S_IFDIR:
		e.Type = Dir
		if err := b.take(1, 0); err != nil {
			return e, err
		}
		fp, err := dirFingerprint(dir, name, rel, &st, b, emit)
		if err != nil {
			return e, err
		}
		e.Fingerprint = fp
	default:
		return e, refuse("%s: special file (mode %#o)", rel, st.Mode&syscall.S_IFMT)
	}
	return e, nil
}

// sameInode reports whether fd is the file that st describes.
func sameInode(fd int, st *syscall.Stat_t) (bool, error) {
	var got syscall.Stat_t
	if err := syscall.Fstat(fd, &got); err != nil {
		return false, err
	}
	return got.Dev == st.Dev && got.Ino == st.Ino, nil
}

var errSwapped = errors.New("entry was replaced while it was read")

func digestAt(dir int, name string, st *syscall.Stat_t) (string, error) {
	fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	if same, err := sameInode(fd, st); err != nil {
		return "", err
	} else if !same {
		return "", errSwapped
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func dirFingerprint(dir int, name, rel string, st *syscall.Stat_t, b *budget, emit func(BaseEntry)) (string, error) {
	fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	if same, err := sameInode(fd, st); err != nil {
		return "", err
	} else if !same {
		return "", errSwapped
	}
	names, err := f.Readdirnames(-1)
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	h := sha256.New()
	h.Write([]byte("dir\x00"))
	for _, n := range names {
		if err := checkName(n); err != nil {
			return "", refuse("%s/%s: %v", rel, n, err)
		}
		childRel := n
		if rel != "" {
			childRel = rel + "/" + n
		}
		c, err := entryAt(fd, n, childRel, b, emit)
		if err != nil {
			return "", err
		}
		if !c.Present {
			return "", errSwapped // removed while the folder was read
		}
		if emit != nil {
			emit(c)
		}
		fmt.Fprintf(h, "%s\x00%s\x00%o\x00%s\x00", n, c.Type, c.Mode, c.Fingerprint)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// currentEntry fingerprints rel under root as it is now. A path whose
// parents are gone, or that changed while it was read, or that has outgrown
// the budget is reported as changed (ok false) rather than as an error.
func currentEntry(root int, rel string, b budget) (BaseEntry, bool, error) {
	dir, name, err := openParent(root, rel)
	if errors.Is(err, errGone) {
		return BaseEntry{Path: rel}, true, nil // absent
	}
	if err != nil {
		return BaseEntry{}, false, err
	}
	defer syscall.Close(dir)
	e, err := entryAt(dir, name, rel, &b, nil)
	switch {
	case err == nil:
		return e, true, nil
	case errors.Is(err, ErrRefused), errors.Is(err, errOverBudget), errors.Is(err, errSwapped), goneErr(err):
		return BaseEntry{}, false, nil
	}
	return BaseEntry{}, false, err
}

// checkBaseAt returns the paths whose originals under root no longer match
// base. An empty result means the base is current.
func checkBaseAt(root int, base []BaseEntry, b budget) ([]string, error) {
	var stale []string
	for _, want := range base {
		got, ok, err := currentEntry(root, want.Path, b)
		if err != nil {
			return nil, err
		}
		if !ok || got != want {
			stale = append(stale, want.Path)
		}
	}
	return stale, nil
}
