package staging

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
)

// ApplyOperation is the approval operation for writing a submission into
// plain-file originals. Git projects never use it: their results go through
// the Repository Manager as a task-branch commit (owner decision c).
const ApplyOperation = "apply-plain-files"

// Apply outcomes, as recorded in the journal.
const (
	OutcomeApplied  = "applied"  // every change was written
	OutcomeStale    = "stale"    // the originals moved on; nothing written
	OutcomeTampered = "tampered" // the changes folder changed; nothing written
	OutcomeFailed   = "failed"   // an error before the first write; nothing written
	OutcomePartial  = "partial"  // a write failed after some changes were written
)

var (
	// ErrGitProject means the target is a Git project or a change touches
	// .git; such results are applied by the Repository Manager instead.
	ErrGitProject = errors.New("Git projects are applied through the Repository Manager")
	// ErrStale means the originals no longer match the submission's base.
	ErrStale = errors.New("originals changed since the submission was read")
	// ErrIncomplete means an earlier apply of this revision started and never
	// recorded an outcome (for example the process died). Nothing is retried
	// automatically; the owner must inspect the originals.
	ErrIncomplete = errors.New("an earlier apply of this revision did not finish")
	// ErrPartial means the apply stopped after writing some changes.
	ErrPartial = errors.New("apply stopped part-way")
	// ErrApplyFailed means the apply failed before writing anything.
	ErrApplyFailed = errors.New("apply failed before writing")
)

// ApplyRequest is one whole-submission apply (owner decision b): every change
// in the submission, or nothing if a check fails before the first write.
type ApplyRequest struct {
	Submission Submission
	Approval   Approval
	// Target is the project-scoped identifier the approval names.
	Target string
	// Upper is the session's changes folder; Originals is the folder the
	// session saw as its lower layer and that the changes are written to.
	Upper, Originals string
	Limits           Limits
	Now              time.Time
}

