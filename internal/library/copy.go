package library

// CopySource identifies the revision reviewed by the caller. Position binds
// the review to the source asset's state, including any location changes.
type CopySource struct {
	Asset    AssetID
	Sequence uint64
	Position uint64
}

func (r *Registry) validCopy(project string, o Observation, source CopySource) bool {
	loc, ok := r.ids[source.Asset]
	if !ok {
		return false
	}
	a := r.locations[loc]
	if !a.projects[project] || a.location.State != Present || source.Position != a.location.Position ||
		source.Sequence == 0 || source.Sequence > uint64(len(a.history)) || o.ObservedAt.Before(a.location.CheckedAt) {
		return false
	}
	from := a.history[source.Sequence-1].Observation
	return from.Size == o.Size && from.SHA256 == o.SHA256
}

// CopyOrigin discloses only the source identity and sequence, never a path.
// The caller must have metadata access to both assets.
func (r *Registry) CopyOrigin(project string, id AssetID) (CopySource, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	loc, ok := r.ids[id]
	if r.failed || !ok {
		return CopySource{}, false
	}
	a := r.locations[loc]
	source, ok := r.ids[a.origin.Asset]
	if !ok || !a.projects[project] || !r.locations[source].projects[project] {
		return CopySource{}, false
	}
	return a.origin, true
}
