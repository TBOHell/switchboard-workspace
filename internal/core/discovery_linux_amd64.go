package core

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// managedChoices is an owner-only selection list. No excerpts, hashes, grants
// or original source paths cross this boundary. Never probe document bytes
// during discovery. currentText verifies freshness after separate consent.
func (i intake) managedChoices(owner, dir, project string) ([]ownerAsset, string, error) {
	if i.registry == nil || i.log == nil {
		return nil, "", ErrNotAuthorized
	}
	policy := manifestPolicy{dir: dir}
	m, id, err := policy.authorizedRootMode(owner, project, i.target.Path, "managed")
	if err != nil || id != i.target.ID {
		return nil, "", ErrNotAuthorized
	}
	projects, err := loadProjects(dir)
	if err != nil || projects[project].version != m.version {
		return nil, "", ErrNotAuthorized
	}
	for key, other := range projects {
		if key == project {
			continue
		}
		for _, root := range other.Roots {
			if overlapsRoot(root.Locator, i.target.Path) {
				return nil, "", ErrNotAuthorized
			}
		}
		for _, repo := range other.Repositories {
			if !filepath.IsAbs(repo.Path) || filepath.Clean(repo.Path) != repo.Path || overlapsRoot(repo.Path, i.target.Path) {
				return nil, "", ErrNotAuthorized
			}
		}
	}
	root, err := staging.OpenManagedRoot(i.target.Path)
	if err != nil {
		return nil, "", ErrNotAuthorized
	}
	defer root.Close()
	var st syscall.Stat_t
	if syscall.Fstat(int(root.Fd()), &st) != nil {
		return nil, "", ErrNotAuthorized
	}
	records, err := i.log.Snapshot()
	if err != nil {
		return nil, "", ErrNotAuthorized
	}
	var choices []ownerAsset
	for key, rec := range records {
		if !strings.HasPrefix(key, "managed/") || rec.State != "completed" || strings.HasSuffix(key, "/intent") {
			continue
		}
		var original library.Revision
		if json.Unmarshal(rec.Result, &original) != nil || !identity.Valid(original.Asset) || original.Sequence != 1 || key != "managed/"+identity.Text(original.Asset) {
			continue
		}
		p, err := i.verifyIntent(rec, records[key+"/intent"], original.Asset, project)
		if err != nil || p.Device != st.Dev || p.Inode != st.Ino || original.Observation.Location != p.Location || original.Observation.SHA256 != p.SHA256 || original.Observation.Size != p.Size {
			continue
		}
		history := i.registry.ExclusiveHistory(project, p.Location)
		if !verifiedHistory(records, project, original, history) {
			continue
		}
		choice := ownerAsset{ID: fmt.Sprintf("%x", original.Asset), Root: id, Path: p.Location.RelativePath}
		allowed := true
		for _, rule := range m.Permissions.Assets {
			if rule.ID == choice.ID || rule.Root == choice.Root && rule.Path == choice.Path {
				if rule.ID != choice.ID || rule.Root != choice.Root || rule.Path != choice.Path || !slices.Contains(rule.Operations, "inspect") {
					allowed = false
					break
				}
			}
		}
		if allowed {
			choices = append(choices, choice)
		}
	}
	slices.SortFunc(choices, func(a, b ownerAsset) int {
		if n := strings.Compare(filepath.Base(a.Path), filepath.Base(b.Path)); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return choices, m.version, nil
}
