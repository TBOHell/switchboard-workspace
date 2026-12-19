package staging

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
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
	OutcomePartial  = "partial"  // the apply stopped after writing some changes
)

var (
	// ErrGitProject means the target is a Git project or a change touches
	// .git; such results are applied by the Repository Manager instead.
	ErrGitProject = errors.New("Git projects are applied through the Repository Manager")
	// ErrStale means an original the submission touches is no longer as it
	// was when the session launched.
	ErrStale = errors.New("originals changed since the session launched")
	// ErrBusy means another Switchboard apply to the same originals folder is
	// running. Nothing was recorded; the same revision can be applied later.
	ErrBusy = errors.New("another apply to these originals is in progress")
	// ErrIncomplete means an earlier apply of this revision started and never
	// recorded an outcome (for example the process died). Nothing is retried
	// automatically; RecoverApply records what was written.
	ErrIncomplete = errors.New("an earlier apply of this revision did not finish; run recovery")
	// ErrPartial means the apply stopped after writing some changes.
	ErrPartial = errors.New("apply stopped part-way")
	// ErrApplyFailed means the apply failed before writing anything.
	ErrApplyFailed = errors.New("apply failed before writing")
)

// SharedWrite coordinates one modified shared file with its registry.
// Commit must authorize the reviewed scope and call write synchronously
// exactly once on success. The normal staging checks still protect the file.
type SharedWrite struct {
	Digest string
	Commit func(write func() error) error
}

// ApplyRequest is one whole-submission apply (owner decision b): every change
// in the submission, or as many as can be written before an original is
// found to have changed.
type ApplyRequest struct {
	Submission Submission
	Shared     *SharedWrite
	Approval   Approval
	// Target is the project-scoped identifier the approval names. It must
	// also be the target the launch base was recorded for.
	Target string
	// Launch is the session's launch base; its digest must be the one the
	// submission was sealed against.
	Launch LaunchBase
	// Upper is the session's changes folder; Originals is the folder the
	// session saw as its lower layer and that the changes are written to.
	Upper, Originals string
	// LockDir and EvidenceDir are Core-owned private folders: per-originals
	// apply locks, and per-apply step logs and copies of replaced originals.
	LockDir, EvidenceDir string
	Limits               Limits
	Now                  time.Time
}

