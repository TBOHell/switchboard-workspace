package staging

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"syscall"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
)

// errChanged stops an apply at the first original found to differ from the
// launch base at the moment it was about to be replaced.
var errChanged = errors.New("original changed during the apply")

// writer applies changes one at a time, checking each original as it is
// replaced. Every step is logged to the evidence folder before it happens,
// so recovery can tell what was written.
type writer struct {
	root  int
	upper string
	ev    *evidence
	b     budget
	base  map[string]BaseEntry
	stale []string
	kept  []string
}

// writeChanges writes changes in order and returns how many were written.
// An original found changed stops the apply without an error; the path is
// added to w.stale. Folder permissions are set last, deepest first, for the
// folders written, so a read-only folder can still be filled.
func (w *writer) writeChanges(changes []Change) (int, error) {
	n, err := w.writeEach(changes)
	for i := n - 1; i >= 0; i-- {
		c := changes[i]
		if c.Type != Dir || c.Kind == Deleted {
			continue
		}
		if merr := w.setDirMode(c); merr != nil && err == nil {
			err = merr
		}
	}
	return n, err
}

func (w *writer) writeEach(changes []Change) (int, error) {
	for i, c := range changes {
		if applyHook != nil {
			if err := applyHook("before-write", c.Path); err != nil {
				return i, err
			}
		}
		if err := w.ev.step(stepRecord{Step: i, Path: c.Path, Op: "intent"}); err != nil {
			return i, err
		}
		err := w.one(i, c)
		if errors.Is(err, errChanged) {
			w.stale = append(w.stale, c.Path)
			if serr := w.ev.step(stepRecord{Step: i, Path: c.Path, Op: "stale"}); serr != nil {
				return i, serr
			}
			return i, nil
		}
		if err != nil {
			return i, fmt.Errorf("%s: %w", c.Path, err)
		}
		if err := w.ev.step(stepRecord{Step: i, Path: c.Path, Op: "done"}); err != nil {
			return i + 1, err
		}
	}
	return len(changes), nil
}

func (w *writer) one(i int, c Change) error {
	dir, name, err := openParent(w.root, c.Path)
	if errors.Is(err, errGone) {
		return errChanged
	}
	if err != nil {
		return err
	}
	defer syscall.Close(dir)
	switch {
	case c.Kind == Deleted:
		err = w.remove(i, dir, name, c)
	case c.Type == Dir && c.Kind == Added:
		err = syscall.Mkdirat(dir, name, 0o700)
		if errors.Is(err, syscall.EEXIST) {
			err = errChanged
		}
	case c.Type == Dir:
		t, terr := entryTypeAt(dir, name)
		if terr != nil || t != Dir {
			err = errChanged
		}
	case c.Kind == Added:
		err = w.add(i, dir, name, c)
	default:
		err = w.replace(i, dir, name, c)
	}
	if err != nil {
		return err
	}
	return syscall.Fsync(dir)
}

// tempRel names a temporary sibling of rel.
func tempRel(rel, tmp string) string {
	if d := path.Dir(rel); d != "." {
		return d + "/" + tmp
	}
	return tmp
}

// makeTemp writes the new version of c beside its final name and returns the
// temporary name and the identity of what was written. The temp step is
// logged first so recovery can find it.
func (w *writer) makeTemp(i, dir int, name string, c Change) (string, fileID, error) {
	tmp, err := tempName(name)
	if err != nil {
		return "", fileID{}, err
	}
	if err := w.ev.step(stepRecord{Step: i, Path: c.Path, Op: "temp", Temp: tempRel(c.Path, tmp)}); err != nil {
		return "", fileID{}, err
	}
	if c.Type == Symlink {
		err = symlinkat(c.LinkTarget, dir, tmp)
	} else {
		err = w.writeTemp(dir, tmp, c)
	}
	if err != nil {
		return "", fileID{}, err
	}
	id, err := inodeAt(dir, tmp)
	if err != nil {
		return "", fileID{}, err
	}
	return tmp, id, nil
}

