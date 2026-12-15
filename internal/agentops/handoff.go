package agentops

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const HandoffSchemaVersion = "0.1"
const MaxHandoffBytes = 1 << 20

type HandoffActor struct {
	Kind           string `json:"kind"`
	ID             string `json:"id"`
	RoleID         string `json:"role_id,omitempty"`
	AdapterID      string `json:"adapter_id,omitempty"`
	AdapterVersion string `json:"adapter_version,omitempty"`
	SessionID      string `json:"session_id,omitempty"`
}

type HandoffArtifact struct {
	Reference   string `json:"reference"`
	ChangeType  string `json:"change_type"`
	Digest      string `json:"digest,omitempty"`
	ReviewState string `json:"review_state,omitempty"`
}

type HandoffRepositoryState struct {
	RepositoryID  string     `json:"repository_id"`
	Branch        string     `json:"branch,omitempty"`
	HeadCommit    string     `json:"head_commit"`
	BaseCommit    string     `json:"base_commit,omitempty"`
	WorktreeState string     `json:"worktree_state"`
	FetchTime     *time.Time `json:"fetch_time,omitempty"`
}

type HandoffTest struct {
	TestID      string `json:"test_id"`
	Result      string `json:"result"`
	EvidenceRef string `json:"evidence_ref,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

type HandoffSandbox struct {
	SandboxID      string `json:"sandbox_id,omitempty"`
	Backend        string `json:"backend,omitempty"`
	Profile        string `json:"profile,omitempty"`
	EnforcementRef string `json:"enforcement_ref,omitempty"`
}

// Handoff is a continuation snapshot, not an authority source or permission grant.
type Handoff struct {
	SchemaVersion    string                   `json:"schema_version"`
	HandoffID        string                   `json:"handoff_id"`
	ProjectID        string                   `json:"project_id"`
	TaskID           string                   `json:"task_id"`
	CreatedAt        time.Time                `json:"created_at"`
	Actor            HandoffActor             `json:"actor"`
	Objective        string                   `json:"objective"`
	Completed        []string                 `json:"completed"`
	ChangedArtifacts []HandoffArtifact        `json:"changed_artifacts,omitempty"`
	SourceVersions   []VersionStamp           `json:"source_versions"`
	RepositoryState  []HandoffRepositoryState `json:"repository_state"`
	Sandbox          *HandoffSandbox          `json:"sandbox,omitempty"`
	PermissionsUsed  []string                 `json:"permissions_used,omitempty"`
	Tests            []HandoffTest            `json:"tests,omitempty"`
	Evidence         []string                 `json:"evidence"`
	Risks            []string                 `json:"risks,omitempty"`
	OpenQuestions    []string                 `json:"open_questions"`
	NextAction       string                   `json:"next_action"`
}

func DecodeHandoff(data []byte) (Handoff, error) {
	if len(data) == 0 || len(data) > MaxHandoffBytes {
		return Handoff{}, fmt.Errorf("handoff size must be between 1 and %d bytes", MaxHandoffBytes)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return Handoff{}, errors.New("handoff must be a JSON object")
	}
	required := []string{"schema_version", "handoff_id", "project_id", "task_id", "created_at", "actor", "objective", "completed", "source_versions", "repository_state", "evidence", "open_questions", "next_action"}
	for _, key := range required {
		value, ok := object[key]
		if !ok {
			return Handoff{}, fmt.Errorf("handoff is missing required field %q", key)
		}
		switch key {
		case "completed", "source_versions", "repository_state", "evidence", "open_questions":
			if len(value) == 0 || value[0] != '[' {
				return Handoff{}, fmt.Errorf("handoff field %q must be an array", key)
			}
		}
	}
	for _, key := range []string{"changed_artifacts", "permissions_used", "tests", "risks"} {
		if value, ok := object[key]; ok && (len(value) == 0 || value[0] != '[') {
			return Handoff{}, fmt.Errorf("handoff field %q must be an array when present", key)
		}
	}
	if value, ok := object["sandbox"]; ok && (len(value) == 0 || value[0] != '{') {
		return Handoff{}, errors.New("handoff sandbox must be an object when present")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var handoff Handoff
	if err := decoder.Decode(&handoff); err != nil {
		return Handoff{}, fmt.Errorf("decode handoff: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return Handoff{}, errors.New("handoff must contain exactly one JSON value")
	}
	if err := ValidateHandoff(handoff); err != nil {
		return Handoff{}, err
	}
	return handoff, nil
}

func ValidateHandoff(h Handoff) error {
	if h.SchemaVersion != HandoffSchemaVersion {
		return fmt.Errorf("unsupported handoff schema version %q", h.SchemaVersion)
	}
	if strings.TrimSpace(h.HandoffID) == "" || strings.TrimSpace(h.ProjectID) == "" ||
		strings.TrimSpace(h.TaskID) == "" || h.CreatedAt.IsZero() ||
		strings.TrimSpace(h.Objective) == "" || strings.TrimSpace(h.NextAction) == "" {
		return errors.New("handoff is missing a required identity, timestamp, objective or next action")
	}
	switch h.Actor.Kind {
	case "human", "managed_agent", "external_agent", "system":
	default:
		return fmt.Errorf("unsupported handoff actor kind %q", h.Actor.Kind)
	}
	if strings.TrimSpace(h.Actor.ID) == "" {
		return errors.New("handoff actor ID is required")
	}
	if h.Completed == nil || h.SourceVersions == nil || h.RepositoryState == nil || h.Evidence == nil || h.OpenQuestions == nil {
		return errors.New("handoff required list fields must be arrays, not null")
	}
	if len(h.SourceVersions) == 0 {
		return errors.New("handoff must identify at least one source version")
	}
	seenSources := make(map[string]bool, len(h.SourceVersions))
	for _, source := range h.SourceVersions {
		if source.SourceID == "" || source.Version == "" || seenSources[source.SourceID] {
			return errors.New("handoff source versions must have unique non-empty source IDs and versions")
		}
		if source.Digest != "" && !validSHA256(source.Digest) {
			return fmt.Errorf("handoff source %q has an invalid SHA-256 digest", source.SourceID)
		}
		seenSources[source.SourceID] = true
	}
	seenRepositories := make(map[string]bool, len(h.RepositoryState))
	for _, repository := range h.RepositoryState {
		if repository.RepositoryID == "" || repository.HeadCommit == "" || repository.WorktreeState == "" {
			return errors.New("handoff repository state is missing repository ID, head commit or worktree state")
		}
		if seenRepositories[repository.RepositoryID] {
			return fmt.Errorf("duplicate repository state %q", repository.RepositoryID)
		}
		seenRepositories[repository.RepositoryID] = true
	}
	for _, artifact := range h.ChangedArtifacts {
		if artifact.Reference == "" {
			return errors.New("changed artifact reference is required")
		}
		switch artifact.ChangeType {
		case "created", "modified", "deleted", "proposed":
		default:
			return fmt.Errorf("unsupported artifact change type %q", artifact.ChangeType)
		}
		if artifact.Digest != "" && !validSHA256(artifact.Digest) {
			return fmt.Errorf("artifact %q has an invalid SHA-256 digest", artifact.Reference)
		}
	}
	for _, test := range h.Tests {
		if test.TestID == "" {
			return errors.New("handoff test ID is required")
		}
		switch test.Result {
		case "pass", "fail", "blocked", "not_tested", "not_applicable":
		default:
			return fmt.Errorf("unsupported result %q for test %q", test.Result, test.TestID)
		}
	}
	for _, line := range append(append([]string{}, h.Completed...), append(h.Evidence, h.OpenQuestions...)...) {
		if strings.TrimSpace(line) == "" {
			return errors.New("handoff list entries must not be empty")
		}
	}
	return nil
}

func (h Handoff) Digest() (string, error) {
	if err := ValidateHandoff(h); err != nil {
		return "", err
	}
	// Canonicalize timestamp offsets before hashing so equivalent instants
	// produce the same immutable handoff digest.
	canonical := h
	canonical.CreatedAt = h.CreatedAt.UTC()
	canonical.RepositoryState = append([]HandoffRepositoryState(nil), h.RepositoryState...)
	for i := range canonical.RepositoryState {
		if canonical.RepositoryState[i].FetchTime != nil {
			fetchTime := canonical.RepositoryState[i].FetchTime.UTC()
			canonical.RepositoryState[i].FetchTime = &fetchTime
		}
	}
	data, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
