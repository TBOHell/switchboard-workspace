package library

import (
	"errors"
	"path"
	"slices"
	"strings"
)

// CatalogEntry is the project-specific metadata approved for a search.
// Caller supplies only authorized assets, with the exact indexed revision.
// Stale metadata must not be applied to a newer revision.
type CatalogEntry struct {
	Asset     AssetID
	Sequence  uint64
	Location  Location
	MediaType string
	Tags      []string
}
type SearchQuery struct {
	Project, Name, MediaType, Tag string
}

// Search intersects the authorized catalog with current project associations.
// Results follow catalog order. Name matches the basename by substring, type
// and tag match whole values, and all filters are case insensitive.
func (r *Registry) Search(q SearchQuery, catalog []CatalogEntry) ([]Revision, error) {
	if !validID(q.Project) {
		return nil, errors.New("missing or invalid project")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed {
		return nil, ErrReload
	}
	var results []Revision
	seen := make(map[AssetID]bool)
	name := strings.ToLower(q.Name)
	for _, entry := range catalog {
		loc, ok := r.ids[entry.Asset]
		if !ok || seen[entry.Asset] {
			continue
		}
		a := r.locations[loc]
		if loc != entry.Location || a.location.State != Present || !a.projects[q.Project] {
			continue
		}
		last := a.location.Revision
		if entry.Sequence != last.Sequence || !strings.Contains(strings.ToLower(path.Base(loc.RelativePath)), name) {
			continue
		}
		if q.MediaType != "" && !strings.EqualFold(entry.MediaType, q.MediaType) {
			continue
		}
		if q.Tag != "" && !slices.ContainsFunc(entry.Tags, func(tag string) bool { return strings.EqualFold(tag, q.Tag) }) {
			continue
		}
		seen[entry.Asset] = true
		results = append(results, last)
	}
	return results, nil
}
