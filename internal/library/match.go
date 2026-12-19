package library

import (
	"errors"
	"slices"
	"strings"
)

// Presence describes independent evidence for the prior location.
// A permission failure or an offline root is not proof of absence.
type Presence uint8

const (
	Unknown Presence = iota
	Present
	Missing
)

type MatchKind string

const (
	Independent  MatchKind = "independent"
	Unchanged    MatchKind = "unchanged"
	Changed      MatchKind = "changed"
	Reverted     MatchKind = "reverted"
	PossibleMove MatchKind = "possible_move"
	PossibleCopy MatchKind = "possible_copy"
	Review       MatchKind = "review"
)

type Match struct {
	Kind       MatchKind
	Candidates []Revision
}

// Assess is advisory and never changes identity. Core supplies an authorized
// view of prior locations, evidence of continuity for a known path, and a
// policy decision on whether this fingerprint is informative. Only locations
// explicitly included in that view may contribute candidates.
func (r *Registry) Assess(project string, o Observation, view map[Location]Presence, continuous, informative bool) (Match, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed {
		return Match{}, ErrReload
	}
	if !validObservation(project, o) {
		return Match{}, errors.New("invalid observation")
	}
	if a := r.locations[o.Location]; a != nil {
		if _, ok := view[o.Location]; !ok || !a.projects[project] {
			return Match{Kind: Review}, nil
		}
		last := a.location.Revision
		result := Match{Kind: Review, Candidates: []Revision{last}}
		if a.location.State != Present || !continuous || view[o.Location] != Present {
			return result, nil
		}
		result.Kind = Changed
		for i := len(a.history) - 1; i >= 0; i-- {
			rev := a.history[i]
			if rev.Sequence == last.Sequence {
				rev = last
			}
			if rev.Observation.SHA256 != o.SHA256 {
				continue
			}
			if rev.Observation.Size != o.Size {
				return Match{}, ErrConflict
			}
			result.Kind = Reverted
			if i == len(a.history)-1 {
				result.Kind = Unchanged
			}
			result.Candidates = []Revision{visibleRevision(rev, o.Location)}
			break
		}
		return result, nil
	}
	result := Match{Kind: Independent}
	for loc, state := range view {
		a := r.locations[loc]
		if a == nil || !a.projects[project] {
			continue
		}
		last := a.location.Revision
		if a.location.State == Missing && state == Present {
			state = Unknown
		}
		if informative && o.Size > 0 {
			for i := len(a.history) - 1; i >= 0; i-- {
				rev := a.history[i]
				if rev.Sequence == last.Sequence {
					rev = last
				}
				if rev.Observation.SHA256 == o.SHA256 && rev.Observation.Size == o.Size {
					result.Candidates = append(result.Candidates, visibleRevision(rev, loc))
					switch {
					case state == Missing && rev.Sequence == last.Sequence:
						result.Kind = PossibleMove
					case state == Present:
						result.Kind = PossibleCopy
					default:
						result.Kind = Review
					}
					break
				}
			}
		}
		if state == Missing && len(result.Candidates) == 0 {
			result.Kind = Review
		}
	}
	if len(result.Candidates) > 1 {
		result.Kind = Review
		slices.SortFunc(result.Candidates, func(a, b Revision) int {
			x, y := r.ids[a.Asset], r.ids[b.Asset]
			if x.RootID != y.RootID {
				return strings.Compare(x.RootID, y.RootID)
			}
			return strings.Compare(x.RelativePath, y.RelativePath)
		})
	}
	return result, nil
}

// A current location grant does not disclose earlier paths after a move.
func visibleRevision(rev Revision, authorized Location) Revision {
	if rev.Observation.Location != authorized {
		rev.Observation.Location = Location{}
	}
	return rev
}
