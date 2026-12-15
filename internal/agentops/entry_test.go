package agentops

import (
	"strings"
	"testing"
	"time"
)

func testEntryInputs() (ProjectSnapshot, EntryRequest, RoleDefinition, AdapterDescriptor) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	instruction := SourceRef{ID: "instructions-main", Kind: "instruction", Locator: "records/AGENTS.md", Version: "git:abc123", Digest: strings.Repeat("a", 64)}
	card := SourceRef{ID: "start-card", Kind: "start_card", Locator: "records/START_HERE.md", Version: "git:def456"}
	routeSource := SourceRef{ID: "route-implementation", Kind: "route", Locator: "records/routes/implementation.md", Version: "git:route1"}
	decision := SourceRef{ID: "decision-1", Kind: "decision", Locator: "records/decisions/ADR-1.md", Version: "git:decision1", Status: "accepted", AppliesTo: []string{"implementation"}}
	question := SourceRef{ID: "question-1", Kind: "open_question", Locator: "records/questions/Q-1.md", Version: "git:q1", Status: "open", AppliesTo: []string{"*"}}
	unrelated := SourceRef{ID: "decision-other", Kind: "decision", Locator: "records/decisions/ADR-other.md", Version: "git:other", Status: "accepted", AppliesTo: []string{"design"}}
	unscoped := SourceRef{ID: "decision-unscoped", Kind: "decision", Locator: "records/decisions/ADR-unscoped.md", Version: "git:unscoped", Status: "accepted"}
	required := SourceRef{ID: "task-source", Kind: "task_context", Locator: "records/tasks/T-1.md", Version: "git:task1"}
	newHandoff := SourceRef{ID: "handoff-new", Kind: "handoff", Locator: "records/handoffs/H-2.md", Version: "git:h2"}
	oldHandoff := SourceRef{ID: "handoff-old", Kind: "handoff", Locator: "records/handoffs/H-1.md", Version: "git:h1"}
	unrelatedHandoff := SourceRef{ID: "handoff-other", Kind: "handoff", Locator: "records/handoffs/H-other.md", Version: "git:h-other"}
	project := ProjectSnapshot{
		ProjectID:    "project-1",
		Instructions: []InstructionSource{{Source: instruction, Scope: "project"}},
		StartCard:    &StartCard{Source: card, BuiltAt: now.Add(-2 * time.Hour), BuiltFrom: []VersionStamp{{SourceID: decision.ID, Version: "git:decision1"}}},
		Routes:       []RouteDefinition{{Source: routeSource, TaskType: "implementation", NextStep: "Inspect the implementation route and complete its first task", RequiredSourceIDs: []string{required.ID}, RequiredEvidence: []string{"tests"}, StopConditions: []string{"missing authority"}}},
		Handoffs: []HandoffReference{
			{Source: oldHandoff, TaskID: "task-1", CreatedAt: now.Add(-3 * time.Hour)},
			{Source: newHandoff, TaskID: "task-1", CreatedAt: now.Add(-time.Hour)},
			{Source: unrelatedHandoff, TaskID: "task-other", CreatedAt: now.Add(-30 * time.Minute)},
		},
		Sources:      []SourceRef{decision, question, unrelated, unscoped, required},
		Repositories: []RepositoryObservation{{RepositoryID: "repo-1", State: "dirty", Branch: "work", HeadCommit: "abc123", FetchState: "offline", ObservedAt: now, Dirty: true}},
	}
	request := EntryRequest{
		ProjectID: "project-1", TaskID: "task-1", TaskType: "implementation", Objective: "Implement the requested slice",
		RoleID: "developer", AdapterID: "local-cli", Mode: TaskModeNew, RequestedCapability: CapabilityWriter, RequestedAt: now,
	}
	role := RoleDefinition{ID: "developer", Version: "2", SupportedTaskTypes: []string{"implementation"}}
	adapter := AdapterDescriptor{ID: "local-cli", Version: "1.4", Provider: "local", Runtime: "command", ExecutionLocation: ExecutionLocalProcess, ModelBoundary: ModelBoundaryLocalRequired, SupportedRoles: []string{"developer"}, SupportedCapabilities: []CapabilityLevel{CapabilityReadOnly, CapabilityWriter}, Conformance: ConformancePassed}
	return project, request, role, adapter
}

