//go:build rehearsal || sqlite_trial

package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/safefile"
)

// Links are owner organization only. A project reference does not grant
// access, change the owning project or make a physical copy.
type labGroup struct{ Kind, Name, Asset string }
type labViews struct {
	Projects map[string]string
	Tags     []string
	Links    []labGroup
}

func labName(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && len(s) <= 72 && !strings.ContainsAny(s, "/\\") && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

func labOrganize(dir string, choices []ownerAsset, action string, request string) (labViews, error) {
	var out labViews
	projects, err := loadProjects(dir)
	if err != nil {
		return out, err
	}
	out.Projects = map[string]string{"Project P": "p"}
	for id, m := range projects {
		if strings.HasPrefix(id, "lab-") && m.Project.State == "active" && labName(m.Project.Name) {
			if _, exists := out.Projects[m.Project.Name]; exists {
				return out, ErrNotAuthorized
			}
			out.Projects[m.Project.Name] = id
		}
	}
	allowed := map[string]bool{}
	for _, a := range choices {
		allowed[a.ID] = true
	}
	j, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "organization.jsonl"))
	if err != nil {
		return out, err
	}
	records, err := j.Snapshot()
	if err != nil {
		return out, err
	}
	tags := map[string]bool{}
	for key, rec := range records {
		var g labGroup
		if rec.State != "completed" || rec.RequestDigest != journal.Digest(rec.Result) || key != rec.RequestDigest || json.Unmarshal(rec.Result, &g) != nil || !labName(g.Name) {
			return out, ErrNotAuthorized
		}
		if allowed[g.Asset] && g.Kind == "tag" && !tags[g.Name] {
			tags[g.Name] = true
			out.Tags = append(out.Tags, g.Name)
		}
		if allowed[g.Asset] {
			out.Links = append(out.Links, g)
		}
	}
	if action == "views" {
		return out, nil
	}
	var g labGroup
	if json.Unmarshal([]byte(request), &g) != nil || !labName(g.Name) {
		return out, ErrNotAuthorized
	}
	switch action {
	case "new-project":
		for name := range out.Projects {
			if strings.EqualFold(g.Name, name) {
				return out, ErrNotAuthorized
			}
		}
		uuid, err := identity.New()
		if err != nil {
			return out, err
		}
		id := "lab-" + identity.Text(uuid)
		doc := map[string]any{
			"schema_version": "0.1", "project": map[string]string{"id": id, "name": g.Name, "state": "active", "purpose": "Concept Lab project"},
			"instructions": []any{}, "records": []any{}, "repositories": []any{}, "asset_roots": []any{}, "roles": []any{},
			"knowledge": map[string]any{"indexing_enabled": false}, "permissions": map[string]string{"default_network": "deny"},
			"gateway": map[string]any{"default": "deny", "destinations": []any{}}, "backup": map[string]any{}, "publication": map[string]any{},
		}
		raw, err := json.Marshal(doc)
		if err != nil {
			return out, err
		}
		if _, err = parseManifest(id, raw); err != nil {
			return out, err
		}
		path := filepath.Join(dir, id)
		if err = os.Mkdir(path, 0700); err != nil {
			return out, err
		}
		return out, safefile.Write(filepath.Join(path, "project.json"), raw, 0600)
	case "organize":
		if !allowed[g.Asset] || (g.Kind != "tag" && g.Kind != "project") {
			return out, ErrNotAuthorized
		}
		if g.Kind == "project" {
			id, ok := out.Projects[g.Name]
			if !ok || id == "p" {
				return out, ErrNotAuthorized
			}
			g.Name = id
		}
		raw, _ := json.Marshal(g)
		key := journal.Digest(raw)
		if _, ok := records[key]; ok {
			return out, nil
		}
		if _, fresh, err := j.Begin(key, key); err != nil || !fresh {
			return out, ErrNotAuthorized
		}
		_, err = j.Complete(key, raw)
		return out, err
	}
	return out, ErrNotAuthorized
}
