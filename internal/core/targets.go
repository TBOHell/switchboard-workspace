package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

// Targets is Core's registry of plain-file project targets. Every folder
// goes through the admission check (Sessions.AdmitOriginal) before it is
// stored, so it can never overlap the work folder or the Switchboard home.
// It is held in memory; durable storage is part of the persistence
// boundary still to be decided (P3-7).
type Targets struct {
	mu     sync.Mutex
	admit  func(paths ...string) error
	byName map[targetKey]Target
}

type targetKey struct{ project, target string }

// NewTargets builds an empty registry. admit is the Core admission check;
// it is required.
func NewTargets(admit func(paths ...string) error) (*Targets, error) {
	if admit == nil {
		return nil, errors.New("target registry needs an admission check")
	}
	return &Targets{admit: admit, byName: map[targetKey]Target{}}, nil
}

// Register records a target after checking its path and admitting it.
// Registering the same project and target again with the same path is a
// no-op; with another path it is refused.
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
		if old.Path != canon {
			return Target{}, fmt.Errorf("target %q is already registered with another folder", targetID)
		}
		return old, nil
	}
	if err := t.admit(canon); err != nil {
		return Target{}, err
	}
	tg := Target{ProjectID: projectID, TargetID: targetID, Path: canon}
	t.byName[k] = tg
	return tg, nil
}

// Resolve returns the registered target and checks that its folder is still
// the same canonical, symlink-free folder without a .git entry.
func (t *Targets) Resolve(projectID, targetID string) (Target, error) {
	t.mu.Lock()
	tg, ok := t.byName[targetKey{projectID, targetID}]
	t.mu.Unlock()
	if !ok {
		return Target{}, ErrUnknownTarget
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