// writeTemp copies a file from the changes folder into a new temporary file,
// checking it against the sealed size and digest as it is copied.
func (w *writer) writeTemp(dir int, tmp string, c Change) error {
	src, err := openUpperFile(w.upper, c.Path)
	if err != nil {
		return err
	}
	defer src.Close()
	fd, err := syscall.Openat(dir, tmp, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return err
	}
	dst := os.NewFile(uintptr(fd), tmp)
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, c.Size+1))
	if err == nil && (n != c.Size || hex.EncodeToString(h.Sum(nil)) != c.SHA256) {
		err = fmt.Errorf("%w: %s changed after it was verified", ErrTampered, c.Path)
	}
	if err == nil {
		err = dst.Chmod(os.FileMode(c.Mode))
	}
	if err == nil {
		err = dst.Sync()
	}
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		unlinkat(dir, tmp, 0)
	}
	return err
}

// add renames a new entry into place without replacing anything: if an
// entry appeared at the name since launch, the apply stops.
func (w *writer) add(i, dir int, name string, c Change) error {
	tmp, _, err := w.makeTemp(i, dir, name, c)
	if err != nil {
		return err
	}
	if err := renameat2(dir, tmp, dir, name, renameNoReplace); err != nil {
		unlinkat(dir, tmp, 0)
		if errors.Is(err, syscall.EEXIST) {
			return errChanged
		}
		return err
	}
	return nil
}

// replace swaps the new version in atomically, then checks the original it
// displaced against the launch base. A changed original is swapped back; an
// unchanged one is copied into the evidence folder before it is removed.
func (w *writer) replace(i, dir int, name string, c Change) error {
	tmp, ours, err := w.makeTemp(i, dir, name, c)
	if err != nil {
		return err
	}
	if err := renameat2(dir, tmp, dir, name, renameExchange); err != nil {
		unlinkat(dir, tmp, 0)
		if goneErr(err) {
			return errChanged
		}
		return err
	}
	// name now holds the new version and tmp the displaced original.
	want := w.base[c.Path]
	b := w.b
	got, err := entryAt(dir, tmp, c.Path, &b, nil)
	if testSkipWriteCheck {
		got, err = want, nil
	}
	if err != nil || got != want {
		w.restore(dir, name, tmp, ours, c.Path)
		if err != nil && !isChangeErr(err) {
			return err
		}
		return errChanged
	}
	if err := w.ev.backup(i, dir, tmp, want, w.b); err != nil {
		w.restore(dir, name, tmp, ours, c.Path)
		return err
	}
	return w.discard(dir, tmp, want.Type)
}

// restore puts a displaced original back under its name. If the name no
// longer holds what this apply wrote, both entries are left and the
// temporary one is reported as kept.
func (w *writer) restore(dir int, name, tmp string, ours fileID, rel string) {
	if id, err := inodeAt(dir, name); err == nil && id == ours {
		if renameat2(dir, tmp, dir, name, renameExchange) == nil {
			if id, err := inodeAt(dir, tmp); err == nil && id == ours {
				if unlinkat(dir, tmp, 0) == nil {
					syscall.Fsync(dir)
					return
				}
			}
		}
	}
	w.kept = append(w.kept, tempRel(rel, tmp))
	syscall.Fsync(dir)
}

// remove moves an original aside, checks it against the launch base, and
// deletes it only after a verified copy is in the evidence folder.
func (w *writer) remove(i, dir int, name string, c Change) error {
	tmp, err := tempName(name)
	if err != nil {
		return err
	}
	if err := w.ev.step(stepRecord{Step: i, Path: c.Path, Op: "temp", Temp: tempRel(c.Path, tmp)}); err != nil {
		return err
	}
	if err := renameat2(dir, name, dir, tmp, renameNoReplace); err != nil {
		if goneErr(err) {
			return errChanged
		}
		return err
	}
	want := w.base[c.Path]
	b := w.b
	got, err := entryAt(dir, tmp, c.Path, &b, nil)
	if testSkipWriteCheck {
		got, err = want, nil
	}
	if err == nil && got == want {
		err = w.ev.backup(i, dir, tmp, want, w.b)
		if err == nil {
			return w.discard(dir, tmp, want.Type)
		}
	}
	if renameat2(dir, tmp, dir, name, renameNoReplace) != nil {
		w.kept = append(w.kept, tempRel(c.Path, tmp))
	}
	syscall.Fsync(dir)
	if err != nil && !isChangeErr(err) {
		return err
	}
	return errChanged
}

