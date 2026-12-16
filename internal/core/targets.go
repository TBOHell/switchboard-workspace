package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Target is one plain-file project folder Core registered as something an
// agent session may work on. Agents name it by TargetID only; the host
// Path never comes from an agent. Git projects go through the Repository
// Manager instead (staging refuses a folder with a .git entry).
type Target struct {
	ProjectID string
	TargetID  string
	Path      string
}

// ErrUnknownTarget is returned when a run names a target Core never
// registered for the session's project.
var ErrUnknownTarget = errors.New("unknown project target")

// ErrTargetUnavailable is returned when a run names a registered target
// whose folder failed its checks at startup or at registration.
var ErrTargetUnavailable = errors.New("project target is unavailable")

// Target states reported by Status.
const (
	TargetReady       = "ready"
	TargetUnavailable = "unavailable"
)

// TargetStatus is one registered target as health and `sb status` show it.
type TargetStatus struct {
	ProjectID string
	TargetID  string
	Path      string
	State     string
	Reason    string // why the target is unavailable
}

// Targets is Core's registry of plain-file project targets. Every folder
// goes through the admission check (Sessions.AdmitOriginal) before it is
// usable, so it can never overlap the work folder or the Switchboard home.
// With a store (OpenTargets) every registration is written durably before
// it is usable and restored at startup; NewTargets keeps it in memory only.
type Targets struct {
	mu     sync.Mutex
	admit  func(paths ...string) error
	store  TargetStore
	now    func() time.Time
	byName map[targetKey]*entry
}

type entry struct {
	target Target
	reason string // empty when ready
}

type targetKey struct{ project, target string }

// NewTargets builds an empty in-memory registry. admit is the Core
// admission check; it is required.
func NewTargets(admit func(paths ...string) error) (*Targets, error) {
	if admit == nil {
		return nil, errors.New("target registry needs an admission check")
	}
	return &Targets{admit: admit, now: time.Now, byName: map[targetKey]*entry{}}, nil
}

// OpenTargets builds a durable registry and restores every stored target.
// Each stored folder is checked again (canonical, no symlink, no .git) and
// admitted again; a folder that fails is kept as unavailable with the
// reason, never removed from the store, and checked again at the next
// startup or when it is registered again. A store that cannot be read is
// an error: Core then cannot say which folders it registered.
func OpenTargets(admit func(paths ...string) error, store TargetStore, now func() time.Time) (*Targets, error) {
	if store == nil || now == nil {
		return nil, errors.New("durable target registry needs a store and a clock")
	}
	t, err := NewTargets(admit)
	if err != nil {
		return nil, err
	}
	t.store, t.now = store, now
	stored, err := store.List()
	if err != nil {
		return nil, err
	}
	for _, st := range stored {
		e := &entry{target: Target{ProjectID: st.ProjectID, TargetID: st.TargetID, Path: st.Path}}
		if err := t.check(st.Path); err != nil {
			e.reason = err.Error()
		}
		t.byName[targetKey{st.ProjectID, st.TargetID}] = e
	}
	return t, nil
}

// check runs the folder checks and the admission check for path.
func (t *Targets) check(path string) error {
	canon, err := canonicalTargetPath(path)
	if err != nil {
		return err
	}
	if canon != path {
		return errors.New("folder no longer resolves to its registered path")
	}
	return t.admit(canon)
}

