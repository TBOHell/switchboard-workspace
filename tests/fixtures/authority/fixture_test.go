package authority

import (
	"encoding/json"
	"os"
	"testing"
)

type fixture struct {
	FixtureOnly bool              `json:"fixture_only"`
	ProjectID   string            `json:"project_id"`
	Authorities []authorityRecord `json:"authorities"`
}
type authorityRecord struct {
	InformationType string `json:"information_type"`
	AuthorityKind   string `json:"authority_kind"`
	RevisionSource  string `json:"revision_source"`
	Rebuildable     bool   `json:"rebuildable"`
}

func TestMixedProjectAuthorityFixture(t *testing.T) {
	data, err := os.ReadFile("mixed-project.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if !f.FixtureOnly || f.ProjectID == "" {
		t.Fatal("fixture must be explicitly non-canonical and identified")
	}
	got := map[string]authorityRecord{}
	for _, record := range f.Authorities {
		if record.InformationType == "" || record.AuthorityKind == "" || record.RevisionSource == "" {
			t.Fatalf("incomplete authority record: %#v", record)
		}
		if _, exists := got[record.InformationType]; exists {
			t.Fatalf("duplicate information type: %s", record.InformationType)
		}
		got[record.InformationType] = record
	}
	want := map[string]string{
		"source_code":      "git_repository",
		"non_git_asset":    "referenced_asset_root",
		"project_decision": "project_record_file",
		"search_index":     "derived_index",
	}
	if len(got) != len(want) {
		t.Fatalf("authority classes = %d, want %d", len(got), len(want))
	}
	for infoType, authorityKind := range want {
		if got[infoType].AuthorityKind != authorityKind {
			t.Fatalf("%s authority = %q, want %q", infoType, got[infoType].AuthorityKind, authorityKind)
		}
	}
	if !got["search_index"].Rebuildable {
		t.Fatal("derived search index must be marked rebuildable")
	}
}
