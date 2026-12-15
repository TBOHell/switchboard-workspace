package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/safefile"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// Run states Core records. A run is written as preparing before anything
// is snapshotted, as running before the sandbox starts, and with its end
// state after. A record still preparing or running at Core startup belongs
// to a Core that died; startup reconcile marks it abandoned and keeps its
// changes.
const (
	RunPreparing  = "preparing"
	RunRunning    = "running"
	RunEnded      = "ended"       // the sandbox started and the run ended
	RunNotStarted = "not_started" // refused or failed before the sandbox started
	RunAbandoned  = "abandoned"   // found unfinished at startup; changes kept
)

const storedRunSchema = 1

// StoredRun is the durable record of one run. It holds what recovery and
// review need without the sandbox or staging code running: who and what,
// the folder holding a standard session's changes, and the launch base
// staging applies against.
type StoredRun struct {
	Schema      int    `json:"schema"`
	RunID       string `json:"run_id"`
	PrincipalID string `json:"principal_id"`
	SessionID   string `json:"session_id"`
	ProjectID   string `json:"project_id"`
	TaskID      string `json:"task_id"`
	TargetID    string `json:"target_id"`
	Profile     string `json:"profile"`
	GrantID     string `json:"grant_id,omitempty"`
	State       string `json:"state"`
	// Work and FolderID name the session folder of a run that keeps
	// changes on disk: <Work>/sessions/<FolderID>.
	Work       string              `json:"work,omitempty"`
	FolderID   string              `json:"folder_id,omitempty"`
	LaunchBase *staging.LaunchBase `json:"launch_base,omitempty"`
	StartedAt  time.Time           `json:"started_at"`
	EndedAt    *time.Time          `json:"ended_at,omitempty"`
	ExitCode   int                 `json:"exit_code"`
	Signal     int                 `json:"signal,omitempty"`
	Unit       string              `json:"unit,omitempty"`
	UnitResult string              `json:"unit_result,omitempty"`
	DiskBreach string              `json:"disk_breach,omitempty"`
	// Enforcement and Reasons are the run's enforcement label.
	Enforcement string   `json:"enforcement,omitempty"`
	Reasons     []string `json:"reasons,omitempty"`
	Err         string   `json:"error,omitempty"`
	// Recovery says what startup reconcile found, when it changed the
	// record.
	Recovery    string     `json:"recovery,omitempty"`
	RecoveredAt *time.Time `json:"recovered_at,omitempty"`
}

// RunStore keeps run records durably. Put replaces the record with the
// same RunID and must be durable when it returns. It is the storage
// boundary for runs; the file store below is the interim implementation
// until the database decisions are made.
type RunStore interface {
	Put(StoredRun) error
	List() ([]StoredRun, error)
}

// RunRecovery is one finding of startup reconcile, for the audit log.
type RunRecovery struct {
	RunID     string // empty for a session folder no record names
	SessionID string
	FolderID  string
	State     string // the record's state after reconcile
	Recovery  string
}

// Reconcile findings.
const (
	RecoveryChangesKept    = "abandoned; changes kept for review"
	RecoveryNoFolder       = "abandoned before a session folder was recorded; nothing to review"
	RecoveryFolderMissing  = "abandoned; session folder is missing"
	RecoveryFolderUnusable = "abandoned; session folder could not be checked and is kept"
	RecoveryOtherWork      = "abandoned; session folder is under another work folder and is kept"
	RecoveryInUse          = "session folder is still locked; left as running"
	RecoveryUnrecordedKept = "session folder has no run record; kept"
)

var runIDPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

func newRunID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// maxStoredRun bounds one record on read. A launch base is bounded by the
// snapshot limits; this only stops a damaged file from being read whole.
const maxStoredRun = 256 << 20

// FileRunStore keeps one JSON file per run in a private folder, replaced
// atomically (temporary file, sync, rename, folder sync).
type FileRunStore struct{ dir string }

// OpenFileRunStore opens (creating if missing) the private folder dir.
// The folder must be a real directory owned by the current user with mode
// 0700.
func OpenFileRunStore(dir string) (*FileRunStore, error) {
	if dir == "" || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return nil, fmt.Errorf("run store folder must be an absolute clean path: %q", dir)
	}
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("create run store: %w", err)
	}
	if err := checkPrivateDir(dir); err != nil {
		return nil, fmt.Errorf("run store: %w", err)
	}
	return &FileRunStore{dir: dir}, nil
}

func checkPrivateDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("not a real directory")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Getuid()) {
		return errors.New("not owned by the current user")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return errors.New("not private (mode 0700)")
	}
	return nil
}

// Put writes r atomically.
func (s *FileRunStore) Put(r StoredRun) error {
	if !runIDPattern.MatchString(r.RunID) {
		return fmt.Errorf("bad run id %q", r.RunID)
	}
	r.Schema = storedRunSchema
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return safefile.Write(filepath.Join(s.dir, r.RunID+".json"), data, 0o600)
}

// List reads every record, sorted by RunID. A record that cannot be read
// or does not match its file name is an error: Core then cannot say which
// runs are unfinished.
func (s *FileRunStore) List() ([]StoredRun, error) {
	if err := checkPrivateDir(s.dir); err != nil {
		return nil, fmt.Errorf("run store: %w", err)
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("run store: %w", err)
	}
	var out []StoredRun
	for _, e := range entries {
		name := e.Name()
		id, ok := strings.CutSuffix(name, ".json")
		if !ok || !runIDPattern.MatchString(id) {
			continue // safefile temporaries and anything else
		}
		r, err := s.read(name)
		if err != nil {
			return nil, fmt.Errorf("run record %s: %w", name, err)
		}
		if r.RunID != id || r.Schema != storedRunSchema {
			return nil, fmt.Errorf("run record %s: id or schema mismatch", name)
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b StoredRun) int { return strings.Compare(a.RunID, b.RunID) })
	return out, nil
}

func (s *FileRunStore) read(name string) (StoredRun, error) {
	f, err := os.OpenFile(filepath.Join(s.dir, name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return StoredRun{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return StoredRun{}, err
	}
	if !info.Mode().IsRegular() {
		return StoredRun{}, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxStoredRun+1))
	if err != nil {
		return StoredRun{}, err
	}
	if len(data) > maxStoredRun {
		return StoredRun{}, errors.New("record too large")
	}
	var r StoredRun
	if err := json.Unmarshal(data, &r); err != nil {
		return StoredRun{}, err
	}
	return r, nil
}
