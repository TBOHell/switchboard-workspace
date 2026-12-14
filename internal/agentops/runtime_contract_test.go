package agentops

import (
	"strings"
	"testing"
	"time"
)

func validRuntimeInput() AdapterSessionInput {
	return AdapterSessionInput{
		SessionID:           "session-1",
		ProjectID:           "project-1",
		TaskID:              "task-1",
		EntryPackID:         "entry-pack-1",
		EntryPackDigest:     strings.Repeat("a", 64),
		RoleID:              "developer",
		RoleVersion:         "1",
		AdapterID:           "local-adapter",
		AdapterVersion:      "1",
		RequestedCapability: CapabilityWriter,
		RequestedAt:         time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
	}
}

func TestAdapterSessionInputRequiresBoundEntryPackAndCapability(t *testing.T) {
	input := validRuntimeInput()
	if err := input.Validate(); err != nil {
		t.Fatal(err)
	}
	input.EntryPackDigest = "not-a-digest"
	if err := input.Validate(); err == nil {
		t.Fatal("expected invalid Entry Pack digest to be rejected")
	}
	input = validRuntimeInput()
	input.RequestedCapability = CapabilityLevel("admin")
	if err := input.Validate(); err == nil {
		t.Fatal("unknown capability level must be rejected")
	}
}

func TestEventSequenceGuardRejectsReplayReorderingAndCrossSession(t *testing.T) {
	input := validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventMessage, OccurredAt: input.RequestedAt.Add(time.Second),
		MediaType: "text/markdown", Body: []byte("Working through the task."),
	}
	if err := guard.Accept(event); err != nil {
		t.Fatal(err)
	}
	if guard.LastSequence() != 1 {
		t.Fatalf("last sequence = %d, want 1", guard.LastSequence())
	}
	if err := guard.Accept(event); err == nil {
		t.Fatal("duplicate event must be rejected")
	}
	event.Sequence = 3
	if err := guard.Accept(event); err == nil {
		t.Fatal("out-of-order event must be rejected")
	}
	event.Sequence = 2
	event.SessionID = "another-session"
	if err := guard.Accept(event); err == nil {
		t.Fatal("cross-session event must be rejected")
	}
	if guard.LastSequence() != 1 {
		t.Fatal("rejected event changed cursor")
	}
}

func TestEventSequenceGuardRejectsOversizedAndUnknownEvents(t *testing.T) {
	input := validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventKind("tool.exec"), OccurredAt: input.RequestedAt.Add(time.Second),
	}
	if err := guard.Accept(event); err == nil {
		t.Fatal("unknown event kind must be rejected")
	}
	event.Kind = RuntimeEventMessage
	event.Body = make([]byte, MaxRuntimeEventBodyBytes+1)
	if err := guard.Accept(event); err == nil {
		t.Fatal("oversized event body must be rejected")
	}
}

func TestRuntimeResultRequiresStagedOutputsAndConsistentFailure(t *testing.T) {
	input := validRuntimeInput()
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(time.Minute),
		Outputs: []RuntimeOutputProposal{{
			ProposalID: "proposal-1", StagingSubmissionID: strings.Repeat("b", 32),
			ArtifactKind: "document", Digest: strings.Repeat("c", 64), Summary: "Proposed document update",
		}},
	}
	if err := ValidateRuntimeResult(input, result); err != nil {
		t.Fatal(err)
	}
	result.Outputs[0].StagingSubmissionID = "../project/file.md"
	if err := ValidateRuntimeResult(input, result); err == nil {
		t.Fatal("direct file path must not be accepted as a staged output reference")
	}
	result.Outputs = nil
	result.Outcome = RuntimeOutcomeFailed
	if err := ValidateRuntimeResult(input, result); err == nil {
		t.Fatal("failed result must include a bounded failure")
	}
	result.Failure = &RuntimeFailure{Code: "adapter_failed", Message: "process exited"}
	if err := ValidateRuntimeResult(input, result); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCheckpointMustMatchEntryPackAndAdapter(t *testing.T) {
	input := validRuntimeInput()
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(time.Minute),
		Checkpoint: &RuntimeCheckpointRef{
			CheckpointID: "checkpoint-1", SessionID: input.SessionID, AdapterID: input.AdapterID,
			AdapterVersion: input.AdapterVersion, EntryPackDigest: strings.Repeat("a", 64),
			LastSequence: 4, StateDigest: strings.Repeat("d", 64), CreatedAt: input.RequestedAt.Add(time.Second),
		},
	}
	if err := ValidateRuntimeResult(input, result); err != nil {
		t.Fatal(err)
	}
	result.Checkpoint.EntryPackDigest = strings.Repeat("f", 64)
	if err := ValidateRuntimeResult(input, result); err == nil {
		t.Fatal("checkpoint from another Entry Pack must be rejected")
	}
}

