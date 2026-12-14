// Package projectcontext resolves explicitly declared project records into an agentops snapshot.
// Its declarations are in-memory provider input, not a chosen on-disk manifest format.
package projectcontext

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/agentops"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

type SourceMetadata struct {
	Declaration      projectrecords.SourceDeclaration
	AuthorityVersion string
	Status           string
	AppliesTo        []string
}

type InstructionBinding struct {
	SourceID string
	Scope    string
}

type StartCardBinding struct {
	SourceID  string
	BuiltAt   time.Time
	BuiltFrom []agentops.VersionStamp
}

type RouteBinding struct {
	SourceID          string
	TaskType          string
	NextStep          string
	RequiredSourceIDs []string
	RequiredEvidence  []string
	StopConditions    []string
}

type HandoffBinding struct {
	SourceID string
}

type Declaration struct {
	ProjectID    string
	Sources      []SourceMetadata
	Instructions []InstructionBinding
	StartCard    StartCardBinding
	Routes       []RouteBinding
	Handoffs     []HandoffBinding
	Repositories []agentops.RepositoryObservation
}

type Resolved struct {
	Snapshot agentops.ProjectSnapshot
	Records  []projectrecords.LoadedRecord
	Contents map[string][]byte
}

// Resolve loads only the listed source declarations. It returns no partial context
// when a source is missing, stale, malformed or not referenced by the declaration.
func Resolve(ctx context.Context, loader *projectrecords.Loader, declaration Declaration) (Resolved, error) {
	if strings.TrimSpace(declaration.ProjectID) == "" || len(declaration.Sources) == 0 {
		return Resolved{}, errors.New("project ID and explicit source declarations are required")
	}
	if loader == nil {
		return Resolved{}, errors.New("project record loader is required")
	}
	sourceDeclarations := make([]projectrecords.SourceDeclaration, 0, len(declaration.Sources))
	metadataByID := make(map[string]SourceMetadata, len(declaration.Sources))
	for _, metadata := range declaration.Sources {
		id := metadata.Declaration.ID
		if id == "" {
			return Resolved{}, errors.New("every declared source requires an ID")
		}
		if _, exists := metadataByID[id]; exists {
			return Resolved{}, fmt.Errorf("duplicate source metadata ID %q", id)
		}
		if metadata.AuthorityVersion != "" && strings.TrimSpace(metadata.AuthorityVersion) != metadata.AuthorityVersion {
			return Resolved{}, fmt.Errorf("source %q has a non-canonical authority version", id)
		}
		metadataByID[id] = metadata
		sourceDeclarations = append(sourceDeclarations, metadata.Declaration)
	}
	records, err := loader.LoadDeclared(ctx, sourceDeclarations)
	if err != nil {
		return Resolved{}, fmt.Errorf("resolve project source set: %w", err)
	}
	refs := make(map[string]agentops.SourceRef, len(records))
	contents := make(map[string][]byte, len(records))
	for _, record := range records {
		metadata := metadataByID[record.ID]
		if metadata.Declaration.Kind != record.Kind {
			return Resolved{}, fmt.Errorf("source %q kind changed during resolution", record.ID)
		}
		version := record.Version
		if metadata.AuthorityVersion != "" {
			version = metadata.AuthorityVersion
		}
		refs[record.ID] = agentops.SourceRef{
			ID:        record.ID,
			Kind:      record.Kind,
			Locator:   record.Locator,
			Version:   version,
			Digest:    record.Digest,
			UpdatedAt: record.ModifiedAt,
			AppliesTo: append([]string(nil), metadata.AppliesTo...),
			Status:    metadata.Status,
		}
		contents[record.ID] = append([]byte(nil), record.Content...)
	}

	used := make(map[string]bool, len(records))
	mark := func(sourceID, expectedKind string) (agentops.SourceRef, error) {
		ref, ok := refs[sourceID]
		if !ok {
			return agentops.SourceRef{}, fmt.Errorf("binding references undeclared source %q", sourceID)
		}
		if ref.Kind != expectedKind {
			return agentops.SourceRef{}, fmt.Errorf("source %q has kind %q; expected %q", sourceID, ref.Kind, expectedKind)
		}
		if used[sourceID] {
			return agentops.SourceRef{}, fmt.Errorf("source %q is bound more than once", sourceID)
		}
		used[sourceID] = true
		return ref, nil
	}

	snapshot := agentops.ProjectSnapshot{
		ProjectID:    declaration.ProjectID,
		Repositories: append([]agentops.RepositoryObservation(nil), declaration.Repositories...),
	}
	for _, binding := range declaration.Instructions {
		if strings.TrimSpace(binding.Scope) == "" {
			return Resolved{}, errors.New("instruction binding requires an explicit scope")
		}
		ref, err := mark(binding.SourceID, "instruction")
		if err != nil {
			return Resolved{}, err
		}
		snapshot.Instructions = append(snapshot.Instructions, agentops.InstructionSource{Source: ref, Scope: binding.Scope})
	}
	if declaration.StartCard.SourceID == "" || declaration.StartCard.BuiltAt.IsZero() || len(declaration.StartCard.BuiltFrom) == 0 {
		return Resolved{}, errors.New("start-card binding requires source ID, Built At and Built From stamps")
	}
	startCard, err := mark(declaration.StartCard.SourceID, "start_card")
	if err != nil {
		return Resolved{}, err
	}
	snapshot.StartCard = &agentops.StartCard{
		Source:    startCard,
		BuiltAt:   declaration.StartCard.BuiltAt,
		BuiltFrom: append([]agentops.VersionStamp(nil), declaration.StartCard.BuiltFrom...),
	}
	for _, binding := range declaration.Routes {
		if binding.TaskType == "" || strings.TrimSpace(binding.NextStep) == "" {
			return Resolved{}, errors.New("route binding requires task type and next step")
		}
		ref, err := mark(binding.SourceID, "route")
		if err != nil {
			return Resolved{}, err
		}
		for _, sourceID := range binding.RequiredSourceIDs {
			if _, ok := refs[sourceID]; !ok {
				return Resolved{}, fmt.Errorf("route %q requires undeclared source %q", binding.SourceID, sourceID)
			}
		}
		snapshot.Routes = append(snapshot.Routes, agentops.RouteDefinition{
			Source:            ref,
			TaskType:          binding.TaskType,
			NextStep:          binding.NextStep,
			RequiredSourceIDs: append([]string(nil), binding.RequiredSourceIDs...),
			RequiredEvidence:  append([]string(nil), binding.RequiredEvidence...),
			StopConditions:    append([]string(nil), binding.StopConditions...),
		})
	}
	for _, binding := range declaration.Handoffs {
		ref, err := mark(binding.SourceID, "handoff")
		if err != nil {
			return Resolved{}, err
		}
		handoff, err := agentops.DecodeHandoff(contents[binding.SourceID])
		if err != nil {
			return Resolved{}, fmt.Errorf("decode handoff %q: %w", binding.SourceID, err)
		}
		if handoff.ProjectID != declaration.ProjectID || handoff.HandoffID != binding.SourceID {
			return Resolved{}, fmt.Errorf("handoff %q project or identity does not match its source declaration", binding.SourceID)
		}
		snapshot.Handoffs = append(snapshot.Handoffs, agentops.HandoffReference{
			Source:    ref,
			TaskID:    handoff.TaskID,
			CreatedAt: handoff.CreatedAt,
		})
	}
	for _, record := range records {
		if used[record.ID] {
			continue
		}
		switch record.Kind {
		case "decision", "open_question", "task_context", "checkpoint":
			snapshot.Sources = append(snapshot.Sources, refs[record.ID])
			used[record.ID] = true
		default:
			return Resolved{}, fmt.Errorf("declared source %q of kind %q is not bound into project context", record.ID, record.Kind)
		}
	}
	for _, record := range records {
		if !used[record.ID] {
			return Resolved{}, fmt.Errorf("declared source %q was not used by project context", record.ID)
		}
	}
	return Resolved{Snapshot: snapshot, Records: records, Contents: contents}, nil
}
