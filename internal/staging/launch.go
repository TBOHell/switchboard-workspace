package staging

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const launchSchema = 1

// LaunchBase is the state of a project's originals taken when a session is
// launched, before the agent can see or change anything. It is bound to one
// session, project, task and apply target and to the identity (device and
// inode) of the originals folder, and is kept for the whole session.
//
// A submission is sealed against it and apply checks the originals against
// it, so a change is applied only to the exact originals the session
// started from: an original edited after launch, whether before the
// submission is sealed or after it is approved, makes the apply stale.
//
// Only the originals a submission touches are compared. An edit to an
// original the agent did not change does not block the apply.
type LaunchBase struct {
	Schema     int         `json:"schema"`
	Session    string      `json:"session"`
	Project    string      `json:"project"`
	Task       string      `json:"task"`
	Target     string      `json:"target"`
	RootDev    uint64      `json:"root_dev"`
	RootIno    uint64      `json:"root_ino"`
	RecordedAt time.Time   `json:"recorded_at"`
	Bytes      int64       `json:"bytes"`
	Entries    []BaseEntry `json:"entries"`
}

// LaunchIdentity names what a launch base is bound to.
type LaunchIdentity struct {
	Session, Project, Task, Target string
}

// SnapshotLimits bound how much of the originals a launch snapshot reads.
// Both must be positive: an unbounded snapshot could stall a launch.
type SnapshotLimits struct {
	MaxEntries int
	MaxBytes   int64
}

// ErrSnapshotTooLarge means the originals exceed the snapshot limits; the
// session cannot be launched against them with a content snapshot.
var ErrSnapshotTooLarge = errors.New("originals exceed the launch snapshot limits")

func (lb LaunchBase) identity() LaunchIdentity {
	return LaunchIdentity{lb.Session, lb.Project, lb.Task, lb.Target}
}