func TestEventSequenceGuardValidatesCheckpointCursor(t *testing.T) {
	input := validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventMessage, OccurredAt: input.RequestedAt.Add(time.Second),
		MediaType: "text/plain", Body: []byte("checkpoint context"),
	}
	if err := guard.Accept(event); err != nil {
		t.Fatal(err)
	}
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(2 * time.Second),
		Checkpoint: &RuntimeCheckpointRef{
			CheckpointID: "checkpoint-1", SessionID: input.SessionID, AdapterID: input.AdapterID,
			AdapterVersion: input.AdapterVersion, EntryPackDigest: input.EntryPackDigest,
			LastSequence: 1, StateDigest: strings.Repeat("d", 64), CreatedAt: input.RequestedAt.Add(time.Second),
		},
	}
	result.Checkpoint.LastSequence = 2
	if err := guard.ValidateResult(result); err == nil {
		t.Fatal("checkpoint cursor must match the last accepted event")
	}
	result.Checkpoint.LastSequence = 1
	if err := guard.ValidateResult(result); err != nil {
		t.Fatal(err)
	}
}

func TestEventSequenceGuardTreatsCompletedAndFailedEventsAsTerminal(t *testing.T) {
	for _, terminal := range []struct {
		kind    RuntimeEventKind
		outcome RuntimeOutcome
	}{
		{RuntimeEventCompleted, RuntimeOutcomeCompleted},
		{RuntimeEventFailed, RuntimeOutcomeFailed},
	} {
		t.Run(string(terminal.kind), func(t *testing.T) {
			input := validRuntimeInput()
			guard, err := NewEventSequenceGuard(input)
			if err != nil {
				t.Fatal(err)
			}
			event := RuntimeEvent{
				SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
				Sequence: 1, Kind: terminal.kind, OccurredAt: input.RequestedAt.Add(time.Second),
			}
			if err := guard.Accept(event); err != nil {
				t.Fatal(err)
			}
			event.Sequence = 2
			event.Kind = RuntimeEventMessage
			if err := guard.Accept(event); err == nil {
				t.Fatal("event after terminal event must be rejected")
			}
			result := RuntimeResult{
				SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
				Outcome: terminal.outcome, OccurredAt: input.RequestedAt.Add(2 * time.Second),
			}
			if terminal.outcome == RuntimeOutcomeFailed {
				result.Failure = &RuntimeFailure{Code: "adapter_failed", Message: "provider failed"}
			}
			if err := guard.ValidateResult(result); err != nil {
				t.Fatal(err)
			}
			if err := guard.ValidateResult(result); err == nil {
				t.Fatal("duplicate terminal result must be rejected")
			}
			if err := guard.Accept(event); err == nil {
				t.Fatal("event after terminal result must be rejected")
			}
		})
	}
}

func TestEventSequenceGuardRequiresTerminalEventAndResultToAgree(t *testing.T) {
	input := validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventCompleted, OccurredAt: input.RequestedAt.Add(time.Second),
	}
	if err := guard.Accept(event); err != nil {
		t.Fatal(err)
	}
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeFailed, OccurredAt: input.RequestedAt.Add(2 * time.Second),
		Failure: &RuntimeFailure{Code: "adapter_failed", Message: "failed"},
	}
	if err := guard.ValidateResult(result); err == nil {
		t.Fatal("completed event cannot be followed by a failed result")
	}
}

func TestRuntimeEnvelopeBoundsMetadataAndOutputCount(t *testing.T) {
	input := validRuntimeInput()
	input.SessionID = " session-1"
	if err := input.Validate(); err == nil {
		t.Fatal("non-canonical session identity must be rejected")
	}
	input = validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventMessage, OccurredAt: input.RequestedAt.Add(time.Second),
		MediaType: "not a media type",
	}
	if err := guard.Accept(event); err == nil {
		t.Fatal("malformed media type must be rejected")
	}
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(time.Minute),
		Outputs: make([]RuntimeOutputProposal, MaxRuntimeOutputProposals+1),
	}
	if err := ValidateRuntimeResult(input, result); err == nil {
		t.Fatal("excessive output proposal count must be rejected")
	}
}

func TestRuntimeCheckpointCannotPostdateTerminalResult(t *testing.T) {
	input := validRuntimeInput()
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(time.Minute),
		Checkpoint: &RuntimeCheckpointRef{
			CheckpointID: "checkpoint-1", SessionID: input.SessionID, AdapterID: input.AdapterID,
			AdapterVersion: input.AdapterVersion, EntryPackDigest: input.EntryPackDigest,
			LastSequence: 1, StateDigest: strings.Repeat("d", 64), CreatedAt: input.RequestedAt.Add(2 * time.Minute),
		},
	}
	if err := ValidateRuntimeResult(input, result); err == nil {
		t.Fatal("checkpoint created after terminal result must be rejected")
	}
}

func TestEventSequenceGuardRejectsResultTimestampBeforeLastEvent(t *testing.T) {
	input := validRuntimeInput()
	guard, err := NewEventSequenceGuard(input)
	if err != nil {
		t.Fatal(err)
	}
	event := RuntimeEvent{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Sequence: 1, Kind: RuntimeEventMessage, OccurredAt: input.RequestedAt.Add(2 * time.Minute),
	}
	if err := guard.Accept(event); err != nil {
		t.Fatal(err)
	}
	result := RuntimeResult{
		SessionID: input.SessionID, AdapterID: input.AdapterID, AdapterVersion: input.AdapterVersion,
		Outcome: RuntimeOutcomeCompleted, OccurredAt: input.RequestedAt.Add(time.Minute),
	}
	if err := guard.ValidateResult(result); err == nil {
		t.Fatal("terminal result cannot predate the last accepted event")
	}
}