// Register records a target after checking its path and admitting it, and,
// with a store, writes it durably before it is usable. Registering the same
// project and target again with the same path is a no-op when it is ready
// and checks it again when it is unavailable; with another path it is
// refused. A folder the admission check accepted stays known to the work
// folder check even when the store write then fails, which only makes
// later checks stricter.
func (t *Targets) Register(projectID, targetID, path string) (Target, error) {
	if !canonicalID(projectID) || !canonicalID(targetID) {
		return Target{}, errors.New("project and target IDs are required and must be canonical")
	}
	canon, err := canonicalTargetPath(path)
	if err != nil {
		return Target{}, fmt.Errorf("target %q: %w", targetID, err)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	k := targetKey{projectID, targetID}
	if old, ok := t.byName[k]; ok {
		if old.target.Path != canon {
			return Target{}, fmt.Errorf("target %q is already registered with another folder", targetID)
		}
		if old.reason == "" {
			return old.target, nil
		}
		if err := t.admit(canon); err != nil {
			old.reason = err.Error()
			return Target{}, err
		}
		old.reason = ""
		return old.target, nil
	}
	if err := t.admit(canon); err != nil {
		return Target{}, err
	}
	tg := Target{ProjectID: projectID, TargetID: targetID, Path: canon}
	if t.store != nil {
		if err := t.store.Put(StoredTarget{ProjectID: projectID, TargetID: targetID, Path: canon,
			RegisteredAt: t.now().UTC()}); err != nil {
			return Target{}, fmt.Errorf("target %q not recorded: %w", targetID, err)
		}
	}
	t.byName[k] = &entry{target: tg}
	return tg, nil
}

// Resolve returns the registered target and checks that its folder is still
// the same canonical, symlink-free folder without a .git entry.
func (t *Targets) Resolve(projectID, targetID string) (Target, error) {
	t.mu.Lock()
	e, ok := t.byName[targetKey{projectID, targetID}]
	var tg Target
	var reason string
	if ok {
		tg, reason = e.target, e.reason
	}
	t.mu.Unlock()
	if !ok {
		return Target{}, ErrUnknownTarget
	}
	if reason != "" {
		return Target{}, fmt.Errorf("target %q: %w: %s", targetID, ErrTargetUnavailable, reason)
	}
	canon, err := canonicalTargetPath(tg.Path)
	if err != nil {
		return Target{}, fmt.Errorf("target %q: %w", targetID, err)
	}
	if canon != tg.Path {
		return Target{}, fmt.Errorf("target %q no longer resolves to its registered folder", targetID)
	}
	return tg, nil
}

// Status lists every registered target, sorted by project then target.
// It reports the state from registration or startup; Resolve checks the
// folder again before any run.
func (t *Targets) Status() []TargetStatus {
	t.mu.Lock()
	out := make([]TargetStatus, 0, len(t.byName))
	for _, e := range t.byName {
		st := TargetStatus{ProjectID: e.target.ProjectID, TargetID: e.target.TargetID,
			Path: e.target.Path, State: TargetReady}
		if e.reason != "" {
			st.State, st.Reason = TargetUnavailable, e.reason
		}
		out = append(out, st)
	}
	t.mu.Unlock()
	slices.SortFunc(out, func(a, b TargetStatus) int {
		if c := strings.Compare(a.ProjectID, b.ProjectID); c != 0 {
			return c
		}
		return strings.Compare(a.TargetID, b.TargetID)
	})
	return out
}

func canonicalID(v string) bool {
	return v != "" && strings.TrimSpace(v) == v && !strings.ContainsAny(v, "\x00/")
}

// canonicalTargetPath accepts only an absolute, clean path to a directory
// that does not resolve through a symlink and has no .git entry.
func canonicalTargetPath(path string) (string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", errors.New("folder path must be absolute and clean")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if resolved != path {
		return "", errors.New("folder path resolves through a symlink")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("path is not a directory")
	}
	if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
		return "", errors.New("folder is a Git project; register it with the Repository Manager")
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return path, nil
}

// RunConfigurationDigest is the configuration digest a sandbox.run grant
// must carry: it binds the target's canonical folder and the sandbox
// profile, so a grant for one profile or folder never authorizes another.
// The command is not bound; it runs inside the sandbox the profile sets up.
func RunConfigurationDigest(path, profile string) string {
	b, _ := json.Marshal(struct {
		Path    string `json:"path"`
		Profile string `json:"profile"`
	}{path, profile})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
