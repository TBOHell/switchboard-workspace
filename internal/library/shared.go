package library

import (
	"slices"
	"sort"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
)

// SharedScope is an owner-only snapshot. A session must never be given the
// other projects' names through this interface.
type SharedScope struct {
	Status   LocationStatus
	Projects []string
}

func (r *Registry) SharedScope(project string, loc Location) (SharedScope, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sharedScope(project, loc)
}

func (r *Registry) sharedScope(project string, loc Location) (SharedScope, error) {
	if r.failed {
		return SharedScope{}, ErrReload
	}
	a := r.locations[loc]
	if a == nil || !a.projects[project] || len(a.projects) < 2 || a.location.State != Present {
		return SharedScope{}, ErrConflict
	}
	scope := SharedScope{Status: a.location}
	for p := range a.projects {
		scope.Projects = append(scope.Projects, p)
	}
	sort.Strings(scope.Projects)
	return scope, nil
}

// ApplyShared holds the registry lock across a single bounded staged write.
// write must not reenter the registry. Only the owner review service supplies
// this callback, after independently authorizing every project in the scope.
func (r *Registry) ApplyShared(project string, expected SharedScope, next Observation, write func() error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	actual, err := r.sharedScope(project, next.Location)
	if err != nil {
		return err
	}
	// Validate persisted precision before authorizing any filesystem side effect.
	next.ObservedAt, err = identity.Recorded(next.ObservedAt)
	if err != nil {
		return err
	}
	rev := actual.Status.Revision
	if actual.Status != expected.Status || !slices.Equal(actual.Projects, expected.Projects) ||
		!validObservation(project, next) || next.ObservedAt.Before(actual.Status.CheckedAt) ||
		next.SHA256 == ([32]byte{}) || next.SHA256 == rev.Observation.SHA256 || write == nil {
		return ErrConflict
	}
	if err := write(); err != nil {
		return err
	}
	_, err = r.registerLocked(project, next, rev.Asset, rev.Sequence, nil)
	return err
}
