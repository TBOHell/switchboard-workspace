// Package agentops contains provider-independent project and agent workflow contracts.
// It plans context and validates records; it does not enforce OS sandboxing or grant permissions.
package agentops

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
)

const EntryPackSchemaVersion = "0.1"

type CapabilityLevel string

const (
	CapabilityReadOnly CapabilityLevel = "read_only"
	CapabilityWriter   CapabilityLevel = "writer"
	CapabilityWorkshop CapabilityLevel = "workshop"
)

type TaskMode string

const (
	TaskModeNew      TaskMode = "new"
	TaskModeContinue TaskMode = "continue"
	TaskModeReview   TaskMode = "review"
)

type ExecutionLocation string

const (
	ExecutionLocalProcess     ExecutionLocation = "local_process"
	ExecutionLocalModel       ExecutionLocation = "local_model_service"
	ExecutionRemoteAPI        ExecutionLocation = "remote_api"
	ExecutionExternalPlatform ExecutionLocation = "external_platform"
)

type ModelBoundary string

const (
	ModelBoundaryLocalRequired ModelBoundary = "local_boundary_required"
	ModelBoundaryLocalVerified ModelBoundary = "local_sandbox_verified"
	ModelBoundaryRemote        ModelBoundary = "remote_external"
	ModelBoundaryUnknown       ModelBoundary = "unknown"
)

type ConformanceState string

const (
	ConformancePassed   ConformanceState = "passed"
	ConformanceLimited  ConformanceState = "limited"
	ConformanceUntested ConformanceState = "untested"
	ConformanceFailed   ConformanceState = "failed"
)

// RoleDefinition describes a work configuration, not a permission set.
type RoleDefinition struct {
	ID                 string   `json:"id"`
	Version            string   `json:"version"`
	SupportedTaskTypes []string `json:"supported_task_types"`
}

// AdapterDescriptor describes a provider/runtime integration independently of its role.
type AdapterDescriptor struct {
	ID                    string            `json:"id"`
	Version               string            `json:"version"`
	Provider              string            `json:"provider"`
	Runtime               string            `json:"runtime"`
	ExecutionLocation     ExecutionLocation `json:"execution_location"`
	ModelBoundary         ModelBoundary     `json:"model_boundary"`
	SupportedRoles        []string          `json:"supported_roles"`
	SupportedCapabilities []CapabilityLevel `json:"supported_capabilities"`
	Conformance           ConformanceState  `json:"conformance"`
	Limitations           []string          `json:"limitations,omitempty"`
}

// EntryRequest contains the user/task choice that initiates project entry.
type EntryRequest struct {
	ProjectID             string          `json:"project_id"`
	TaskID                string          `json:"task_id"`
	TaskType              string          `json:"task_type"`
	Objective             string          `json:"objective"`
	RoleID                string          `json:"role_id"`
	AdapterID             string          `json:"adapter_id"`
	Mode                  TaskMode        `json:"mode"`
	RequestedCapability   CapabilityLevel `json:"requested_capability"`
	ContinuationHandoffID string          `json:"continuation_handoff_id,omitempty"`
	RequestedAt           time.Time       `json:"requested_at"`
}

