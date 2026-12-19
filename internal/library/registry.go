// Package library models explicit registrations of referenced non-Git files.
// Core must authorize the project and supply a stable observation under an
// admitted, globally identified root. This package never opens source paths.
package library

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
)

type Location struct{ RootID, RelativePath string }
type Observation struct {
	Location   Location
	SHA256     [sha256.Size]byte
	Size       int64
	ObservedAt time.Time
}

// IDs survive replay. No public wire encoding is implied.
type AssetID [16]byte
type Revision struct {
	Asset       AssetID
	Sequence    uint64
	Observation Observation
}

type asset struct {
	history  []Revision
	location LocationStatus
	origin   CopySource
	projects map[string]bool
}

// Registry's zero value is ready to use. The location index handles only
// known stable paths. Moves, aliases and uncertain matches require resolution
// before calling Register.
type Registry struct {
	mu        sync.Mutex
	locations map[Location]*asset
	ids       map[AssetID]Location
	store     Store
	position  uint64
	failed    bool
}

var ErrConflict = errors.New("unexpected referenced asset revision")

func validID(s string) bool {
	return utf8.ValidString(s) && s != "" && strings.TrimSpace(s) == s && !strings.ContainsRune(s, 0)
}

func validObservation(project string, o Observation) bool {
	loc := o.Location
	return validID(project) && validID(loc.RootID) && validMemberPath(loc.RelativePath) &&
		o.Size >= 0 && !o.ObservedAt.IsZero()
}

func validMemberPath(path string) bool {
	return fs.ValidPath(path) && path != "." && !strings.ContainsRune(path, 0)
}

// Register creates a new asset with an empty expected revision. To associate
// another project or append a revision, supply the current asset and sequence.
// A stale observation cannot revert a newer registration or add an association.
func (r *Registry) Register(project string, o Observation, expected AssetID, sequence uint64) (Revision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.registerLocked(project, o, expected, sequence, nil)
}

// RegisterForProject is the single-project session boundary. A grant in one
// project cannot attach another project's asset or update a shared revision.
// Check and append under the same lock so an association cannot race the check.
func (r *Registry) RegisterForProject(project string, o Observation, expected AssetID, sequence uint64) (Revision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed {
		return Revision{}, ErrReload
	}
	if a := r.locations[o.Location]; a != nil && (!a.projects[project] || len(a.projects) != 1) {
		return Revision{}, ErrConflict
	}
	return r.registerLocked(project, o, expected, sequence, nil)
}

// RegisterCopy records a reviewed copy as a distinct asset. The caller must
// authorize both endpoints. Identical bytes alone never imply a copy.
func (r *Registry) RegisterCopy(project string, o Observation, source CopySource) (Revision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.registerLocked(project, o, AssetID{}, 0, &source)
}

func (r *Registry) registerLocked(project string, o Observation, expected AssetID, sequence uint64, source *CopySource) (Revision, error) {
	if r.failed {
		return Revision{}, ErrReload
	}
	id := expected
	if expected == (AssetID{}) {
		if sequence != 0 {
			return Revision{}, ErrConflict
		}
		var err error
		id, err = identity.New()
		if err != nil {
			return Revision{}, err
		}
	}
	return r.apply(Registration{Position: r.position + 1, Project: project, Asset: id, Previous: sequence, Observation: o, Copy: source}, false)
}

// Registration is one atomic association and observation. Previous is
// the expected sequence at this location, or zero for a new asset.
type Registration struct {
	Position    uint64
	Project     string
	Asset       AssetID
	Previous    uint64
	Observation Observation
	Copy        *CopySource         `json:",omitempty"`
	Transition  *LocationTransition `json:",omitempty"`
}

// Store is owned by one Core writer. Append must commit the entire record
// at the next position or fail. Replay must deliver the complete ordered
// stream and propagate any callback error.
type Store interface {
	Append(Registration) error
	Replay(func(Registration) error) error
}

var ErrReload = errors.New("registry commit uncertain, reopen before use")

