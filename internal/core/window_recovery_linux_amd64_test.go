//go:build rehearsal

package core

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/TBOHell/switchboard-workspace/internal/library"

	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

// Only the private rehearsal folder has this exact layout. Never infer
// authority from directory names or inspect unregistered document bytes.
// Keep completed selections available, but stop additional imports if a
// pending operation, missing receipt or unexpected entry needs review.
func (i intake) windowImportReady(project string, choices []ownerAsset) bool {
	root, err := staging.OpenManagedRoot(i.target.Path)
	if err != nil {
		return false
	}
	defer root.Close()
	records, err := i.log.Snapshot()
	if err != nil {
		return false
	}
	expected := make(map[string]bool, len(choices))
	for _, choice := range choices {
		history := i.registry.ExclusiveHistory(project, library.Location{RootID: choice.Root, RelativePath: choice.Path})
		if len(history) == 0 || !verifiedHistory(records, project, history[0], history) {
			return false
		}
		for _, old := range history[:len(history)-1] {
			delete(records, editKey(old))
		}
		folder, _, ok := strings.Cut(choice.Path, "/")
		if !ok || expected[folder] {
			return false
		}
		expected[folder] = true
	}
	// Each managed copy has exactly two completed journal keys.
	if len(records) != 2*len(expected) {
		return false
	}
	for key, record := range records {
		folder, ok := strings.CutPrefix(key, "managed/")
		if !ok || record.State != "completed" || !expected[strings.TrimSuffix(folder, "/intent")] {
			return false
		}
	}
	entries, err := root.ReadDir(-1)
	if err != nil || len(entries) != len(expected) {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() || !expected[e.Name()] {
			return false
		}
	}
	return true
}

// Logical bytes for registered versions and the fixed preview record set.
// Never open document contents or enumerate unrelated files for this display.
type windowStorage struct {
	Documents, Records int64
}

func (i intake) windowStorage(project string, choices []ownerAsset) *windowStorage {
	home := os.Getenv("SB_PREVIEW_HOME")
	if home == "" || filepath.Join(home, "Library") != i.target.Path {
		return nil
	}
	var usage windowStorage
	for _, choice := range choices {
		rev, ok := i.registry.Current(project, library.Location{RootID: choice.Root, RelativePath: choice.Path})
		if !ok {
			return nil
		}
		usage.Documents += rev.Observation.Size
	}
	records := []string{"catalog.db", "catalog.db-wal", "catalog.db-shm", "private/import.jsonl", "private/organization.jsonl", "private/summaries.jsonl"}
	projects, err := loadProjects(filepath.Join(home, "projects"))
	if err != nil {
		return nil
	}
	for id := range projects {
		records = append(records, filepath.Join("projects", id, "project.json"))
	}
	for _, name := range records {
		path := filepath.Join(home, name)
		parent := filepath.Dir(path)
		if real, err := filepath.EvalSymlinks(parent); err != nil || real != parent {
			return nil
		}
		info, err := os.Lstat(path)
		if os.IsNotExist(err) && (name == "private/summaries.jsonl" || name == "private/organization.jsonl" || name == "catalog.db-wal" || name == "catalog.db-shm" || name == "private/import.jsonl" && len(choices) == 0) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		usage.Records += info.Size()
	}
	return &usage
}