func (w *writer) discard(dir int, tmp string, t EntryType) error {
	if t == Dir {
		return removeTree(dir, tmp)
	}
	return unlinkat(dir, tmp, 0)
}

func (w *writer) setDirMode(c Change) error {
	dir, name, err := openParent(w.root, c.Path)
	if err != nil {
		return err
	}
	defer syscall.Close(dir)
	fd, err := syscall.Openat(dir, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	return syscall.Fchmod(fd, c.Mode)
}

// isChangeErr reports fingerprint errors that mean the entry changed while it
// was read, rather than an I/O failure.
func isChangeErr(err error) bool {
	return errors.Is(err, ErrRefused) || errors.Is(err, errOverBudget) || errors.Is(err, errSwapped) || goneErr(err)
}

type fileID struct{ dev, ino uint64 }

func inodeAt(dir int, name string) (fileID, error) {
	fd, err := syscall.Openat(dir, name, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fileID{}, err
	}
	defer syscall.Close(fd)
	d, i, err := fdIdentity(fd)
	return fileID{d, i}, err
}

// Evidence: one folder per apply under the Core's evidence folder, named
// from the journal key. steps.jsonl logs every step before it is taken;
// before/<step> holds a verified copy of each original that was replaced or
// deleted.

type stepRecord struct {
	Step int    `json:"step"`
	Path string `json:"path"`
	Op   string `json:"op"` // intent, temp, backup, done, stale
	Temp string `json:"temp,omitempty"`
}

type evidence struct {
	dir, before int
	log         *os.File
}

func evidenceName(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:16])
}

