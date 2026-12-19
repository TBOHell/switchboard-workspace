// Package staging turns a finished sandbox session's copy-on-write changes
// folder into a change manifest that review and apply can work from.
//
// A disk-backed session mounts the originals read-only as the overlay's lower
// layer and records every change in an upper ("changes") folder. ReadChanges
// compares that folder with the originals and lists what was added, modified
// or deleted, with content digests. It never writes to either folder.
//
// ReadChanges must only run after the session has exited: the changes folder
// is assumed not to change while it is being read.
//
// Host-observed encoding (evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt):
//   - a deletion is a 0:0 character device;
//   - a replaced directory carries user.overlay.opaque=y (user-namespace
//     overlays use user.overlay.*, not trusted.overlay.*);
//   - renames appear as a deletion plus an addition;
//   - a directory in the changes folder may only be a path to changed
//     children or carry a metadata change, so it is not by itself a change.
package staging

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

// Kind says what happened to a path.
type Kind string

const (
	Added    Kind = "added"
	Modified Kind = "modified"
	Deleted  Kind = "deleted"
)

// EntryType is the type of the entry a change describes. For a deletion it is
// the type of the original that was removed.
type EntryType string

const (
	File    EntryType = "file"
	Dir     EntryType = "dir"
	Symlink EntryType = "symlink"
)

// Change is one entry of a change manifest. Paths are slash-separated and
// relative to the work folder root.
type Change struct {
	Path       string    `json:"path"`
	Kind       Kind      `json:"kind"`
	Type       EntryType `json:"type"`
	Mode       uint32    `json:"mode,omitempty"`
	Size       int64     `json:"size,omitempty"`
	SHA256     string    `json:"sha256,omitempty"`
	LinkTarget string    `json:"link_target,omitempty"`
}

// Limits bound what a single changes folder may contain. Zero means no limit.
type Limits struct {
	MaxEntries    int
	MaxFileBytes  int64
	MaxTotalBytes int64
}

// Manifest is the ordered list of changes plus totals.
type Manifest struct {
	Changes    []Change `json:"changes"`
	TotalBytes int64    `json:"total_bytes"`
}

// ErrRefused wraps every refusal caused by the content of the changes folder,
// as opposed to I/O failures.
var ErrRefused = errors.New("changes folder refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRefused, fmt.Sprintf(format, args...))
}

// overlay xattrs. trusted.* is only readable with privilege; it is checked so
// a privileged overlay is read the same way, and ignored when unreadable.
var (
	opaqueAttrs   = []string{"user.overlay.opaque", "trusted.overlay.opaque"}
	redirectAttrs = []string{"user.overlay.redirect", "trusted.overlay.redirect"}
	metacopyAttrs = []string{"user.overlay.metacopy", "trusted.overlay.metacopy"}
)

// reader holds the overlay probes so tests can model encodings that an
// unprivileged test cannot create (a 0:0 character device needs mknod).
type reader struct {
	authorizeFile func(string) error
	upper, lower  string
	limits        Limits
	isWhiteout    func(full string, fi fs.FileInfo) bool
	hasAttr       func(full string, names []string, want string) (bool, error)
	manifest      Manifest
	entries       int
}