func OpenRegistry(store Store) (*Registry, error) {
	if store == nil {
		return nil, errors.New("missing registry store")
	}
	r := &Registry{store: store}
	err := store.Replay(func(e Registration) error {
		_, err := r.apply(e, true)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

// apply validates the whole transition before writing. An ambiguous commit
// invalidates this cache, including reads, until it is rebuilt from storage.
func (r *Registry) apply(e Registration, replay bool) (Revision, error) {
	if !replay {
		at, err := identity.Recorded(e.Observation.ObservedAt)
		if err != nil {
			return Revision{}, err
		}
		e.Observation.ObservedAt = at
	}
	o := e.Observation
	loc := o.Location
	if e.Position == 0 || e.Position != r.position+1 || e.Asset == (AssetID{}) {
		return Revision{}, ErrConflict
	}
	if e.Copy != nil && (e.Transition != nil || e.Previous != 0 || !r.validCopy(e.Project, o, *e.Copy)) {
		return Revision{}, ErrConflict
	}
	if e.Transition != nil {
		return r.applyLocation(e, replay)
	}
	if !validObservation(e.Project, o) || o.SHA256 == ([32]byte{}) {
		return Revision{}, errors.New("invalid referenced file observation")
	}
	a := r.locations[loc]
	changed := true
	if a == nil {
		if _, exists := r.ids[e.Asset]; exists || e.Previous != 0 {
			return Revision{}, ErrConflict
		}
	} else {
		last := a.location.Revision
		if a.location.State != Present || o.ObservedAt.Before(a.location.CheckedAt) {
			return Revision{}, ErrConflict
		}
		if last.Asset != e.Asset || last.Sequence != e.Previous {
			return Revision{}, ErrConflict
		}
		changed = last.Observation.SHA256 != o.SHA256
		if !changed {
			if last.Observation.Size != o.Size {
				return Revision{}, ErrConflict
			}
			if a.projects[e.Project] {
				if replay {
					return Revision{}, ErrConflict
				}
				return last, nil
			}
		}
	}
	if err := r.persist(e, replay); err != nil {
		return Revision{}, err
	}
	if a == nil {
		if r.locations == nil {
			r.locations = make(map[Location]*asset)
			r.ids = make(map[AssetID]Location)
		}
		a = &asset{projects: make(map[string]bool)}
		if e.Copy != nil {
			a.origin = *e.Copy
		}
		r.locations[loc] = a
		r.ids[e.Asset] = loc
	}
	if changed {
		a.history = append(a.history, Revision{e.Asset, e.Previous + 1, o})
		a.location.Revision = a.history[len(a.history)-1]
	}
	a.projects[e.Project] = true
	a.location.State = Present
	a.location.CheckedAt = o.ObservedAt
	a.location.Position = e.Position
	r.position = e.Position
	return a.location.Revision, nil
}

// Current checks association only. It does not grant read permission.
func (r *Registry) Current(project string, loc Location) (Revision, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.locations[loc]
	if r.failed || a == nil || a.location.State != Present || !a.projects[project] {
		return Revision{}, false
	}
	return a.location.Revision, true
}

// RegisterReserved records only the first observation of a new, Core-reserved
// identity. Never use a caller-supplied ID or infer one from equal bytes.
func (r *Registry) RegisterReserved(project string, id AssetID, o Observation) (Revision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed {
		return Revision{}, ErrReload
	}
	if !identity.Valid(id) || r.locations[o.Location] != nil {
		return Revision{}, ErrConflict
	}
	return r.apply(Registration{Position: r.position + 1, Project: project, Asset: id, Observation: o}, false)
}

// ExclusiveHistory returns detached evidence for a present single-project asset.
func (r *Registry) ExclusiveHistory(project string, loc Location) []Revision {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.locations[loc]
	if r.failed || a == nil || a.location.State != Present || len(a.projects) != 1 || !a.projects[project] {
		return nil
	}
	return append([]Revision(nil), a.history...)
}
