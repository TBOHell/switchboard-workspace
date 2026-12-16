package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/safefile"
)

const storedTargetsSchema = 1

// targetsFileName is the per-project target list inside the project's
// folder of the Switchboard home project registry (ADR-0018 candidate
// layout, projects/<project-id>/). It is not the project manifest: the
// manifest is still a proposal, and can take these entries over later.
const targetsFileName = "targets.json"

// StoredTarget is the durable record of one registered target.
type StoredTarget struct {
	ProjectID    string    `json:"-"`
	TargetID     string    `json:"target_id"`
	Path         string    `json:"path"`
	RegisteredAt time.Time `json:"registered_at"`
}

type storedTargetsFile struct {
	Schema    int            `json:"schema"`
	ProjectID string         `json:"project_id"`
	Targets   []StoredTarget `json:"targets"`
}

// TargetStore keeps registered targets durably (owner, 2026-12-15: a
// persistent registry, stored as files in the project registry folder).
// Put adds or replaces the record with the same project and target ID and
// must be durable when it returns. Nothing removes a record yet.
type TargetStore interface {
	Put(StoredTarget) error
	List() ([]StoredTarget, error)
}

// storableProjectID limits project IDs the file store accepts, because the
// ID names a folder: no dot folders, no separators, bounded length.
var storableProjectID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// maxTargetsFile bounds one project's target list on read.
const maxTargetsFile = 1 << 20

// FileTargetStore keeps one targets.json per project under the Switchboard
// home's projects folder, replaced atomically.
type FileTargetStore struct {
	mu  sync.Mutex
	dir string
}

// OpenFileTargetStore opens the projects folder dir, which home.Ensure
// creates. It must be a private real directory owned by the current user.
func OpenFileTargetStore(dir string) (*FileTargetStore, error) {
	if dir == "" || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return nil, fmt.Errorf("target store folder must be an absolute clean path: %q", dir)
	}
	if err := checkPrivateDir(dir); err != nil {
		return nil, fmt.Errorf("target store: %w", err)
	}
	return &FileTargetStore{dir: dir}, nil
}

// Put adds or replaces one target in its project's file.
func (s *FileTargetStore) Put(t StoredTarget) error {
	if !storableProjectID.MatchString(t.ProjectID) {
		return fmt.Errorf("project ID %q cannot be stored: use letters, digits, '.', '_' or '-'", t.ProjectID)
	}
	if !canonicalID(t.TargetID) || !filepath.IsAbs(t.Path) || filepath.Clean(t.Path) != t.Path {
		return errors.New("target record needs a canonical target ID and an absolute clean path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkPrivateDir(s.dir); err != nil {
		return fmt.Errorf("target store: %w", err)
	}
	projectDir := filepath.Join(s.dir, t.ProjectID)
	if err := os.Mkdir(projectDir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("create project folder: %w", err)
	}
	if err := checkPrivateDir(projectDir); err != nil {
		return fmt.Errorf("project folder %s: %w", t.ProjectID, err)
	}
	f, err := s.read(t.ProjectID)
	if errors.Is(err, os.ErrNotExist) {
		f = storedTargetsFile{ProjectID: t.ProjectID}
	} else if err != nil {
		return fmt.Errorf("targets of project %s: %w", t.ProjectID, err)
	}
	i := slices.IndexFunc(f.Targets, func(o StoredTarget) bool { return o.TargetID == t.TargetID })
	if i >= 0 {
		f.Targets[i] = t
	} else {
		f.Targets = append(f.Targets, t)
	}
	slices.SortFunc(f.Targets, func(a, b StoredTarget) int { return strings.Compare(a.TargetID, b.TargetID) })
	f.Schema = storedTargetsSchema
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return safefile.Write(filepath.Join(projectDir, targetsFileName), append(data, '\n'), 0o600)
}

// List reads every project's targets, sorted by project then target. A
// file that cannot be read or does not match its folder is an error: Core
// then cannot say which folders it registered. Folders whose names are not
// storable project IDs, and project folders without a targets file, are
// not target records and are skipped, as are plain files beside the
// project folders. A symlink or other entry with a project's name is an
// error, never followed.
func (s *FileTargetStore) List() ([]StoredTarget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkPrivateDir(s.dir); err != nil {
		return nil, fmt.Errorf("target store: %w", err)
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("target store: %w", err)
	}
	var out []StoredTarget
	for _, e := range entries {
		project := e.Name()
		if !storableProjectID.MatchString(project) || e.Type().IsRegular() {
			continue
		}
		f, err := s.read(project)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("targets of project %s: %w", project, err)
		}
		out = append(out, f.Targets...)
	}
	return out, nil
}

// read loads and checks one project's file. The project folder must be
// private; the file must be a regular file reached without symlinks.
func (s *FileTargetStore) read(project string) (storedTargetsFile, error) {
	projectDir := filepath.Join(s.dir, project)
	if err := checkPrivateDir(projectDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storedTargetsFile{}, err
		}
		return storedTargetsFile{}, fmt.Errorf("project folder: %w", err)
	}
	fh, err := os.OpenFile(filepath.Join(projectDir, targetsFileName), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return storedTargetsFile{}, err
	}
	defer fh.Close()
	info, err := fh.Stat()
	if err != nil {
		return storedTargetsFile{}, err
	}
	if !info.Mode().IsRegular() {
		return storedTargetsFile{}, errors.New("targets file is not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(fh, maxTargetsFile+1))
	if err != nil {
		return storedTargetsFile{}, err
	}
	if len(data) > maxTargetsFile {
		return storedTargetsFile{}, errors.New("targets file too large")
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var f storedTargetsFile
	if err := dec.Decode(&f); err != nil {
		return storedTargetsFile{}, err
	}
	if f.Schema != storedTargetsSchema || f.ProjectID != project {
		return storedTargetsFile{}, errors.New("schema or project ID does not match its folder")
	}
	seen := map[string]bool{}
	for i := range f.Targets {
		t := &f.Targets[i]
		if !canonicalID(t.TargetID) || !filepath.IsAbs(t.Path) || filepath.Clean(t.Path) != t.Path {
			return storedTargetsFile{}, fmt.Errorf("target %q has a bad ID or path", t.TargetID)
		}
		if seen[t.TargetID] {
			return storedTargetsFile{}, fmt.Errorf("target %q is listed twice", t.TargetID)
		}
		seen[t.TargetID] = true
		t.ProjectID = project
	}
	return f, nil
}