// ReadChanges reads the overlay changes folder upper against the originals in
// lower and returns the manifest. Both must be existing directories.
func ReadChanges(upper, lower string, limits Limits) (Manifest, error) {
	r := &reader{upper: upper, lower: lower, limits: limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return r.read()
}

func (r *reader) read() (Manifest, error) {
	for _, root := range []string{r.upper, r.lower} {
		fi, err := os.Lstat(root)
		if err != nil {
			return Manifest{}, err
		}
		if !fi.IsDir() {
			return Manifest{}, fmt.Errorf("%s is not a directory", root)
		}
	}
	if err := r.walkDir(""); err != nil {
		return Manifest{}, err
	}
	sortChanges(r.manifest.Changes)
	if r.manifest.Changes == nil {
		r.manifest.Changes = []Change{}
	}
	return r.manifest, nil
}

// walkDir visits one directory of the changes folder. rel is "" for the root.
func (r *reader) walkDir(rel string) error {
	full := filepath.Join(r.upper, filepath.FromSlash(rel))
	if err := r.refuseAttrs(full, rel, redirectAttrs, ""); err != nil {
		return err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return err
	}
	present := make(map[string]bool, len(entries))
	for _, e := range entries {
		name := e.Name()
		if err := checkName(name); err != nil {
			return refuse("%s: %v", path.Join(rel, name), err)
		}
		present[name] = true
		if err := r.visit(path.Join(rel, name)); err != nil {
			return err
		}
	}
	if rel == "" {
		return nil
	}
	opaque, err := r.hasAttr(full, opaqueAttrs, "y")
	if err != nil {
		return err
	}
	if opaque && r.authorizeFile != nil {
		return refuse("opaque directory in shared review")
	}
	if opaque {
		// The original directory's contents are hidden; everything there that
		// the changes folder does not replace was deleted.
		return r.deleteHidden(rel, present)
	}
	return nil
}

func (r *reader) visit(rel string) error {
	r.entries++
	if r.limits.MaxEntries > 0 && r.entries > r.limits.MaxEntries {
		return refuse("more than %d entries", r.limits.MaxEntries)
	}
	full := filepath.Join(r.upper, filepath.FromSlash(rel))
	fi, err := os.Lstat(full)
	if err != nil {
		return err
	}
	if r.authorizeFile != nil && !fi.IsDir() {
		if !fi.Mode().IsRegular() {
			return refuse("shared review needs a regular file")
		}
		if err := r.authorizeFile(rel); err != nil {
			return err
		}
	}
	orig, origErr := lstatIn(r.lower, rel)
	if origErr != nil && !errors.Is(origErr, fs.ErrNotExist) {
		return origErr
	}
	hasOrig := origErr == nil
	if r.authorizeFile != nil && (!hasOrig || fi.IsDir() != orig.IsDir() || !fi.IsDir() && !orig.Mode().IsRegular()) {
		return refuse("shared review requires an existing file of the same type")
	}

	if r.isWhiteout(full, fi) {
		if !hasOrig {
			return nil // nothing to delete
		}
		return r.addDeletion(rel, orig)
	}

	typ, err := entryType(rel, fi)
	if err != nil {
		return err
	}
	if fi.Mode()&(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0 {
		return refuse("%s: setuid, setgid or sticky bit", rel)
	}

	var origType EntryType
	if hasOrig {
		origType, err = entryType(rel, orig)
		if err != nil {
			return refuse("original %v", err)
		}
		if origType != typ {
			// Type change: the original goes, the new entry is added.
			if err := r.addDeletion(rel, orig); err != nil {
				return err
			}
			hasOrig = false
		}
	}

	switch typ {
	case Dir:
		if !hasOrig {
			r.add(Change{Path: rel, Kind: Added, Type: Dir, Mode: uint32(fi.Mode().Perm())})
		} else if fi.Mode().Perm() != orig.Mode().Perm() {
			r.add(Change{Path: rel, Kind: Modified, Type: Dir, Mode: uint32(fi.Mode().Perm())})
		}
		return r.walkDir(rel)
	case Symlink:
		target, err := os.Readlink(full)
		if err != nil {
			return err
		}
		if err := checkLinkTarget(rel, target); err != nil {
			return err
		}
		if hasOrig {
			old, err := os.Readlink(filepath.Join(r.lower, filepath.FromSlash(rel)))
			if err != nil {
				return err
			}
			if old == target {
				return nil
			}
		}
		r.add(Change{Path: rel, Kind: kindFor(hasOrig), Type: Symlink, LinkTarget: target})
		return nil
	default: // File
		if err := r.refuseAttrs(full, rel, metacopyAttrs, ""); err != nil {
			return err
		}
		size := fi.Size()
		if r.limits.MaxFileBytes > 0 && size > r.limits.MaxFileBytes {
			return refuse("%s: %d bytes exceeds the per-file limit of %d", rel, size, r.limits.MaxFileBytes)
		}
		if r.limits.MaxTotalBytes > 0 && r.manifest.TotalBytes+size > r.limits.MaxTotalBytes {
			return refuse("changes exceed the total limit of %d bytes", r.limits.MaxTotalBytes)
		}
		sum, n, err := digestFile(full)
		if err != nil {
			return err
		}
		if n != size {
			return fmt.Errorf("%s changed while it was read", rel)
		}
		if hasOrig && fi.Mode().Perm() == orig.Mode().Perm() && orig.Size() == size {
			// Copied up for a metadata change only (for example a timestamp).
			old, _, err := digestFile(filepath.Join(r.lower, filepath.FromSlash(rel)))
			if err != nil {
				return err
			}
			if old == sum {
				return nil
			}
		}
		r.manifest.TotalBytes += size
		r.add(Change{Path: rel, Kind: kindFor(hasOrig), Type: File, Mode: uint32(fi.Mode().Perm()), Size: size, SHA256: sum})
		return nil
	}
}

// deleteHidden records deletions for original entries in an opaque directory
// that the changes folder does not provide.
func (r *reader) deleteHidden(rel string, present map[string]bool) error {
	orig := filepath.Join(r.lower, filepath.FromSlash(rel))
	fi, err := lstatIn(r.lower, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return nil // already recorded as a type change
	}
	entries, err := os.ReadDir(orig)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if present[e.Name()] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		if err := r.addDeletion(path.Join(rel, e.Name()), info); err != nil {
			return err
		}
	}
	return nil
}

func (r *reader) addDeletion(rel string, orig fs.FileInfo) error {
	typ, err := entryType(rel, orig)
	if err != nil {
		return refuse("original %v", err)
	}
	r.add(Change{Path: rel, Kind: Deleted, Type: typ})
	return nil
}

// lstatIn is os.Lstat of root/rel that never follows a symlink: if any
// parent of rel under root is not a real directory, rel does not exist there.
func lstatIn(root, rel string) (fs.FileInfo, error) {
	parts := strings.Split(rel, "/")
	cur := root
	for i, p := range parts {
		cur = filepath.Join(cur, p)
		fi, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, syscall.ENOTDIR) {
				return nil, fs.ErrNotExist
			}
			return nil, err
		}
		if i == len(parts)-1 {
			return fi, nil
		}
		if !fi.IsDir() {
			return nil, fs.ErrNotExist
		}
	}
	return nil, fs.ErrNotExist
}