// ApplyResult is the recorded outcome of an apply. Replayed is set when the
// result comes from the journal rather than from this call.
type ApplyResult struct {
	Outcome string `json:"outcome"`
	Applied int    `json:"applied"`
	Total   int    `json:"total"`
	// Stale lists originals found changed since launch.
	Stale []string `json:"stale,omitempty"`
	// Kept lists temporary entries left beside an original because both
	// versions had to be kept (never deleted automatically).
	Kept []string `json:"kept,omitempty"`
	// Evidence names the folder under EvidenceDir holding the step log and
	// the copies of replaced originals.
	Evidence  string `json:"evidence,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Recovered bool   `json:"recovered,omitempty"`
	Replayed  bool   `json:"-"`
}

// Test hooks. applyHook runs before each change is written; the skip knobs
// turn single protections off so tests can show each one is what prevents
// an overwrite (negative controls). testSkipWriteCheck turns off both
// write-time checks: the displaced-original check and the evidence backup
// comparison. All are nil/false outside tests.
var (
	applyHook          func(point, path string) error
	testSkipLock       bool
	testSkipBaseCheck  bool
	testSkipWriteCheck bool
)

// Apply writes an approved submission into plain-file originals.
//
// Before the journal is touched it validates the submission and its launch
// base, refuses any change under .git and any Originals folder that has a
// .git entry, checks the approval, checks that Originals is still the folder
// recorded at launch, and takes the apply lock for that folder (ErrBusy if
// another apply holds it). It then claims the revision in the journal, so a
// revision is applied at most once and a repeat returns the recorded result.
//
// Under the lock it re-reads the changes folder (VerifyContent) and checks
// every touched original against the launch base. Each write is then
// checked again at the moment it happens: new entries are renamed in with
// RENAME_NOREPLACE; an original being replaced is swapped out atomically
// (RENAME_EXCHANGE) and compared with the launch base, and if it changed it
// is swapped back; a deleted original is moved aside and compared the same
// way. A replaced or deleted original is copied into the evidence folder,
// and the copy verified, before it is removed. The first original found to
// have changed stops the apply.
//
// The lock is advisory: it orders Switchboard applies only. Another
// application writing the same files is detected by the per-write checks,
// not prevented; see staging-review-contract for the limits.
func Apply(j *journal.Journal, req ApplyRequest) (ApplyResult, error) {
	r := &reader{upper: req.Upper, lower: req.Originals, limits: req.Limits, isWhiteout: isDeviceWhiteout, hasAttr: hasXattr}
	return applyWith(j, req, r)
}

func applyWith(j *journal.Journal, req ApplyRequest, r *reader) (ApplyResult, error) {
	s := req.Submission
	if err := CheckApproval(s, req.Approval, ApplyOperation, req.Target, req.Now); err != nil {
		return ApplyResult{}, err
	}
	if err := checkRequest(req); err != nil {
		return ApplyResult{}, err
	}
	g, err := guard(req)
	if err != nil {
		return ApplyResult{}, err
	}
	defer g.close()

	key, digest, err := applyKey(s, req.Target)
	if err != nil {
		return ApplyResult{}, err
	}
	if req.Shared != nil {
		raw, err := hex.DecodeString(req.Shared.Digest)
		if err != nil || len(raw) != 32 || req.Shared.Commit == nil || len(s.Changes) != 1 || s.Changes[0].Kind != Modified || s.Changes[0].Type != File {
			return ApplyResult{}, ErrApproval
		}
		r.authorizeFile = func(path string) error {
			if path != s.Changes[0].Path {
				return ErrTampered
			}
			return nil
		}
		// An interrupted shared apply must never be completed by ordinary
		// file-only recovery without reconciling the registry.
		digest = journal.Digest([]byte(digest + "/shared/" + req.Shared.Digest))
	}
	rec, fresh, err := j.Begin(key, digest)
	if err != nil {
		return ApplyResult{}, err
	}
	if !fresh {
		return replay(rec)
	}

	res := ApplyResult{Total: len(s.Changes)}
	res = applyChecked(req, r, g, key, res)
	data, err := json.Marshal(res)
	if err != nil {
		return res, err
	}
	if _, err := j.Complete(key, data); err != nil {
		return res, fmt.Errorf("recording apply outcome %q: %w", res.Outcome, err)
	}
	return res, outcomeErr(res)
}

// RecordedApply returns the recorded outcome of applying revision of
// submission id, if an apply of it was ever begun. ok is false when none
// was. An apply that began and never recorded an outcome returns
// ErrIncomplete. Nothing is written.
func RecordedApply(j *journal.Journal, id string, revision int) (res ApplyResult, ok bool, err error) {
	rec, ok, err := j.Lookup(applyJournalKey(id, revision))
	if err != nil || !ok {
		return ApplyResult{}, ok, err
	}
	res, err = replay(rec)
	if errors.Is(err, ErrIncomplete) {
		return ApplyResult{}, true, err
	}
	if err != nil && res.Outcome == "" {
		return ApplyResult{}, true, err
	}
	return res, true, nil
}

func replay(rec journal.Record) (ApplyResult, error) {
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

// checkRequest validates a request without touching the filesystem: the
// submission, its launch base and their binding, and the .git refusal.
func checkRequest(req ApplyRequest) error {
	s, lb := req.Submission, req.Launch
	if err := s.Validate(); err != nil {
		return err
	}
	d, err := lb.Digest()
	if err != nil {
		return err
	}
	if d != s.LaunchBase {
		return invalid("launch base is not the one the submission was sealed against")
	}
	if lb.Session != s.Session || lb.Project != s.Project || lb.Task != s.Task || lb.Target != req.Target {
		return invalid("launch base belongs to another session, project, task or target")
	}
	base, stale := lb.baseFor(s.Changes)
	if len(stale) > 0 || !reflect.DeepEqual(base, s.Base) {
		return invalid("submission base does not match its launch base")
	}
	if !filepath.IsAbs(req.Originals) || filepath.Clean(req.Originals) != req.Originals {
		return errors.New("originals path must be absolute and clean")
	}
	for _, c := range s.Changes {
		if touchesGit(c.Path) {
			return fmt.Errorf("%w: change to %s", ErrGitProject, c.Path)
		}
	}
	return nil
}

// applyGuard holds the open originals folder, the Core-owned folders and the
// apply lock for the length of one apply or recovery.
type applyGuard struct {
	root, locks, evid, lock int
}

func (g *applyGuard) close() {
	for _, fd := range []int{g.lock, g.root, g.evid, g.locks} {
		if fd >= 0 {
			syscall.Close(fd)
		}
	}
}

// guard opens the Core-owned folders and the originals (which must be the
// folder recorded at launch and must not be a Git project) and takes the
// apply lock for that folder.
func guard(req ApplyRequest) (*applyGuard, error) {
	g := &applyGuard{root: -1, locks: -1, evid: -1, lock: -1}
	var err error
	if g.locks, err = openPrivateDir(req.LockDir, "lock"); err != nil {
		g.close()
		return nil, err
	}
	if g.evid, err = openPrivateDir(req.EvidenceDir, "evidence"); err != nil {
		g.close()
		return nil, err
	}
	if g.root, err = req.Launch.openLaunchRoot(req.Originals); err != nil {
		g.close()
		return nil, err
	}
	if err := refuseGitAt(g.root); err != nil {
		g.close()
		return nil, err
	}
	if g.lock, err = lockOriginals(g.locks, req.Launch); err != nil {
		g.close()
		return nil, err
	}
	return g, nil
}

// lockOriginals takes an exclusive, non-blocking flock on a lock file named
// for the originals folder's device and inode, so every apply to that
// folder (whatever path names it) is serialised. The lock is released when
// the file is closed, including when the process dies.
func lockOriginals(locks int, lb LaunchBase) (int, error) {
	name := fmt.Sprintf("%x-%x.lock", lb.RootDev, lb.RootIno)
	fd, err := syscall.Openat(locks, name, syscall.O_RDWR|syscall.O_CREAT|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return -1, fmt.Errorf("apply lock: %w", err)
	}
	if testSkipLock {
		return fd, nil
	}
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		syscall.Close(fd)
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return -1, ErrBusy
		}
		return -1, fmt.Errorf("apply lock: %w", err)
	}
	return fd, nil
}

// applyChecked runs the content and launch-base checks and, if they pass,
// writes with per-write checks.
func applyChecked(req ApplyRequest, r *reader, g *applyGuard, key string, res ApplyResult) ApplyResult {
	s := req.Submission
	if err := verifyWith(r, s); err != nil {
		res.Outcome, res.Reason = OutcomeFailed, err.Error()
		if errors.Is(err, ErrTampered) {
			res.Outcome = OutcomeTampered
		}
		return res
	}
	if !testSkipBaseCheck {
		stale, err := checkBaseAt(g.root, s.Base, req.Launch.checkBudget())
		if err != nil {
			res.Outcome, res.Reason = OutcomeFailed, err.Error()
			return res
		}
		if len(stale) > 0 {
			res.Outcome, res.Stale = OutcomeStale, stale
			return res
		}
	}
	ev, name, err := newEvidence(g.evid, key)
	if err != nil {
		res.Outcome, res.Reason = OutcomeFailed, err.Error()
		return res
	}
	defer ev.close()
	res.Evidence = name
	w := &writer{root: g.root, upper: req.Upper, ev: ev, b: req.Launch.checkBudget(), base: map[string]BaseEntry{}}
	for _, e := range s.Base {
		w.base[e.Path] = e
	}
	var n int
	if req.Shared == nil {
		n, err = w.writeChanges(s.Changes)
	} else {
		called := false
		var writeErr error
		err = req.Shared.Commit(func() error {
			if called {
				return ErrApproval
			}
			called = true
			n, writeErr = w.writeChanges(s.Changes)
			if writeErr == nil && n != 1 {
				return ErrStale
			}
			return writeErr
		})
		switch {
		case writeErr != nil:
			err = writeErr
		case len(w.stale) > 0 && errors.Is(err, ErrStale):
			err = nil
		case err == nil && n != 1:
			err = ErrApproval
		}
	}
	res.Applied, res.Stale, res.Kept = n, w.stale, w.kept
	switch {
	case err == nil && len(w.stale) == 0:
		res.Outcome = OutcomeApplied
	case err == nil && n == 0 && len(w.kept) == 0:
		res.Outcome = OutcomeStale
	case err == nil:
		res.Outcome, res.Reason = OutcomePartial, "an original changed during the apply"
	case n == 0 && len(w.kept) == 0:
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
		msg := fmt.Sprintf("%d of %d changes written: %s", res.Applied, res.Total, res.Reason)
		if len(res.Stale) > 0 {
			msg += "; changed: " + strings.Join(res.Stale, ", ")
		}
		if len(res.Kept) > 0 {
			msg += "; both versions kept: " + strings.Join(res.Kept, ", ")
		}
		return fmt.Errorf("%w: %s", ErrPartial, msg)
	default:
		return fmt.Errorf("%w: %s", ErrApplyFailed, res.Reason)
	}
}

// applyKey names the journal record for one submission revision. The request
// digest binds the submission content (which names its launch base),
// operation and target, so the same revision can never be applied twice, nor
// to a second target.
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
	return applyJournalKey(s.ID, s.Revision), journal.Digest(req), nil
}

// applyJournalKey is the journal key of one submission revision's apply.
func applyJournalKey(id string, revision int) string {
	return "staging-apply/" + id + "/" + strconv.Itoa(revision)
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