func newEvidence(parent int, key string) (*evidence, string, error) {
	name := evidenceName(key)
	if err := syscall.Mkdirat(parent, name, 0o700); err != nil {
		return nil, "", fmt.Errorf("evidence folder: %w", err)
	}
	ev := &evidence{dir: -1, before: -1}
	var err error
	if ev.dir, err = syscall.Openat(parent, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0); err != nil {
		return nil, "", err
	}
	if err = syscall.Mkdirat(ev.dir, "before", 0o700); err == nil {
		ev.before, err = syscall.Openat(ev.dir, "before", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	}
	if err == nil {
		var fd int
		fd, err = syscall.Openat(ev.dir, "steps.jsonl", syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_APPEND|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
		if err == nil {
			ev.log = os.NewFile(uintptr(fd), "steps.jsonl")
		}
	}
	if err == nil {
		err = syscall.Fsync(ev.dir)
	}
	if err == nil {
		err = syscall.Fsync(parent)
	}
	if err != nil {
		ev.close()
		return nil, "", fmt.Errorf("evidence folder: %w", err)
	}
	return ev, name, nil
}

func (ev *evidence) close() {
	if ev.log != nil {
		ev.log.Close()
	}
	for _, fd := range []int{ev.before, ev.dir} {
		if fd >= 0 {
			syscall.Close(fd)
		}
	}
}

func (ev *evidence) step(r stepRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if _, err := ev.log.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("evidence log: %w", err)
	}
	return ev.log.Sync()
}

// backup copies the displaced original tmp into before/<step> and checks the
// copy matches the launch base before the original may be removed.
func (ev *evidence) backup(i, dir int, tmp string, want BaseEntry, b budget) error {
	name := strconv.Itoa(i)
	if err := copyEntry(dir, tmp, ev.before, name); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if err := syscall.Fsync(ev.before); err != nil {
		return err
	}
	got, err := entryAt(ev.before, name, want.Path, &b, nil)
	if testSkipWriteCheck {
		got, err = want, nil
	}
	if err != nil {
		return fmt.Errorf("backup check: %w", err)
	}
	if got != want {
		return fmt.Errorf("backup check: copy of %s does not match", want.Path)
	}
	return ev.step(stepRecord{Step: i, Path: want.Path, Op: "backup"})
}

// copyEntry copies src in sdir to dst in ddir without following symlinks,
// keeping permissions. Folders get their permissions after their contents.
func copyEntry(sdir int, src string, ddir int, dst string) error {
	pfd, err := syscall.Openat(sdir, src, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	var st syscall.Stat_t
	err = syscall.Fstat(pfd, &st)
	if err != nil {
		syscall.Close(pfd)
		return err
	}
	switch st.Mode & syscall.S_IFMT {
	case syscall.S_IFLNK:
		target, err := readlinkFd(pfd)
		syscall.Close(pfd)
		if err != nil {
			return err
		}
		return symlinkat(target, ddir, dst)
	case syscall.S_IFREG:
		syscall.Close(pfd)
		return copyFile(sdir, src, ddir, dst, &st)
	case syscall.S_IFDIR:
		syscall.Close(pfd)
		return copyDir(sdir, src, ddir, dst, &st)
	}
	syscall.Close(pfd)
	return refuse("%s: special file", src)
}

func copyFile(sdir int, src string, ddir int, dst string, st *syscall.Stat_t) error {
	sfd, err := syscall.Openat(sdir, src, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	in := os.NewFile(uintptr(sfd), src)
	defer in.Close()
	if same, err := sameInode(sfd, st); err != nil {
		return err
	} else if !same {
		return errSwapped
	}
	dfd, err := syscall.Openat(ddir, dst, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return err
	}
	out := os.NewFile(uintptr(dfd), dst)
	_, err = io.Copy(out, in)
	if err == nil {
		err = syscall.Fchmod(dfd, uint32(st.Mode&0o777))
	}
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

func copyDir(sdir int, src string, ddir int, dst string, st *syscall.Stat_t) error {
	sfd, err := syscall.Openat(sdir, src, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	in := os.NewFile(uintptr(sfd), src)
	defer in.Close()
	if same, err := sameInode(sfd, st); err != nil {
		return err
	} else if !same {
		return errSwapped
	}
	if err := syscall.Mkdirat(ddir, dst, 0o700); err != nil {
		return err
	}
	dfd, err := syscall.Openat(ddir, dst, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(dfd)
	names, err := in.Readdirnames(-1)
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, n := range names {
		if err := copyEntry(sfd, n, dfd, n); err != nil {
			return err
		}
	}
	// The copy keeps the original mode exactly (the backup check compares
	// fingerprints, which include modes). Removing evidence therefore needs
	// owner access restored on read-only folders first.
	if err := syscall.Fchmod(dfd, uint32(st.Mode&0o777)); err != nil {
		return err
	}
	return syscall.Fsync(dfd)
}

// RecoverApply records the outcome of an apply that started and never
// finished (the process died, so the journal record is still pending). It
// takes the same lock as Apply, then compares each change's original with
// the launch base ("before") and with the sealed change ("after"), and
// lists any temporary entries the step log shows were left beside the
// originals. It never writes, renames or deletes anything in the originals
// or the evidence folder, and needs no approval because it applies nothing.
// The result is recorded, so a repeat call (or Apply of the same revision)
// returns it unchanged.
func RecoverApply(j *journal.Journal, req ApplyRequest) (ApplyResult, error) {
	s := req.Submission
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
	rec, ok, err := j.Lookup(key)
	if err != nil {
		return ApplyResult{}, err
	}
	if !ok {
		return ApplyResult{}, errors.New("no apply of this revision was started")
	}
	if rec.RequestDigest != digest {
		return ApplyResult{}, journal.ErrConflict
	}
	if rec.State == "completed" {
		return replay(rec)
	}

	res := ApplyResult{Total: len(s.Changes), Recovered: true}
	if err := recoverState(g, req, key, &res); err != nil {
		return ApplyResult{}, err
	}
	data, err := json.Marshal(res)
	if err != nil {
		return res, err
	}
	if _, err := j.Complete(key, data); err != nil {
		return res, fmt.Errorf("recording recovered outcome: %w", err)
	}
	return res, outcomeErr(res)
}

func recoverState(g *applyGuard, req ApplyRequest, key string, res *ApplyResult) error {
	s, lb := req.Submission, req.Launch
	steps, found, err := readSteps(g.evid, evidenceName(key))
	if err != nil {
		return err
	}
	if found {
		res.Evidence = evidenceName(key)
	}
	// The last change on a path decides its final state (a type change is a
	// Deleted followed by an Added for the same path).
	base := map[string]BaseEntry{}
	for _, e := range s.Base {
		base[e.Path] = e
	}
	last := map[string]Change{}
	for _, c := range s.Changes {
		last[c.Path] = c
	}
	after, before := 0, 0
	var modes []string
	seen := map[string]bool{}
	for _, c := range s.Changes {
		if seen[c.Path] {
			continue
		}
		seen[c.Path] = true
		final := last[c.Path]
		want := base[c.Path]
		cur, ok, err := currentEntry(g.root, c.Path, lb.checkBudget())
		if err != nil {
			return err
		}
		switch {
		case ok && isAfter(cur, final):
			after++
			if final.Type == Dir && final.Kind != Deleted && cur.Mode != final.Mode {
				modes = append(modes, c.Path)
			}
		case ok && isBefore(cur, want, final):
			before++
		default:
			res.Stale = append(res.Stale, c.Path)
		}
	}
	for _, c := range s.Changes {
		if e, ok, _ := currentEntry(g.root, c.Path, lb.checkBudget()); ok && isAfter(e, last[c.Path]) {
			res.Applied++
		}
	}
	for _, st := range steps {
		if st.Op != "temp" || st.Temp == "" {
			continue
		}
		exists, err := entryExists(g.root, st.Temp)
		if err != nil {
			return err
		}
		if exists {
			res.Kept = append(res.Kept, st.Temp)
		}
	}
	paths := len(seen)
	switch {
	case after == paths && len(res.Kept) == 0:
		res.Outcome = OutcomeApplied
	case before == paths && len(res.Kept) == 0:
		res.Outcome, res.Reason = OutcomeFailed, "recovered: nothing was written"
	default:
		res.Outcome, res.Reason = OutcomePartial, "recovered after an interrupted apply"
	}
	if len(modes) > 0 {
		res.Reason += "; folder permissions not yet set: " + fmt.Sprint(modes)
	}
	return nil
}

// isAfter reports whether cur is the state a change leaves behind.
func isAfter(cur BaseEntry, c Change) bool {
	switch {
	case c.Kind == Deleted:
		return !cur.Present
	case !cur.Present || cur.Type != c.Type:
		return false
	case c.Type == Dir:
		return true
	case c.Type == Symlink:
		h := sha256.Sum256([]byte("link\x00" + c.LinkTarget))
		return cur.Fingerprint == hex.EncodeToString(h[:])
	default:
		return cur.Mode == c.Mode && cur.Fingerprint == c.SHA256
	}
}

// isBefore reports whether cur is still the launch-base state. A modified
// folder's fingerprint covers its children, which the apply may already have
// written, so only its type and permissions are compared.
func isBefore(cur, want BaseEntry, c Change) bool {
	if c.Type == Dir && c.Kind == Modified {
		return cur.Present && cur.Type == Dir && cur.Mode == want.Mode
	}
	return cur == want
}

// readSteps reads an apply's step log. A missing evidence folder means the
// apply stopped before its first write.
func readSteps(parent int, name string) ([]stepRecord, bool, error) {
	dir, err := syscall.Openat(parent, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer syscall.Close(dir)
	fd, err := syscall.Openat(dir, "steps.jsonl", syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return nil, true, nil
	}
	if err != nil {
		return nil, true, err
	}
	f := os.NewFile(uintptr(fd), "steps.jsonl")
	defer f.Close()
	var steps []stepRecord
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r stepRecord
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			break // a torn final line from the crash
		}
		steps = append(steps, r)
	}
	return steps, true, sc.Err()
}

// entryExists reports whether rel exists under root, without following
// symlinks.
func entryExists(root int, rel string) (bool, error) {
	dir, name, err := openParent(root, rel)
	if errors.Is(err, errGone) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer syscall.Close(dir)
	fd, err := syscall.Openat(dir, name, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if goneErr(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	syscall.Close(fd)
	return true, nil
}