// sortChanges orders changes by path. A type change lists one path twice;
// the deletion of the original always comes first so the order, and with it
// the submission digest, does not depend on the sort algorithm.
func sortChanges(cs []Change) {
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].Path != cs[j].Path {
			return cs[i].Path < cs[j].Path
		}
		return kindRank(cs[i].Kind) < kindRank(cs[j].Kind)
	})
}

func kindRank(k Kind) int {
	switch k {
	case Deleted:
		return 0
	case Modified:
		return 1
	default:
		return 2
	}
}

func (r *reader) add(c Change) { r.manifest.Changes = append(r.manifest.Changes, c) }

func (r *reader) refuseAttrs(full, rel string, names []string, want string) error {
	found, err := r.hasAttr(full, names, want)
	if err != nil {
		return err
	}
	if found {
		return refuse("%s: overlay %s is not supported", rel, strings.TrimPrefix(names[0], "user.overlay."))
	}
	return nil
}

func kindFor(hasOrig bool) Kind {
	if hasOrig {
		return Modified
	}
	return Added
}

func entryType(rel string, fi fs.FileInfo) (EntryType, error) {
	switch m := fi.Mode(); {
	case m.IsRegular():
		return File, nil
	case m.IsDir():
		return Dir, nil
	case m&fs.ModeSymlink != 0:
		return Symlink, nil
	default:
		return "", refuse("%s: special file (%s)", rel, m.Type())
	}
}

// checkName refuses names a reviewer could misread or a tool could
// misinterpret. ReadDir never returns "", "." or "..", and names cannot
// contain "/", so traversal is not possible through a name.
func checkName(name string) error {
	if !utf8.ValidString(name) {
		return errors.New("name is not valid UTF-8")
	}
	for _, c := range name {
		if unicode.IsControl(c) {
			return errors.New("name contains a control character")
		}
	}
	return nil
}

// checkLinkTarget refuses symlinks that point outside the work folder. Only
// relative targets that stay inside the root are allowed.
func checkLinkTarget(rel, target string) error {
	if target == "" || path.IsAbs(target) {
		return refuse("%s: symlink target must be relative", rel)
	}
	if err := checkName(target); err != nil {
		return refuse("%s: symlink target: %v", rel, err)
	}
	joined := path.Join(path.Dir(rel), target)
	if joined == ".." || strings.HasPrefix(joined, "../") {
		return refuse("%s: symlink target leaves the work folder", rel)
	}
	return nil
}

func digestFile(full string) (string, int64, error) {
	f, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// isDeviceWhiteout reports the classic overlay deletion marker: a character
// device with device number 0:0.
func isDeviceWhiteout(_ string, fi fs.FileInfo) bool {
	if fi.Mode()&fs.ModeCharDevice == 0 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Rdev == 0
}

// hasXattr reports whether any of names is set on full with value want ("" =
// any value). Missing or unreadable attributes count as not set.
func hasXattr(full string, names []string, want string) (bool, error) {
	buf := make([]byte, 256)
	for _, name := range names {
		n, err := syscall.Getxattr(full, name, buf)
		if err != nil {
			if errors.Is(err, syscall.ENODATA) || errors.Is(err, syscall.ENOTSUP) ||
				errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
				continue
			}
			if errors.Is(err, syscall.ERANGE) { // set, with a value longer than buf
				if want == "" {
					return true, nil
				}
				continue
			}
			return false, fmt.Errorf("read %s: %w", name, err)
		}
		if want == "" || string(buf[:n]) == want {
			return true, nil
		}
	}
	return false, nil
}
