package library

import (
	"errors"
	"time"
)

// LocationStatus reports the most recent recorded evidence, never a live
// filesystem check. Position distinguishes repeated losses of the same revision.
type LocationStatus struct {
	Revision  Revision
	State     Presence
	CheckedAt time.Time
	Position  uint64
}

type LocationTransition struct {
	From             Location
	ExpectedPosition uint64
	State            Presence
}

func (r *Registry) Status(project string, loc Location) (LocationStatus, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.locations[loc]
	if r.failed || a == nil || !a.projects[project] {
		return LocationStatus{}, false
	}
	return a.location, true
}

// MarkMissing requires positive evidence of absence under an accessible root.
// Callers must never translate a denied read or offline root to absence.
func (r *Registry) MarkMissing(project string, prior LocationStatus, at time.Time) error {
	return r.transition(project, prior, Missing, Observation{Location: prior.Revision.Observation.Location, ObservedAt: at})
}

// ConfirmLocation records an already reviewed return or move. Core must
// authorize both locations and all affected associations before calling.
// Changed content requires a separate identity review.
func (r *Registry) ConfirmLocation(project string, missing LocationStatus, next Observation) error {
	return r.transition(project, missing, Present, next)
}

func (r *Registry) transition(project string, prior LocationStatus, state Presence, o Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed {
		return ErrReload
	}
	rev := prior.Revision
	_, err := r.apply(Registration{Position: r.position + 1, Project: project, Asset: rev.Asset, Previous: rev.Sequence, Observation: o,
		Transition: &LocationTransition{rev.Observation.Location, prior.Position, state}}, false)
	return err
}

func (r *Registry) persist(e Registration, replay bool) error {
	if !replay && r.store != nil {
		if err := r.store.Append(e); err != nil {
			r.failed = true
			return errors.Join(ErrReload, err)
		}
	}
	return nil
}

func (r *Registry) applyLocation(e Registration, replay bool) (Revision, error) {
	tr, o := e.Transition, e.Observation
	a := r.locations[tr.From]
	if a == nil || !a.projects[e.Project] || !validObservation(e.Project, o) {
		return Revision{}, ErrConflict
	}
	prior := a.location
	rev := prior.Revision
	if prior.Position != tr.ExpectedPosition || rev.Asset != e.Asset || rev.Sequence != e.Previous || o.ObservedAt.Before(prior.CheckedAt) {
		return Revision{}, ErrConflict
	}
	switch tr.State {
	case Missing:
		if prior.State != Present || o.Location != tr.From || o.Size != 0 || o.SHA256 != ([32]byte{}) {
			return Revision{}, ErrConflict
		}
	case Present:
		if prior.State != Missing || o.SHA256 != rev.Observation.SHA256 || o.Size != rev.Observation.Size || (o.Location != tr.From && r.locations[o.Location] != nil) {
			return Revision{}, ErrConflict
		}
		rev.Observation = o
	default:
		return Revision{}, ErrConflict
	}
	if err := r.persist(e, replay); err != nil {
		return Revision{}, err
	}
	if o.Location != tr.From {
		delete(r.locations, tr.From)
		r.locations[o.Location] = a
		r.ids[e.Asset] = o.Location
	}
	a.location = LocationStatus{rev, tr.State, o.ObservedAt, e.Position}
	r.position = e.Position
	return rev, nil
}
