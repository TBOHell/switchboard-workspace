package agentops

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func validHandoffFixture() Handoff {
	return Handoff{
		SchemaVersion: HandoffSchemaVersion,
		HandoffID:     "handoff-1", ProjectID: "project-1", TaskID: "task-1",
		CreatedAt:       time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		Actor:           HandoffActor{Kind: "managed_agent", ID: "agent-session-1", RoleID: "developer", AdapterID: "adapter-x", AdapterVersion: "1"},
		Objective:       "Implement M1 entry planning",
		Completed:       []string{"Added context plan"},
		SourceVersions:  []VersionStamp{{SourceID: "source-1", Version: "git:abc", Digest: strings.Repeat("a", 64)}},
		RepositoryState: []HandoffRepositoryState{{RepositoryID: "repo-1", HeadCommit: "abc123", WorktreeState: "clean"}},
		Evidence:        []string{"go test ./internal/agentops"},
		OpenQuestions:   []string{"Which manifest storage format will be approved?"},
		NextAction:      "Implement read-only repository inspection",
	}
}

func TestDecodeHandoffStrictAndValidatesSemantics(t *testing.T) {
	want := validHandoffFixture()
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeHandoff(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.HandoffID != want.HandoffID || got.NextAction != want.NextAction {
		t.Fatalf("decoded handoff mismatch: %#v", got)
	}
	if digest, err := got.Digest(); err != nil || len(digest) != 64 {
		t.Fatalf("handoff digest: %q %v", digest, err)
	}
}

func TestDecodeHandoffRejectsUnknownFieldsAndTrailingValues(t *testing.T) {
	data := []byte(`{"schema_version":"0.1","unexpected":true}`)
	if _, err := DecodeHandoff(data); err == nil {
		t.Fatal("expected unknown field rejection")
	}
	valid, _ := json.Marshal(validHandoffFixture())
	if _, err := DecodeHandoff(append(valid, []byte("{}")...)); err == nil {
		t.Fatal("expected trailing JSON rejection")
	}
}

func TestValidateHandoffRejectsAmbiguousOrMalformedRecords(t *testing.T) {
	h := validHandoffFixture()
	h.SourceVersions = append(h.SourceVersions, h.SourceVersions[0])
	if err := ValidateHandoff(h); err == nil {
		t.Fatal("expected duplicate source version rejection")
	}

	h = validHandoffFixture()
	h.RepositoryState = append(h.RepositoryState, h.RepositoryState[0])
	if err := ValidateHandoff(h); err == nil {
		t.Fatal("expected duplicate repository state rejection")
	}

	h = validHandoffFixture()
	h.Actor.Kind = "provider"
	if err := ValidateHandoff(h); err == nil {
		t.Fatal("expected unsupported actor rejection")
	}

	h = validHandoffFixture()
	h.Tests = []HandoffTest{{TestID: "unit", Result: "green"}}
	if err := ValidateHandoff(h); err == nil {
		t.Fatal("expected unsupported test result rejection")
	}
}

func TestDecodeHandoffEnforcesSizeLimit(t *testing.T) {
	if _, err := DecodeHandoff(make([]byte, MaxHandoffBytes+1)); err == nil {
		t.Fatal("expected oversized handoff rejection")
	}
}

func TestDecodeHandoffRequiresSchemaFieldsAndArrayTypes(t *testing.T) {
	data, err := json.Marshal(validHandoffFixture())
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "evidence")
	missing, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeHandoff(missing); err == nil {
		t.Fatal("expected missing required evidence field to be rejected")
	}

	fields["evidence"] = json.RawMessage("null")
	nullArray, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeHandoff(nullArray); err == nil {
		t.Fatal("expected null evidence array to be rejected")
	}
}


func TestHandoffDigestCanonicalizesEquivalentTimestampOffsets(t *testing.T) {
	h := validHandoffFixture()
	first, err := h.Digest()
	if err != nil {
		t.Fatal(err)
	}
	zone := time.FixedZone("test-offset", 5*60*60)
	h.CreatedAt = h.CreatedAt.In(zone)
	fetchTime := time.Date(2026, 12, 14, 12, 30, 0, 0, time.UTC)
	h.RepositoryState[0].FetchTime = &fetchTime
	second, err := h.Digest()
	if err != nil {
		t.Fatal(err)
	}
	fetchTimeInOffset := fetchTime.In(zone)
	h.RepositoryState[0].FetchTime = &fetchTimeInOffset
	third, err := h.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if first != second || first != third {
		t.Fatalf("equivalent instants must produce canonical digests: %s %s %s", first, second, third)
	}
}