// SourceRef identifies a source without copying or taking ownership of its contents.
type SourceRef struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Locator   string    `json:"locator"`
	Version   string    `json:"version"`
	Digest    string    `json:"digest,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	AppliesTo []string  `json:"applies_to,omitempty"`
	Status    string    `json:"status,omitempty"`
}

type InstructionSource struct {
	Source SourceRef `json:"source"`
	Scope  string    `json:"scope"`
}

type VersionStamp struct {
	SourceID string `json:"source_id"`
	Version  string `json:"version"`
	Digest   string `json:"digest,omitempty"`
}

type StartCard struct {
	Source    SourceRef      `json:"source"`
	BuiltAt   time.Time      `json:"built_at"`
	BuiltFrom []VersionStamp `json:"built_from"`
}

type RouteDefinition struct {
	Source            SourceRef `json:"source"`
	TaskType          string    `json:"task_type"`
	NextStep          string    `json:"next_step"`
	RequiredSourceIDs []string  `json:"required_source_ids,omitempty"`
	RequiredEvidence  []string  `json:"required_evidence,omitempty"`
	StopConditions    []string  `json:"stop_conditions,omitempty"`
}

type HandoffReference struct {
	Source     SourceRef      `json:"source"`
	TaskID     string         `json:"task_id"`
	CreatedAt  time.Time      `json:"created_at"`
	Supersedes []VersionStamp `json:"supersedes,omitempty"`
}

type RepositoryObservation struct {
	RepositoryID string     `json:"repository_id"`
	State        string     `json:"state"`
	Branch       string     `json:"branch,omitempty"`
	HeadCommit   string     `json:"head_commit,omitempty"`
	Upstream     string     `json:"upstream,omitempty"`
	FetchState   string     `json:"fetch_state"`
	ObservedAt   time.Time  `json:"observed_at"`
	LastFetchAt  *time.Time `json:"last_fetch_at,omitempty"`
	Dirty        bool       `json:"dirty"`
	Notes        []string   `json:"notes,omitempty"`
}

// ProjectSnapshot is the already-resolved, read-only view supplied by a project
// registry/source provider. It deliberately does not prescribe manifest storage.
type ProjectSnapshot struct {
	ProjectID    string                  `json:"project_id"`
	Instructions []InstructionSource     `json:"instructions"`
	StartCard    *StartCard              `json:"start_card"`
	Routes       []RouteDefinition       `json:"routes"`
	Handoffs     []HandoffReference      `json:"handoffs"`
	Sources      []SourceRef             `json:"sources"`
	Repositories []RepositoryObservation `json:"repositories"`
}

type ContextItem struct {
	Source  SourceRef `json:"source"`
	Reasons []string  `json:"reasons"`
}

type StaleReference struct {
	SourceID        string `json:"source_id"`
	ExpectedVersion string `json:"expected_version"`
	CurrentVersion  string `json:"current_version,omitempty"`
	ExpectedDigest  string `json:"expected_digest,omitempty"`
	CurrentDigest   string `json:"current_digest,omitempty"`
}

// EntryPack is an immutable-by-contract snapshot of the context supplied to a session.
// Digest detects accidental mutation; it is not a signature or authorization token.
type EntryPack struct {
	SchemaVersion       string                  `json:"schema_version"`
	PackID              string                  `json:"pack_id"`
	Digest              string                  `json:"digest"`
	CreatedAt           time.Time               `json:"created_at"`
	ProjectID           string                  `json:"project_id"`
	TaskID              string                  `json:"task_id"`
	TaskType            string                  `json:"task_type"`
	Objective           string                  `json:"objective"`
	Mode                TaskMode                `json:"mode"`
	RoleID              string                  `json:"role_id"`
	RoleVersion         string                  `json:"role_version"`
	AdapterID           string                  `json:"adapter_id"`
	AdapterVersion      string                  `json:"adapter_version"`
	AdapterConformance  ConformanceState        `json:"adapter_conformance"`
	AdapterLimitations  []string                `json:"adapter_limitations,omitempty"`
	AdapterCapabilities []CapabilityLevel       `json:"adapter_capabilities"`
	Provider            string                  `json:"provider"`
	Runtime             string                  `json:"runtime"`
	ExecutionLocation   ExecutionLocation       `json:"execution_location"`
	ModelBoundary       ModelBoundary           `json:"model_boundary"`
	RequestedCapability CapabilityLevel         `json:"requested_capability"`
	Route               SourceRef               `json:"route"`
	NextStep            string                  `json:"next_step"`
	StartCardBuiltAt    time.Time               `json:"start_card_built_at"`
	StartCardBuiltFrom  []VersionStamp          `json:"start_card_built_from"`
	Instructions        []ContextItem           `json:"instructions"`
	StartCard           ContextItem             `json:"start_card"`
	Handoffs            []ContextItem           `json:"handoffs"`
	ContextSources      []ContextItem           `json:"context_sources"`
	Repositories        []RepositoryObservation `json:"repositories"`
	StaleReferences     []StaleReference        `json:"stale_references"`
	RequiredEvidence    []string                `json:"required_evidence"`
	StopConditions      []string                `json:"stop_conditions"`
	ContinuationHandoff string                  `json:"continuation_handoff,omitempty"`
	PermissionNote      string                  `json:"permission_note"`
	SandboxNote         string                  `json:"sandbox_note"`
}

func BuildEntryPack(project ProjectSnapshot, request EntryRequest, role RoleDefinition, adapter AdapterDescriptor) (EntryPack, error) {
	if project.ProjectID == "" || request.ProjectID == "" || request.ProjectID != project.ProjectID {
		return EntryPack{}, errors.New("project identity is missing or does not match the resolved project")
	}
	if request.TaskID == "" || request.TaskType == "" || strings.TrimSpace(request.Objective) == "" {
		return EntryPack{}, errors.New("task ID, task type and objective are required")
	}
	if !request.Mode.valid() || !request.RequestedCapability.valid() {
		return EntryPack{}, errors.New("unsupported task mode or capability level")
	}
	if request.RequestedAt.IsZero() {
		return EntryPack{}, errors.New("request timestamp is required")
	}
	if role.ID == "" || role.Version == "" || request.RoleID != role.ID {
		return EntryPack{}, errors.New("role identity is missing or does not match the selected role")
	}
	if !containsOrWildcard(role.SupportedTaskTypes, request.TaskType) {
		return EntryPack{}, fmt.Errorf("role %q does not declare support for task type %q", role.ID, request.TaskType)
	}
	if adapter.ID == "" || adapter.Version == "" || adapter.Provider == "" || adapter.Runtime == "" || request.AdapterID != adapter.ID {
		return EntryPack{}, errors.New("adapter identity, provider and runtime are required and must match the selected adapter")
	}
	if !containsOrWildcard(adapter.SupportedRoles, role.ID) {
		return EntryPack{}, fmt.Errorf("adapter %q does not declare support for role %q", adapter.ID, role.ID)
	}
	if adapter.Conformance != ConformancePassed && adapter.Conformance != ConformanceLimited {
		return EntryPack{}, fmt.Errorf("adapter %q is not conformant for managed use: %s", adapter.ID, adapter.Conformance)
	}
	if adapter.Conformance == ConformanceLimited && len(adapter.Limitations) == 0 {
		return EntryPack{}, errors.New("limited adapter conformance must declare its limitations")
	}
	if !containsCapability(adapter.SupportedCapabilities, request.RequestedCapability) {
		return EntryPack{}, fmt.Errorf("adapter %q does not declare support for capability level %q", adapter.ID, request.RequestedCapability)
	}
	if err := validateExecutionBoundary(adapter); err != nil {
		return EntryPack{}, err
	}
	if request.Mode == TaskModeContinue && request.ContinuationHandoffID == "" {
		return EntryPack{}, errors.New("continuation mode requires an explicit handoff ID")
	}
	if request.Mode != TaskModeContinue && request.ContinuationHandoffID != "" {
		return EntryPack{}, errors.New("continuation handoff ID is valid only in continuation mode")
	}
	if project.StartCard == nil {
		return EntryPack{}, errors.New("project start/current-state card is missing; entry cannot infer current state")
	}
	if err := validateSource(project.StartCard.Source); err != nil {
		return EntryPack{}, fmt.Errorf("start card: %w", err)
	}
	if project.StartCard.Source.Kind != "start_card" {
		return EntryPack{}, errors.New("project current-state source must have kind start_card")
	}
	if project.StartCard.BuiltAt.IsZero() {
		return EntryPack{}, errors.New("start card Built At timestamp is required")
	}
	if len(project.StartCard.BuiltFrom) == 0 {
		return EntryPack{}, errors.New("start card must include a Built From source-version stamp")
	}
	seenBuiltFrom := make(map[string]bool, len(project.StartCard.BuiltFrom))
	for _, stamp := range project.StartCard.BuiltFrom {
		if stamp.SourceID == "" || stamp.Version == "" || seenBuiltFrom[stamp.SourceID] {
			return EntryPack{}, errors.New("start-card Built From stamps must have unique source IDs and non-empty versions")
		}
		if stamp.Digest != "" && !validSHA256(stamp.Digest) {
			return EntryPack{}, fmt.Errorf("start-card source %q has an invalid SHA-256 digest", stamp.SourceID)
		}
		seenBuiltFrom[stamp.SourceID] = true
	}

	sourceIndex := make(map[string]SourceRef, len(project.Sources)+len(project.Instructions)+len(project.Handoffs)+len(project.Routes)+1)
	register := func(source SourceRef) error {
		if err := validateSource(source); err != nil {
			return err
		}
		if old, ok := sourceIndex[source.ID]; ok {
			if !sameSourceIdentity(old, source) {
				return fmt.Errorf("conflicting source declarations for ID %q", source.ID)
			}
			return nil
		}
		sourceIndex[source.ID] = source
		return nil
	}
	for _, source := range project.Sources {
		if err := register(source); err != nil {
			return EntryPack{}, fmt.Errorf("project source: %w", err)
		}
	}
	if err := register(project.StartCard.Source); err != nil {
		return EntryPack{}, fmt.Errorf("start card: %w", err)
	}
	for _, instruction := range project.Instructions {
		if instruction.Source.Kind != "instruction" || strings.TrimSpace(instruction.Scope) == "" {
			return EntryPack{}, errors.New("instructions require kind=instruction and an explicit scope")
		}
		if err := register(instruction.Source); err != nil {
			return EntryPack{}, fmt.Errorf("instruction: %w", err)
		}
	}
	for _, route := range project.Routes {
		if route.Source.Kind != "route" || route.TaskType == "" || strings.TrimSpace(route.NextStep) == "" {
			return EntryPack{}, errors.New("routes require kind=route, a task type and an explicit next step")
		}
		if err := register(route.Source); err != nil {
			return EntryPack{}, fmt.Errorf("route: %w", err)
		}
	}
	for _, handoff := range project.Handoffs {
		if handoff.Source.Kind != "handoff" || handoff.TaskID == "" || handoff.CreatedAt.IsZero() {
			return EntryPack{}, errors.New("handoffs require kind=handoff, a task ID and a creation timestamp")
		}
		if err := register(handoff.Source); err != nil {
			return EntryPack{}, fmt.Errorf("handoff: %w", err)
		}
	}
	seenRepositories := make(map[string]bool, len(project.Repositories))
	for _, repository := range project.Repositories {
		if repository.RepositoryID == "" || repository.State == "" || repository.FetchState == "" || repository.ObservedAt.IsZero() {
			return EntryPack{}, errors.New("repository observations require ID, state, fetch state and observation timestamp")
		}
		if seenRepositories[repository.RepositoryID] {
			return EntryPack{}, fmt.Errorf("duplicate repository observation %q", repository.RepositoryID)
		}
		seenRepositories[repository.RepositoryID] = true
	}

	var selectedRoute *RouteDefinition
	for i := range project.Routes {
		if project.Routes[i].TaskType == request.TaskType {
			if selectedRoute != nil {
				return EntryPack{}, fmt.Errorf("multiple project routes match task type %q", request.TaskType)
			}
			selectedRoute = &project.Routes[i]
		}
	}
	if selectedRoute == nil {
		return EntryPack{}, fmt.Errorf("no project route is declared for task type %q", request.TaskType)
	}

	pack := EntryPack{
		SchemaVersion:       EntryPackSchemaVersion,
		CreatedAt:           request.RequestedAt.UTC(),
		ProjectID:           project.ProjectID,
		TaskID:              request.TaskID,
		TaskType:            request.TaskType,
		Objective:           strings.TrimSpace(request.Objective),
		Mode:                request.Mode,
		RoleID:              role.ID,
		RoleVersion:         role.Version,
		AdapterID:           adapter.ID,
		AdapterVersion:      adapter.Version,
		AdapterConformance:  adapter.Conformance,
		AdapterLimitations:  uniqueStrings(adapter.Limitations),
		AdapterCapabilities: orderedCapabilities(adapter.SupportedCapabilities),
		Provider:            adapter.Provider,
		Runtime:             adapter.Runtime,
		ExecutionLocation:   adapter.ExecutionLocation,
		ModelBoundary:       adapter.ModelBoundary,
		RequestedCapability: request.RequestedCapability,
		Route:               selectedRoute.Source,
		NextStep:            selectedRoute.NextStep,
		StartCardBuiltAt:    project.StartCard.BuiltAt.UTC(),
		StartCardBuiltFrom:  orderedVersionStamps(project.StartCard.BuiltFrom),
		Repositories:        orderedRepositories(project.Repositories),
		RequiredEvidence:    uniqueStrings(selectedRoute.RequiredEvidence),
		StopConditions:      uniqueStrings(selectedRoute.StopConditions),
		ContinuationHandoff: request.ContinuationHandoffID,
		PermissionNote:      "Capability level is descriptive. Exact file, tool, repository, network and knowledge grants must be resolved and enforced independently; this pack grants no permission.",
		SandboxNote:         sandboxNote(adapter),
	}
	for _, instruction := range project.Instructions {
		pack.Instructions = append(pack.Instructions, ContextItem{Source: instruction.Source, Reasons: []string{"project instruction hierarchy, in declared order"}})
	}
	pack.StartCard = ContextItem{Source: project.StartCard.Source, Reasons: []string{"project start/current-state snapshot"}}

	items := make(map[string]int)
	addContext := func(source SourceRef, reason string) {
		if index, ok := items[source.ID]; ok {
			pack.ContextSources[index].Reasons = appendUnique(pack.ContextSources[index].Reasons, reason)
			return
		}
		items[source.ID] = len(pack.ContextSources)
		pack.ContextSources = append(pack.ContextSources, ContextItem{Source: source, Reasons: []string{reason}})
	}

	addContext(selectedRoute.Source, "selected task route")
	for _, id := range selectedRoute.RequiredSourceIDs {
		source, ok := sourceIndex[id]
		if !ok {
			return EntryPack{}, fmt.Errorf("route %q requires unknown source %q", selectedRoute.Source.ID, id)
		}
		addContext(source, "required by selected task route")
	}
	orderedSources := append([]SourceRef(nil), project.Sources...)
	sort.SliceStable(orderedSources, func(i, j int) bool {
		if orderedSources[i].Kind == orderedSources[j].Kind {
			return orderedSources[i].ID < orderedSources[j].ID
		}
		return orderedSources[i].Kind < orderedSources[j].Kind
	})
	for _, source := range orderedSources {
		switch source.Kind {
		case "decision":
			if source.Status == "accepted" && appliesTo(source.AppliesTo, request.TaskType) {
				addContext(source, "applicable accepted project decision")
			}
		case "open_question":
			if source.Status == "open" && appliesTo(source.AppliesTo, request.TaskType) {
				addContext(source, "applicable open project question")
			}
		}
	}
	for _, handoff := range orderedHandoffs(project.Handoffs) {
		isContinuation := request.Mode == TaskModeContinue && handoff.Source.ID == request.ContinuationHandoffID
		if isContinuation && handoff.TaskID != request.TaskID {
			return EntryPack{}, fmt.Errorf("continuation handoff %q belongs to task %q, not %q", handoff.Source.ID, handoff.TaskID, request.TaskID)
		}
		isApplicableNewer := handoff.TaskID == request.TaskID || appliesTo(handoff.Source.AppliesTo, request.TaskType)
		isNewer := (handoff.CreatedAt.After(project.StartCard.BuiltAt) && isApplicableNewer) ||
			supersedes(handoff.Supersedes, project.StartCard.Source)
		if isNewer || isContinuation {
			reason := "handoff newer than the start-card snapshot"
			if isContinuation {
				reason = "explicit continuation handoff"
			}
			pack.Handoffs = append(pack.Handoffs, ContextItem{Source: handoff.Source, Reasons: []string{reason}})
		}
	}
	if request.Mode == TaskModeContinue {
		found := false
		for _, handoff := range pack.Handoffs {
			if handoff.Source.ID == request.ContinuationHandoffID {
				found = true
				break
			}
		}
		if !found {
			return EntryPack{}, fmt.Errorf("continuation handoff %q was not found in the project snapshot", request.ContinuationHandoffID)
		}
	}
	pack.StaleReferences = findStaleReferences(project)
	pack.PackID, pack.Digest = calculateEntryPackDigest(pack)
	return pack, nil
}

func ValidateEntryPack(pack EntryPack) error {
	if pack.SchemaVersion != EntryPackSchemaVersion || pack.PackID == "" || pack.Digest == "" {
		return errors.New("entry pack identity or schema version is invalid")
	}
	if pack.ProjectID == "" || pack.TaskID == "" || pack.RoleID == "" || pack.RoleVersion == "" ||
		pack.AdapterID == "" || pack.AdapterVersion == "" || pack.Provider == "" || pack.Runtime == "" ||
		pack.Route.ID == "" || pack.NextStep == "" || pack.StartCardBuiltAt.IsZero() ||
		len(pack.StartCardBuiltFrom) == 0 || !pack.RequestedCapability.valid() ||
		(pack.AdapterConformance != ConformancePassed && pack.AdapterConformance != ConformanceLimited) ||
		(pack.AdapterConformance == ConformanceLimited && len(pack.AdapterLimitations) == 0) ||
		!containsCapability(pack.AdapterCapabilities, pack.RequestedCapability) {
		return errors.New("entry pack is missing required identities, context stamps or capability metadata")
	}
	if err := validateExecutionBoundary(AdapterDescriptor{ExecutionLocation: pack.ExecutionLocation, ModelBoundary: pack.ModelBoundary}); err != nil {
		return fmt.Errorf("entry-pack execution boundary is invalid: %w", err)
	}
	packID, digest := calculateEntryPackDigest(pack)
	if pack.PackID != packID || pack.Digest != digest {
		return errors.New("entry pack digest mismatch; the snapshot may have been modified")
	}
	return nil
}

func calculateEntryPackDigest(pack EntryPack) (string, string) {
	pack.Digest = ""
	pack.PackID = ""
	data, _ := json.Marshal(pack)
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	return "entry-" + digest[:24], digest
}

func validateSource(source SourceRef) error {
	if strings.TrimSpace(source.ID) == "" || strings.TrimSpace(source.Kind) == "" ||
		strings.TrimSpace(source.Locator) == "" || strings.TrimSpace(source.Version) == "" {
		return errors.New("source ID, kind, locator and version are required")
	}
	if source.Digest != "" && !validSHA256(source.Digest) {
		return fmt.Errorf("source %q has an invalid SHA-256 digest", source.ID)
	}
	return nil
}

func sameSourceIdentity(a, b SourceRef) bool {
	return reflect.DeepEqual(a, b)
}

func containsCapability(values []CapabilityLevel, wanted CapabilityLevel) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func validSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size
}

func (m TaskMode) valid() bool {
	return m == TaskModeNew || m == TaskModeContinue || m == TaskModeReview
}

func (c CapabilityLevel) valid() bool {
	return c == CapabilityReadOnly || c == CapabilityWriter || c == CapabilityWorkshop
}

func containsOrWildcard(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value || candidate == "*" {
			return true
		}
	}
	return false
}

func appliesTo(values []string, taskType string) bool {
	return containsOrWildcard(values, taskType)
}

func validateExecutionBoundary(adapter AdapterDescriptor) error {
	switch adapter.ExecutionLocation {
	case ExecutionLocalProcess, ExecutionLocalModel:
		if adapter.ModelBoundary != ModelBoundaryLocalRequired && adapter.ModelBoundary != ModelBoundaryLocalVerified {
			return errors.New("local adapter must declare a local execution boundary; remote/unknown boundary is not acceptable")
		}
	case ExecutionRemoteAPI, ExecutionExternalPlatform:
		if adapter.ModelBoundary != ModelBoundaryRemote {
			return errors.New("remote adapter must label model inference as remote_external")
		}
	default:
		return errors.New("adapter execution location is unsupported")
	}
	return nil
}

func sandboxNote(adapter AdapterDescriptor) string {
	switch adapter.ModelBoundary {
	case ModelBoundaryLocalVerified:
		return "Adapter declares a locally sandbox-verified execution boundary; session startup must still verify current enforcement evidence."
	case ModelBoundaryLocalRequired:
		return "Local execution requires a session-scoped sandbox. This entry plan does not create or verify that boundary; execution must remain blocked until the Sandbox Manager reports enforcement."
	case ModelBoundaryRemote:
		return "Remote inference executes outside local OS isolation. Only the local connector, workspace, tools, credentials and egress can be locally mediated."
	default:
		return "Execution boundary is unknown; managed execution is not permitted."
	}
}

func orderedHandoffs(handoffs []HandoffReference) []HandoffReference {
	out := append([]HandoffReference(nil), handoffs...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].Source.ID < out[j].Source.ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

func supersedes(stamps []VersionStamp, source SourceRef) bool {
	for _, stamp := range stamps {
		if stamp.SourceID == source.ID && stamp.Version == source.Version && (stamp.Digest == "" || stamp.Digest == source.Digest) {
			return true
		}
	}
	return false
}

func findStaleReferences(project ProjectSnapshot) []StaleReference {
	current := make(map[string]SourceRef, len(project.Sources)+len(project.Instructions))
	for _, source := range project.Sources {
		current[source.ID] = source
	}
	for _, instruction := range project.Instructions {
		current[instruction.Source.ID] = instruction.Source
	}
	if project.StartCard != nil {
		current[project.StartCard.Source.ID] = project.StartCard.Source
	}
	for _, route := range project.Routes {
		current[route.Source.ID] = route.Source
	}
	for _, handoff := range project.Handoffs {
		current[handoff.Source.ID] = handoff.Source
	}
	var stale []StaleReference
	for _, stamp := range project.StartCard.BuiltFrom {
		source, ok := current[stamp.SourceID]
		if !ok || source.Version != stamp.Version || (stamp.Digest != "" && source.Digest != stamp.Digest) {
			item := StaleReference{SourceID: stamp.SourceID, ExpectedVersion: stamp.Version, ExpectedDigest: stamp.Digest}
			if ok {
				item.CurrentVersion = source.Version
				item.CurrentDigest = source.Digest
			}
			stale = append(stale, item)
		}
	}
	sort.Slice(stale, func(i, j int) bool { return stale[i].SourceID < stale[j].SourceID })
	return stale
}

func orderedCapabilities(values []CapabilityLevel) []CapabilityLevel {
	out := append([]CapabilityLevel(nil), values...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func orderedVersionStamps(values []VersionStamp) []VersionStamp {
	out := append([]VersionStamp(nil), values...)
	sort.Slice(out, func(i, j int) bool { return out[i].SourceID < out[j].SourceID })
	return out
}

func orderedRepositories(repositories []RepositoryObservation) []RepositoryObservation {
	out := append([]RepositoryObservation(nil), repositories...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].RepositoryID < out[j].RepositoryID })
	return out
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

func appendUnique(values []string, value string) []string {
	for _, old := range values {
		if old == value {
			return values
		}
	}
	return append(values, value)
}