func TestBuildEntryPackSelectsMinimalProjectContext(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateEntryPack(pack); err != nil {
		t.Fatal(err)
	}
	if len(pack.Instructions) != 1 || pack.StartCard.Source.ID != "start-card" {
		t.Fatalf("entry instructions/card missing: %#v", pack)
	}
	if len(pack.Handoffs) != 1 || pack.Handoffs[0].Source.ID != "handoff-new" {
		t.Fatalf("newer handoff selection incorrect: %#v", pack.Handoffs)
	}
	selected := map[string]bool{}
	for _, item := range pack.ContextSources {
		selected[item.Source.ID] = true
	}
	for _, id := range []string{"route-implementation", "task-source", "decision-1", "question-1"} {
		if !selected[id] {
			t.Fatalf("expected source %q in entry context: %#v", id, pack.ContextSources)
		}
	}
	if selected["decision-other"] || selected["decision-unscoped"] || selected["handoff-old"] || selected["handoff-other"] {
		t.Fatal("unrelated/unscoped decision or unrelated/stale handoff was loaded")
	}
	if len(pack.StaleReferences) != 0 {
		t.Fatalf("fresh fixture unexpectedly contains stale sources: %#v", pack.StaleReferences)
	}
	if len(pack.Repositories) != 1 || !pack.Repositories[0].Dirty {
		t.Fatal("repository observation not carried into entry pack")
	}
	if !strings.Contains(pack.PermissionNote, "grants no permission") || !strings.Contains(pack.SandboxNote, "must remain blocked") {
		t.Fatal("entry pack overstates capability or local sandbox enforcement")
	}
}

func TestBuildEntryPackDetectsStaleSourceVersion(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	project.StartCard.BuiltFrom[0].Version = "git:decision0"
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.StaleReferences) != 1 || pack.StaleReferences[0].SourceID != "decision-1" {
		t.Fatalf("stale source detection incorrect: %#v", pack.StaleReferences)
	}
}

func TestBuildEntryPackRequiresExplicitContinuationHandoff(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	request.Mode = TaskModeContinue
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected missing continuation handoff to fail")
	}
	request.ContinuationHandoffID = "handoff-old"
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range pack.Handoffs {
		if h.Source.ID == "handoff-old" {
			found = true
		}
	}
	if !found {
		t.Fatal("explicit continuation handoff not loaded")
	}
}

func TestEntryPackDigestDetectsMutation(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	pack.Objective = "silently changed"
	if err := ValidateEntryPack(pack); err == nil {
		t.Fatal("expected digest mismatch after mutation")
	}
}

func TestBuildEntryPackRejectsAmbiguousOrUnsupportedContext(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	project.Routes = append(project.Routes, project.Routes[0])
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected ambiguous route rejection")
	}

	project, request, role, adapter = testEntryInputs()
	project.Routes[0].RequiredSourceIDs = []string{"missing"}
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected missing required source rejection")
	}

	project, request, role, adapter = testEntryInputs()
	adapter.Conformance = ConformanceUntested
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected untested adapter rejection")
	}

	project, request, role, adapter = testEntryInputs()
	adapter.ModelBoundary = ModelBoundaryRemote
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected local/remote boundary mismatch rejection")
	}

	project, request, role, adapter = testEntryInputs()
	role.SupportedTaskTypes = []string{"design"}
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected unsupported role/task rejection")
	}
}

func TestBuildEntryPackLabelsRemoteInferenceAsExternal(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	adapter.ExecutionLocation = ExecutionRemoteAPI
	adapter.ModelBoundary = ModelBoundaryRemote
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if pack.ModelBoundary != ModelBoundaryRemote || !strings.Contains(pack.SandboxNote, "outside local OS isolation") {
		t.Fatalf("remote boundary was misrepresented: %#v", pack)
	}
}

func TestBuildEntryPackRejectsUnsupportedAdapterCapability(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	request.RequestedCapability = CapabilityWorkshop
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected unsupported adapter capability to be rejected")
	}
}

func TestBuildEntryPackDoesNotLoadNewerHandoffsForOtherTasks(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	pack, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	for _, handoff := range pack.Handoffs {
		if handoff.Source.ID == "handoff-other" {
			t.Fatal("newer handoff for a different task was loaded")
		}
	}
}

func TestBuildEntryPackRejectsContinuationForDifferentTask(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	request.Mode = TaskModeContinue
	request.ContinuationHandoffID = "handoff-old"
	project.Handoffs[0].TaskID = "task-other"
	if _, err := BuildEntryPack(project, request, role, adapter); err == nil {
		t.Fatal("expected continuation handoff for another task to be rejected")
	}
}

func TestBuildEntryPackIsReproducibleForTheSameSnapshot(t *testing.T) {
	project, request, role, adapter := testEntryInputs()
	first, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildEntryPack(project, request, role, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if first.PackID != second.PackID || first.Digest != second.Digest {
		t.Fatalf("same project snapshot produced different entry packs: %s != %s", first.Digest, second.Digest)
	}
}
