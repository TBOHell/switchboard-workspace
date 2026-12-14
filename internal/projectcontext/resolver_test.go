package projectcontext

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

func TestResolveBuildsSnapshotForEntryPackWithoutManifestFormat(t *testing.T) {
	root := privateTestDir(t, filepath.Join(t.TempDir(), "project"))
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	files := map[string]string{
		"records/AGENTS.md":                "# Instructions\nUse the local project context.\n",
		"records/START_HERE.md":            "# Current state\nImplementation task is active.\n",
		"records/routes/implementation.md": "# Implementation route\n",
		"records/decisions/ADR-1.md":       "# Accepted decision\n",
		"records/questions/Q-1.md":         "# Open question\n",
		"records/tasks/T-1.md":             "# Task context\n",
	}
	for relative, content := range files {
		full := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	loader, err := projectrecords.NewLoader([]projectrecords.Root{{ID: "project-records", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()

	decision, err := loader.Load(context.Background(), projectrecords.SourceDeclaration{
		ID: "decision-1", Kind: "decision", RootID: "project-records", RelativePath: "records/decisions/ADR-1.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	handoff := agentops.Handoff{
		SchemaVersion: agentops.HandoffSchemaVersion,
		HandoffID:     "handoff-1", ProjectID: "project-1", TaskID: "task-1",
		CreatedAt:       now.Add(-time.Hour),
		Actor:           agentops.HandoffActor{Kind: "managed_agent", ID: "session-1", RoleID: "developer", AdapterID: "local-adapter", AdapterVersion: "1"},
		Objective:       "Continue the implementation task",
		Completed:       []string{},
		SourceVersions:  []agentops.VersionStamp{{SourceID: decision.ID, Version: "git:decision-abc123", Digest: decision.Digest}},
		RepositoryState: []agentops.HandoffRepositoryState{},
		Evidence:        []string{},
		OpenQuestions:   []string{},
		NextAction:      "Validate the next implementation slice",
	}
	handoffBytes, err := json.Marshal(handoff)
	if err != nil {
		t.Fatal(err)
	}
	handoffPath := filepath.Join(root, "records", "handoffs", "H-1.json")
	if err := os.MkdirAll(filepath.Dir(handoffPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(handoffPath, handoffBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	declaration := Declaration{
		ProjectID: "project-1",
		Sources: []SourceMetadata{
			{Declaration: projectrecords.SourceDeclaration{ID: "instructions-1", Kind: "instruction", RootID: "project-records", RelativePath: "records/AGENTS.md"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "start-card-1", Kind: "start_card", RootID: "project-records", RelativePath: "records/START_HERE.md"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "route-1", Kind: "route", RootID: "project-records", RelativePath: "records/routes/implementation.md"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "decision-1", Kind: "decision", RootID: "project-records", RelativePath: "records/decisions/ADR-1.md"}, AuthorityVersion: "git:decision-abc123", Status: "accepted", AppliesTo: []string{"implementation"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "question-1", Kind: "open_question", RootID: "project-records", RelativePath: "records/questions/Q-1.md"}, Status: "open", AppliesTo: []string{"*"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "task-1-context", Kind: "task_context", RootID: "project-records", RelativePath: "records/tasks/T-1.md"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "handoff-1", Kind: "handoff", RootID: "project-records", RelativePath: "records/handoffs/H-1.json"}},
		},
		Instructions: []InstructionBinding{{SourceID: "instructions-1", Scope: "project"}},
		StartCard: StartCardBinding{
			SourceID:  "start-card-1",
			BuiltAt:   now.Add(-2 * time.Hour),
			BuiltFrom: []agentops.VersionStamp{{SourceID: decision.ID, Version: "git:decision-abc123", Digest: decision.Digest}},
		},
		Routes: []RouteBinding{{
			SourceID: "route-1", TaskType: "implementation", NextStep: "Inspect the implementation route",
			RequiredSourceIDs: []string{"task-1-context"},
			RequiredEvidence:  []string{"tests"},
			StopConditions:    []string{"missing authority"},
		}},
		Handoffs: []HandoffBinding{{SourceID: "handoff-1"}},
	}

	resolved, err := Resolve(context.Background(), loader, declaration)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Records) != len(declaration.Sources) || len(resolved.Contents) != len(declaration.Sources) {
		t.Fatalf("resolved record count mismatch: records=%d contents=%d", len(resolved.Records), len(resolved.Contents))
	}
	if len(resolved.Snapshot.Instructions) != 1 || resolved.Snapshot.StartCard == nil ||
		len(resolved.Snapshot.Routes) != 1 || len(resolved.Snapshot.Handoffs) != 1 {
		t.Fatalf("incomplete resolved project snapshot: %#v", resolved.Snapshot)
	}
	if string(resolved.Contents["instructions-1"]) != files["records/AGENTS.md"] {
		t.Fatal("resolved source content does not match the explicit declaration")
	}
	var decisionRef agentops.SourceRef
	for _, source := range resolved.Snapshot.Sources {
		if source.ID == "decision-1" {
			decisionRef = source
		}
	}
	if decisionRef.Version != "git:decision-abc123" || decisionRef.Digest != decision.Digest {
		t.Fatalf("authority revision and content digest were conflated: %#v", decisionRef)
	}
	request := agentops.EntryRequest{
		ProjectID: "project-1", TaskID: "task-1", TaskType: "implementation", Objective: "Continue implementation",
		RoleID: "developer", AdapterID: "local-adapter", Mode: agentops.TaskModeContinue,
		RequestedCapability: agentops.CapabilityWriter, ContinuationHandoffID: "handoff-1", RequestedAt: now,
	}
	role := agentops.RoleDefinition{ID: "developer", Version: "1", SupportedTaskTypes: []string{"implementation"}}
	adapter := agentops.AdapterDescriptor{
		ID: "local-adapter", Version: "1", Provider: "local", Runtime: "test",
		ExecutionLocation: agentops.ExecutionLocalProcess, ModelBoundary: agentops.ModelBoundaryLocalRequired,
		SupportedRoles: []string{"developer"}, SupportedCapabilities: []agentops.CapabilityLevel{agentops.CapabilityWriter},
		Conformance: agentops.ConformancePassed,
	}
	pack, err := agentops.BuildEntryPack(resolved.Snapshot, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if err := agentops.ValidateEntryPack(pack); err != nil {
		t.Fatal(err)
	}
	if pack.StartCard.Source.ID != "start-card-1" || len(pack.Handoffs) != 1 || pack.Handoffs[0].Source.ID != "handoff-1" {
		t.Fatalf("entry pack did not carry resolved project context: %#v", pack)
	}
}

func TestResolveFailsClosedForStaleOrUnboundSources(t *testing.T) {
	root := privateTestDir(t, filepath.Join(t.TempDir(), "project"))
	path := filepath.Join(root, "record.md")
	if err := os.WriteFile(path, []byte("current"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := projectrecords.NewLoader([]projectrecords.Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()

	stale := Declaration{
		ProjectID: "project-1",
		Sources: []SourceMetadata{{Declaration: projectrecords.SourceDeclaration{
			ID: "instruction-1", Kind: "instruction", RootID: "project", RelativePath: "record.md",
			ExpectedVersion: "sha256:" + strings.Repeat("0", 64),
		}}},
	}
	if resolved, err := Resolve(context.Background(), loader, stale); !errors.Is(err, projectrecords.ErrStaleSource) || len(resolved.Records) != 0 {
		t.Fatalf("stale context did not fail closed: %#v %v", resolved, err)
	}

	unbound := Declaration{
		ProjectID: "project-1",
		Sources: []SourceMetadata{{Declaration: projectrecords.SourceDeclaration{
			ID: "instruction-1", Kind: "instruction", RootID: "project", RelativePath: "record.md",
		}}},
	}
	if _, err := Resolve(context.Background(), loader, unbound); err == nil {
		t.Fatal("expected unbound declared source to be rejected")
	}
}

func TestResolveRejectsHandoffFromAnotherProject(t *testing.T) {
	root := privateTestDir(t, filepath.Join(t.TempDir(), "project"))
	now := time.Now().UTC()
	handoff := agentops.Handoff{
		SchemaVersion: agentops.HandoffSchemaVersion, HandoffID: "handoff-1", ProjectID: "different-project", TaskID: "task-1",
		CreatedAt: now, Actor: agentops.HandoffActor{Kind: "managed_agent", ID: "session-1", RoleID: "developer", AdapterID: "local-adapter", AdapterVersion: "1"}, Objective: "objective",
		Completed: []string{}, SourceVersions: []agentops.VersionStamp{{SourceID: "source", Version: "sha256:" + strings.Repeat("a", 64)}},
		RepositoryState: []agentops.HandoffRepositoryState{}, Evidence: []string{}, OpenQuestions: []string{}, NextAction: "next",
	}
	data, err := json.Marshal(handoff)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "handoff.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "start.md"), []byte("current state"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := projectrecords.NewLoader([]projectrecords.Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	declaration := Declaration{
		ProjectID: "project-1",
		Sources: []SourceMetadata{
			{Declaration: projectrecords.SourceDeclaration{ID: "start-card", Kind: "start_card", RootID: "project", RelativePath: "start.md"}},
			{Declaration: projectrecords.SourceDeclaration{ID: "handoff-1", Kind: "handoff", RootID: "project", RelativePath: "handoff.json"}},
		},
		StartCard: StartCardBinding{
			SourceID: "start-card", BuiltAt: now.Add(-time.Hour),
			BuiltFrom: []agentops.VersionStamp{{SourceID: "unknown-source", Version: "sha256:" + strings.Repeat("a", 64)}},
		},
		Handoffs: []HandoffBinding{{SourceID: "handoff-1"}},
	}
	if _, err := Resolve(context.Background(), loader, declaration); err == nil {
		t.Fatal("expected cross-project handoff to be rejected")
	}
}

func TestResolveRejectsAuthorityVersionWithWhitespace(t *testing.T) {
	root := privateTestDir(t, filepath.Join(t.TempDir(), "project"))
	if err := os.WriteFile(filepath.Join(root, "decision.md"), []byte("decision"), 0o600); err != nil {
		t.Fatal(err)
	}
	loader, err := projectrecords.NewLoader([]projectrecords.Root{{ID: "project", Path: root}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	declaration := Declaration{
		ProjectID: "project-1",
		Sources: []SourceMetadata{{
			Declaration:      projectrecords.SourceDeclaration{ID: "decision-1", Kind: "decision", RootID: "project", RelativePath: "decision.md"},
			AuthorityVersion: " git:abc ",
			Status:           "accepted",
			AppliesTo:        []string{"*"},
		}},
	}
	if _, err := Resolve(context.Background(), loader, declaration); err == nil {
		t.Fatal("expected non-canonical authority version to be rejected")
	}
}

func privateTestDir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}