// RecordLaunchBase takes the launch snapshot of originals. It walks the
// tree through file descriptors without following symlinks, content-hashes
// every file, and fails closed on special files, on an originals folder with
// a .git entry (Git projects go through the Repository Manager) and on a tree
// that changes shape while it is read.
func RecordLaunchBase(originals string, id LaunchIdentity, limits SnapshotLimits, now time.Time) (LaunchBase, error) {
	if limits.MaxEntries <= 0 || limits.MaxBytes <= 0 {
		return LaunchBase{}, errors.New("snapshot limits must be positive")
	}
	if !filepath.IsAbs(originals) || filepath.Clean(originals) != originals {
		return LaunchBase{}, errors.New("originals path must be absolute and clean")
	}
	root, err := openRoot(originals)
	if err != nil {
		return LaunchBase{}, err
	}
	defer syscall.Close(root)
	if err := refuseGitAt(root); err != nil {
		return LaunchBase{}, err
	}
	dev, ino, err := fdIdentity(root)
	if err != nil {
		return LaunchBase{}, err
	}
	lb := LaunchBase{
		Schema: launchSchema, Session: id.Session, Project: id.Project, Task: id.Task, Target: id.Target,
		RootDev: dev, RootIno: ino, RecordedAt: now.UTC().Round(0), Entries: []BaseEntry{},
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(root, &st); err != nil {
		return LaunchBase{}, err
	}
	b := budget{entries: limits.MaxEntries, bytes: limits.MaxBytes}
	_, err = dirFingerprint(root, ".", "", &st, &b, func(e BaseEntry) {
		lb.Entries = append(lb.Entries, e)
	})
	switch {
	case errors.Is(err, errOverBudget):
		return LaunchBase{}, fmt.Errorf("%w: limits are %d entries and %d bytes", ErrSnapshotTooLarge, limits.MaxEntries, limits.MaxBytes)
	case errors.Is(err, errSwapped):
		return LaunchBase{}, fmt.Errorf("originals changed while the launch snapshot was taken; retry: %w", err)
	case err != nil:
		return LaunchBase{}, err
	}
	lb.Bytes = limits.MaxBytes - b.bytes
	sort.Slice(lb.Entries, func(i, j int) bool { return lb.Entries[i].Path < lb.Entries[j].Path })
	if err := lb.Validate(); err != nil {
		return LaunchBase{}, err
	}
	return lb, nil
}

// refuseGitAt refuses an originals folder that has a .git entry.
func refuseGitAt(root int) error {
	fd, err := syscall.Dup(root)
	if err != nil {
		return err
	}
	syscall.CloseOnExec(fd)
	f := os.NewFile(uintptr(fd), "originals")
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, n := range names {
		if strings.EqualFold(n, ".git") {
			return fmt.Errorf("%w: originals contain %s", ErrGitProject, n)
		}
	}
	return nil
}

// Validate checks that the launch base is internally consistent.
func (lb LaunchBase) Validate() error {
	if lb.Schema != launchSchema {
		return invalid("launch base: unsupported schema %d", lb.Schema)
	}
	for name, v := range map[string]string{"session": lb.Session, "project": lb.Project, "task": lb.Task, "target": lb.Target} {
		if err := checkIdent(v); err != nil {
			return invalid("launch base %s: %v", name, err)
		}
	}
	if lb.RecordedAt.IsZero() || lb.RecordedAt.Location() != time.UTC {
		return invalid("launch base: recorded_at must be a UTC time")
	}
	if lb.Entries == nil || lb.Bytes < 0 {
		return invalid("launch base: entries must be present and bytes non-negative")
	}
	dirs := map[string]bool{".": true}
	for i, e := range lb.Entries {
		if err := checkRelPath(e.Path); err != nil {
			return invalid("launch base entry %d: %v", i, err)
		}
		if i > 0 && lb.Entries[i-1].Path >= e.Path {
			return invalid("launch base entry %d (%s): out of order or duplicated", i, e.Path)
		}
		if !dirs[path.Dir(e.Path)] {
			return invalid("launch base entry %s: parent is not a recorded folder", e.Path)
		}
		if !e.Present || !isHexDigest(e.Fingerprint) || e.Mode&^0o777 != 0 {
			return invalid("launch base entry %s: must be present with a fingerprint and permission-only mode", e.Path)
		}
		switch e.Type {
		case File, Symlink:
		case Dir:
			dirs[e.Path] = true
		default:
			return invalid("launch base entry %s: unknown type %q", e.Path, e.Type)
		}
	}
	return nil
}

// Encode returns the canonical JSON form of a valid launch base.
func (lb LaunchBase) Encode() ([]byte, error) {
	if err := lb.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(lb)
}

// Digest returns the hex SHA-256 of the canonical encoding. A submission
// names its launch base by this digest.
func (lb LaunchBase) Digest() (string, error) {
	b, err := lb.Encode()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// DecodeLaunchBase parses a stored launch base, refusing unknown fields,
// trailing data and non-canonical forms.
func DecodeLaunchBase(data []byte) (LaunchBase, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var lb LaunchBase
	if err := dec.Decode(&lb); err != nil {
		return LaunchBase{}, invalid("launch base decode: %v", err)
	}
	if dec.More() {
		return LaunchBase{}, invalid("launch base: trailing data")
	}
	canon, err := lb.Encode()
	if err != nil {
		return LaunchBase{}, err
	}
	if !bytes.Equal(canon, bytes.TrimRight(data, "\n")) {
		return LaunchBase{}, invalid("launch base: not in canonical form")
	}
	return lb, nil
}

func (lb LaunchBase) lookup(p string) (BaseEntry, bool) {
	i := sort.Search(len(lb.Entries), func(i int) bool { return lb.Entries[i].Path >= p })
	if i < len(lb.Entries) && lb.Entries[i].Path == p {
		return lb.Entries[i], true
	}
	return BaseEntry{}, false
}

// baseFor derives a submission's base from the launch base: for each path
// the changes touch, the original as it was at launch. It returns the paths
// whose change does not fit the launch state (an addition over an original
// that existed at launch, or a change to an original that did not exist or
// had another type); those mean the originals moved on before sealing.
func (lb LaunchBase) baseFor(changes []Change) ([]BaseEntry, []string) {
	base := []BaseEntry{}
	var stale []string
	seen := map[string]bool{}
	for _, c := range changes {
		if seen[c.Path] {
			continue
		}
		seen[c.Path] = true
		e, ok := lb.lookup(c.Path)
		if !ok {
			e = BaseEntry{Path: c.Path}
		}
		if (c.Kind == Added) == e.Present || (e.Present && e.Type != c.Type) {
			stale = append(stale, c.Path)
		}
		base = append(base, e)
	}
	sort.Slice(base, func(i, j int) bool { return base[i].Path < base[j].Path })
	return base, stale
}

// checkBudget bounds a check against the launch base: anything larger than
// the whole launch tree cannot match an entry in it.
func (lb LaunchBase) checkBudget() budget {
	return budget{entries: len(lb.Entries) + 1, bytes: lb.Bytes + 1}
}

// openLaunchRoot opens originals and checks it is the folder recorded at
// launch. A different folder at the same path is reported as ErrStale.
func (lb LaunchBase) openLaunchRoot(originals string) (int, error) {
	if !filepath.IsAbs(originals) || filepath.Clean(originals) != originals {
		return -1, errors.New("originals path must be absolute and clean")
	}
	root, err := openRoot(originals)
	if err != nil {
		if goneErr(err) {
			return -1, fmt.Errorf("%w: originals folder is gone or replaced: %v", ErrStale, err)
		}
		return -1, err
	}
	dev, ino, err := fdIdentity(root)
	if err != nil {
		syscall.Close(root)
		return -1, err
	}
	if dev != lb.RootDev || ino != lb.RootIno {
		syscall.Close(root)
		return -1, fmt.Errorf("%w: originals folder was replaced since launch", ErrStale)
	}
	return root, nil
}