// ApplyResult is the recorded outcome of an apply. Replayed is set when the
// result comes from the journal rather than from this call.
type ApplyResult struct {
	Outcome  string   `json:"outcome"`
	Applied  int      `json:"applied"`
	Total    int      `json:"total"`
	Stale    []string `json:"stale,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Replayed bool     `json:"-"`
}

// Apply writes an approved submission into plain-file originals.
//
// Before the journal is touched it validates the submission, refuses any
// change under .git and any Originals folder that has a .git entry, and
// checks the approval. It then claims the revision in the journal, so a
// revision is applied at most once and a repeat returns the recorded result.
// Immediately before writing it re-reads the changes folder (VerifyContent)
// and the originals (CheckBase). Writes never follow symlinks in Originals;
// new file content is copied to a temporary file in the target folder,
// checked against the recorded SHA-256 and renamed into place.
//
// The apply is not atomic across files: a failure part-way is recorded as
// OutcomePartial, and a crash leaves the record pending (ErrIncomplete).
func Apply(j *journal.Journal, req ApplyRequest) (ApplyResult, error) {
	r := &reader{upper: req.Upper, lower: req.Originals, limits: req.Limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return applyWith(j, req, r)
}

func applyWith(j *journal.Journal, req ApplyRequest, r *reader) (ApplyResult, error) {
	s := req.Submission
	if err := s.Validate(); err != nil {
		return ApplyResult{}, err
	}
	if !filepath.IsAbs(req.Originals) || filepath.Clean(req.Originals) != req.Originals {
		return ApplyResult{}, fmt.Errorf("originals path must be absolute and clean")
	}
	for _, c := range s.Changes {
		if touchesGit(c.Path) {
			return ApplyResult{}, fmt.Errorf("%w: change to %s", ErrGitProject, c.Path)
		}
	}
	if err := refuseGitFolder(req.Originals); err != nil {
		return ApplyResult{}, err
	}
	if err := CheckApproval(s, req.Approval, ApplyOperation, req.Target, req.Now); err != nil {
		return ApplyResult{}, err
	}

	key, digest, err := applyKey(s, req.Target)
	if err != nil {
		return ApplyResult{}, err
	}
	rec, fresh, err := j.Begin(key, digest)
	if err != nil {
		return ApplyResult{}, err
	}
	if !fresh {
		if rec.State != "completed" {
			return ApplyResult{}, ErrIncomplete
		}
		var res ApplyResult
		if err := json.Unmarshal(rec.Result, &res); err != nil {
			return ApplyResult{}, fmt.Errorf("journal result: %w", err)
		}
		res.Replayed = true
		return res, outcomeErr(res)
	}

	res := ApplyResult{Total: len(s.Changes)}
	res = applyChecked(req, r, res)
	data, err := json.Marshal(res)
	if err != nil {
		return res, err
	}
	if _, err := j.Complete(key, data); err != nil {
		return res, fmt.Errorf("recording apply outcome %q: %w", res.Outcome, err)
	}
	return res, outcomeErr(res)
}

// applyChecked runs the content and base checks and, if they pass, writes.
func applyChecked(req ApplyRequest, r *reader, res ApplyResult) ApplyResult {
	if err := verifyWith(r, req.Submission); err != nil {
		res.Outcome, res.Reason = OutcomeFailed, err.Error()
		if errors.Is(err, ErrTampered) {
			res.Outcome = OutcomeTampered
		}
		return res
	}
	stale, err := CheckBase(req.Originals, req.Submission.Base)
	if err != nil {
		res.Outcome, res.Reason = OutcomeFailed, err.Error()
		return res
	}
	if len(stale) > 0 {
		res.Outcome, res.Stale = OutcomeStale, stale
		return res
	}
	n, err := writeChanges(req.Upper, req.Originals, req.Submission.Changes)
	res.Applied = n
	switch {
	case err == nil:
		res.Outcome = OutcomeApplied
	case n == 0:
		res.Outcome, res.Reason = OutcomeFailed, err.Error()
	default:
		res.Outcome, res.Reason = OutcomePartial, err.Error()
	}
	return res
}

func outcomeErr(res ApplyResult) error {
	switch res.Outcome {
	case OutcomeApplied:
		return nil
	case OutcomeStale:
		return fmt.Errorf("%w: %s", ErrStale, strings.Join(res.Stale, ", "))
	case OutcomeTampered:
		return fmt.Errorf("%w: %s", ErrTampered, res.Reason)
	case OutcomePartial:
		return fmt.Errorf("%w: %d of %d changes written: %s", ErrPartial, res.Applied, res.Total, res.Reason)
	default:
		return fmt.Errorf("%w: %s", ErrApplyFailed, res.Reason)
	}
}

// applyKey names the journal record for one submission revision. The request
// digest binds the submission content, operation and target, so the same
// revision can never be applied twice, nor to a second target.
func applyKey(s Submission, target string) (string, string, error) {
	d, err := s.Digest()
	if err != nil {
		return "", "", err
	}
	req, err := json.Marshal(struct {
		Submission string `json:"submission"`
		Operation  string `json:"operation"`
		Target     string `json:"target"`
	}{d, ApplyOperation, target})
	if err != nil {
		return "", "", err
	}
	return "staging-apply/" + s.ID + "/" + strconv.Itoa(s.Revision), journal.Digest(req), nil
}

// touchesGit reports whether any component of p is .git, ignoring case so a
// case-insensitive filesystem cannot be used to reach the repository.
func touchesGit(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if strings.EqualFold(part, ".git") {
			return true
		}
	}
	return false
}

func refuseGitFolder(originals string) error {
	entries, err := os.ReadDir(originals)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), ".git") {
			return fmt.Errorf("%w: originals contain %s", ErrGitProject, e.Name())
		}
	}
	return nil
}

// writeChanges applies changes in manifest order and returns how many were
// written. Parents sort before children and a type change lists its deletion
// first, so each change finds its parent folder in place. Directory modes are
// set last, deepest first, so a read-only folder does not block its children.
func writeChanges(upper, originals string, changes []Change) (int, error) {
	root, err := syscall.Open(originals, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return 0, fmt.Errorf("open originals: %w", err)
	}
	defer syscall.Close(root)

	type dirMode struct {
		path string
		mode uint32
	}
	var modes []dirMode
	for i, c := range changes {
		var err error
		switch {
		case c.Kind == Deleted:
			err = deleteEntry(root, c)
		case c.Type == File:
			err = writeFile(root, upper, c)
		case c.Type == Symlink:
			err = writeSymlink(root, c)
		case c.Type == Dir:
			err = writeDir(root, c)
			modes = append(modes, dirMode{c.Path, c.Mode})
		default:
			err = fmt.Errorf("unknown change type %q", c.Type)
		}
		if err != nil {
			return i, fmt.Errorf("%s %s: %w", c.Kind, c.Path, err)
		}
	}
	sort.SliceStable(modes, func(i, j int) bool {
		return strings.Count(modes[i].path, "/") > strings.Count(modes[j].path, "/")
	})
	for _, m := range modes {
		if err := withEntry(root, m.path, func(dir int, name string) error {
			fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
			if err != nil {
				return err
			}
			defer syscall.Close(fd)
			return syscall.Fchmod(fd, m.mode)
		}); err != nil {
			// Every entry is written; only a directory mode is missing, so
			// the outcome is still partial.
			return len(changes), fmt.Errorf("mode of %s: %w", m.path, err)
		}
	}
	return len(changes), nil
}

// withEntry opens the parent folder of rel under root without following
// symlinks and calls fn with that folder and the final name.
func withEntry(root int, rel string, fn func(dir int, name string) error) error {
	parts := strings.Split(rel, "/")
	dir, err := syscall.Dup(root)
	if err != nil {
		return err
	}
	for _, p := range parts[:len(parts)-1] {
		next, err := syscall.Openat(dir, p, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(dir)
		if err != nil {
			return fmt.Errorf("parent folder %s: %w", p, err)
		}
		dir = next
	}
	defer syscall.Close(dir)
	if err := fn(dir, parts[len(parts)-1]); err != nil {
		return err
	}
	return syscall.Fsync(dir)
}

// entryTypeAt reports the type of name in dir without following it.
func entryTypeAt(dir int, name string) (EntryType, error) {
	fd, err := syscall.Openat(dir, name, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", err
	}
	defer syscall.Close(fd)
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return "", err
	}
	switch st.Mode & syscall.S_IFMT {
	case syscall.S_IFREG:
		return File, nil
	case syscall.S_IFDIR:
		return Dir, nil
	case syscall.S_IFLNK:
		return Symlink, nil
	}
	return "", fmt.Errorf("unsupported file type %#o", st.Mode&syscall.S_IFMT)
}

func deleteEntry(root int, c Change) error {
	return withEntry(root, c.Path, func(dir int, name string) error {
		typ, err := entryTypeAt(dir, name)
		if err != nil {
			return err
		}
		if typ != c.Type {
			return fmt.Errorf("found a %s, expected a %s", typ, c.Type)
		}
		if typ == Dir {
			return removeTree(dir, name)
		}
		return unlinkat(dir, name, 0)
	})
}

// removeTree deletes the folder name in dir and everything below it without
// following symlinks. A read-only folder is made writable first, since it is
// being deleted anyway.
func removeTree(dir int, name string) error {
	fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	if err := syscall.Fchmod(fd, 0o700); err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Type()&fs.ModeType == fs.ModeDir {
			err = removeTree(fd, e.Name())
		} else {
			err = unlinkat(fd, e.Name(), 0)
		}
		if err != nil {
			return fmt.Errorf("%s/%s: %w", name, e.Name(), err)
		}
	}
	return unlinkat(dir, name, atRemoveDir)
}

func writeDir(root int, c Change) error {
	return withEntry(root, c.Path, func(dir int, name string) error {
		if c.Kind == Added {
			// 0700 until the end, so children can be written whatever the
			// final mode is.
			return syscall.Mkdirat(dir, name, 0o700)
		}
		typ, err := entryTypeAt(dir, name)
		if err != nil {
			return err
		}
		if typ != Dir {
			return fmt.Errorf("found a %s, expected a dir", typ)
		}
		return nil
	})
}

func writeSymlink(root int, c Change) error {
	return withEntry(root, c.Path, func(dir int, name string) error {
		if err := expectAbsentOr(dir, name, c); err != nil {
			return err
		}
		tmp, err := tempName(name)
		if err != nil {
			return err
		}
		if err := symlinkat(c.LinkTarget, dir, tmp); err != nil {
			return err
		}
		if err := syscall.Renameat(dir, tmp, dir, name); err != nil {
			_ = unlinkat(dir, tmp, 0)
			return err
		}
		return nil
	})
}

func writeFile(root int, upper string, c Change) error {
	src, err := openUpperFile(upper, c.Path)
	if err != nil {
		return err
	}
	defer src.Close()
	return withEntry(root, c.Path, func(dir int, name string) error {
		if err := expectAbsentOr(dir, name, c); err != nil {
			return err
		}
		tmp, err := tempName(name)
		if err != nil {
			return err
		}
		fd, err := syscall.Openat(dir, tmp, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
		if err != nil {
			return err
		}
		dst := os.NewFile(uintptr(fd), tmp)
		keep := false
		defer func() {
			dst.Close()
			if !keep {
				_ = unlinkat(dir, tmp, 0)
			}
		}()
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, c.Size+1))
		if err != nil {
			return err
		}
		if n != c.Size || hex.EncodeToString(h.Sum(nil)) != c.SHA256 {
			return fmt.Errorf("%w: %s content differs from the submission", ErrTampered, c.Path)
		}
		if err := dst.Chmod(fs.FileMode(c.Mode)); err != nil {
			return err
		}
		if err := dst.Sync(); err != nil {
			return err
		}
		if err := syscall.Renameat(dir, tmp, dir, name); err != nil {
			return err
		}
		keep = true
		return nil
	})
}

// openUpperFile opens a regular file in the changes folder without following
// symlinks anywhere in its path.
func openUpperFile(upper, rel string) (*os.File, error) {
	fi, err := lstatIn(upper, rel)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s is no longer a regular file", ErrTampered, rel)
	}
	f, err := os.OpenFile(filepath.Join(upper, filepath.FromSlash(rel)), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err != nil || !os.SameFile(st, fi) {
		f.Close()
		return nil, fmt.Errorf("%w: %s changed while it was opened", ErrTampered, rel)
	}
	return f, nil
}

// expectAbsentOr checks that an added entry does not exist yet and that a
// modified entry is still of the recorded type.
func expectAbsentOr(dir int, name string, c Change) error {
	typ, err := entryTypeAt(dir, name)
	if c.Kind == Added {
		if err == nil {
			return fmt.Errorf("a %s already exists", typ)
		}
		if errors.Is(err, syscall.ENOENT) {
			return nil
		}
		return err
	}
	if err != nil {
		return err
	}
	if typ != c.Type {
		return fmt.Errorf("found a %s, expected a %s", typ, c.Type)
	}
	return nil
}

func tempName(name string) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	// Keep within NAME_MAX whatever the final name's length.
	if len(name) > 200 {
		name = name[:200]
	}
	return ".sb-apply-" + hex.EncodeToString(b[:]) + "-" + name, nil
}

const (
	atRemoveDir = 0x200
	oPath       = 0x200000 // O_PATH on amd64 and arm64
)

func unlinkat(dir int, name string, flags int) error {
	p, err := syscall.BytePtrFromString(name)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_UNLINKAT, uintptr(dir), uintptr(unsafe.Pointer(p)), uintptr(flags))
	if errno != 0 {
		return errno
	}
	return nil
}

func symlinkat(target string, dir int, name string) error {
	t, err := syscall.BytePtrFromString(target)
	if err != nil {
		return err
	}
	p, err := syscall.BytePtrFromString(name)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_SYMLINKAT, uintptr(unsafe.Pointer(t)), uintptr(dir), uintptr(unsafe.Pointer(p)))
	if errno != 0 {
		return errno
	}
	return nil
}
