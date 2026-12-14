// Package agentops contains provider-neutral agent session domain contracts.
// These Go types are not a finalized wire protocol, permission system or process launcher.
package agentops

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	MaxRuntimeEventBodyBytes      = 64 << 10
	MaxRuntimeFailureMessageBytes = 4 << 10
)

type RuntimeEventKind string

const (
	RuntimeEventMessage        RuntimeEventKind = "message"
	RuntimeEventStatus         RuntimeEventKind = "status"
	RuntimeEventWaiting        RuntimeEventKind = "waiting"
	RuntimeEventCheckpoint     RuntimeEventKind = "checkpoint"
	RuntimeEventOutputProposal RuntimeEventKind = "output_proposal"
	RuntimeEventCompleted      RuntimeEventKind = "completed"
	RuntimeEventFailed         RuntimeEventKind = "failed"
)

type RuntimeOutcome string

const (
	RuntimeOutcomeCompleted RuntimeOutcome = "completed"
	RuntimeOutcomeFailed    RuntimeOutcome = "failed"
	RuntimeOutcomeCancelled RuntimeOutcome = "cancelled"
)

type AdapterSessionInput struct {
	SessionID           string
	ProjectID           string
	TaskID              string
	EntryPackID         string
	EntryPackDigest     string
	RoleID              string
	RoleVersion         string
	AdapterID           string
	AdapterVersion      string
	RequestedCapability CapabilityLevel
	RequestedAt         time.Time
}

// Validate checks the session envelope. RequestedCapability is descriptive;
// it grants no permission and does not establish sandbox enforcement.
func (input AdapterSessionInput) Validate() error {
	if strings.TrimSpace(input.SessionID) == "" || strings.TrimSpace(input.ProjectID) == "" ||
		strings.TrimSpace(input.TaskID) == "" || strings.TrimSpace(input.EntryPackID) == "" ||
		strings.TrimSpace(input.RoleID) == "" || strings.TrimSpace(input.RoleVersion) == "" ||
		strings.TrimSpace(input.AdapterID) == "" || strings.TrimSpace(input.AdapterVersion) == "" ||
		!input.RequestedCapability.valid() || input.RequestedAt.IsZero() {
		return errors.New("adapter session input is missing required identity or capability fields")
	}
	if !validRuntimeDigest(input.EntryPackDigest) {
		return errors.New("adapter session input requires a lowercase Entry Pack SHA-256 digest")
	}
	return nil
}

type RuntimeEvent struct {
	SessionID      string
	AdapterID      string
	AdapterVersion string
	Sequence       uint64
	Kind           RuntimeEventKind
	OccurredAt     time.Time
	MediaType      string
	Body           []byte
}

// EventSequenceGuard rejects cross-session, duplicate and out-of-order events.
// A new guard is created for each managed session.
type EventSequenceGuard struct {
	input        AdapterSessionInput
	lastSequence uint64
}

func NewEventSequenceGuard(input AdapterSessionInput) (*EventSequenceGuard, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	return &EventSequenceGuard{input: input}, nil
}

func (guard *EventSequenceGuard) Accept(event RuntimeEvent) error {
	if guard == nil {
		return errors.New("nil runtime event sequence guard")
	}
	if event.SessionID != guard.input.SessionID || event.AdapterID != guard.input.AdapterID ||
		event.AdapterVersion != guard.input.AdapterVersion {
		return errors.New("runtime event identity does not match the managed session")
	}
	if guard.lastSequence == ^uint64(0) || event.Sequence != guard.lastSequence+1 {
		return fmt.Errorf("runtime event sequence %d is not the next expected sequence %d", event.Sequence, guard.lastSequence+1)
	}
	if !validRuntimeEventKind(event.Kind) {
		return fmt.Errorf("unsupported runtime event kind %q", event.Kind)
	}
	if event.OccurredAt.IsZero() || event.OccurredAt.Before(guard.input.RequestedAt) {
		return errors.New("runtime event timestamp is missing or predates the session request")
	}
	if len(event.Body) > MaxRuntimeEventBodyBytes {
		return fmt.Errorf("runtime event body exceeds %d bytes", MaxRuntimeEventBodyBytes)
	}
	if strings.ContainsAny(event.MediaType, "\r\n") {
		return errors.New("runtime event media type contains invalid line breaks")
	}
	if event.MediaType != "" && !strings.Contains(event.MediaType, "/") {
		return errors.New("runtime event media type must be a media type")
	}
	guard.lastSequence = event.Sequence
	return nil
}


func (guard *EventSequenceGuard) ValidateResult(result RuntimeResult) error {
	if guard == nil {
		return errors.New("nil runtime event sequence guard")
	}
	if err := ValidateRuntimeResult(guard.input, result); err != nil {
		return err
	}
	if result.Checkpoint != nil && result.Checkpoint.LastSequence != guard.lastSequence {
		return errors.New("checkpoint sequence does not match the last accepted runtime event")
	}
	return nil
}

func (guard *EventSequenceGuard) LastSequence() uint64 {
	if guard == nil {
		return 0
	}
	return guard.lastSequence
}

type RuntimeOutputProposal struct {
	ProposalID          string
	StagingSubmissionID string
	ArtifactKind        string
	Digest              string
	Summary             string
}

func (proposal RuntimeOutputProposal) Validate() error {
	if strings.TrimSpace(proposal.ProposalID) == "" || strings.TrimSpace(proposal.ArtifactKind) == "" {
		return errors.New("runtime output proposal requires proposal ID and artifact kind")
	}
	if !validSubmissionID(proposal.StagingSubmissionID) {
		return errors.New("runtime output proposal must reference a staged submission ID")
	}
	if !validRuntimeDigest(proposal.Digest) {
		return errors.New("runtime output proposal requires a lowercase SHA-256 digest")
	}
	return nil
}

type RuntimeCheckpointRef struct {
	CheckpointID    string
	SessionID       string
	AdapterID       string
	AdapterVersion  string
	EntryPackDigest string
	LastSequence    uint64
	StateDigest     string
	CreatedAt       time.Time
}

// Checkpoints are opaque references; raw provider state, credentials and secrets
// are not represented in this shared session envelope.
type RuntimeFailure struct {
	Code      string
	Message   string
	Retryable bool
}

type RuntimeResult struct {
	SessionID      string
	AdapterID      string
	AdapterVersion string
	Outcome        RuntimeOutcome
	OccurredAt     time.Time
	Outputs        []RuntimeOutputProposal
	Checkpoint     *RuntimeCheckpointRef
	Failure        *RuntimeFailure
}

func ValidateRuntimeResult(input AdapterSessionInput, result RuntimeResult) error {
	if err := input.Validate(); err != nil {
		return err
	}
	if result.SessionID != input.SessionID || result.AdapterID != input.AdapterID ||
		result.AdapterVersion != input.AdapterVersion {
		return errors.New("runtime result identity does not match the managed session")
	}
	if result.OccurredAt.IsZero() || result.OccurredAt.Before(input.RequestedAt) {
		return errors.New("runtime result timestamp is missing or predates the session request")
	}
	switch result.Outcome {
	case RuntimeOutcomeCompleted, RuntimeOutcomeCancelled:
		if result.Failure != nil {
			return errors.New("completed/cancelled runtime result must not contain a failure")
		}
	case RuntimeOutcomeFailed:
		if result.Failure == nil || strings.TrimSpace(result.Failure.Code) == "" ||
			strings.TrimSpace(result.Failure.Message) == "" ||
			len(result.Failure.Message) > MaxRuntimeFailureMessageBytes {
			return errors.New("failed runtime result requires a bounded failure code and message")
		}
	default:
		return fmt.Errorf("unsupported terminal runtime outcome %q", result.Outcome)
	}
	seenProposals := make(map[string]bool, len(result.Outputs))
	for _, proposal := range result.Outputs {
		if err := proposal.Validate(); err != nil {
			return err
		}
		if seenProposals[proposal.ProposalID] {
			return fmt.Errorf("duplicate runtime output proposal ID %q", proposal.ProposalID)
		}
		seenProposals[proposal.ProposalID] = true
	}
	if result.Checkpoint != nil {
		checkpoint := result.Checkpoint
		if strings.TrimSpace(checkpoint.CheckpointID) == "" ||
			checkpoint.SessionID != input.SessionID ||
			checkpoint.AdapterID != input.AdapterID ||
			checkpoint.AdapterVersion != input.AdapterVersion ||
			checkpoint.EntryPackDigest != input.EntryPackDigest ||
			checkpoint.LastSequence == 0 ||
			!validRuntimeDigest(checkpoint.StateDigest) ||
			checkpoint.CreatedAt.IsZero() {
			return errors.New("runtime checkpoint reference is invalid or belongs to another session context")
		}
	}
	return nil
}

func validRuntimeEventKind(kind RuntimeEventKind) bool {
	switch kind {
	case RuntimeEventMessage, RuntimeEventStatus, RuntimeEventWaiting, RuntimeEventCheckpoint,
		RuntimeEventOutputProposal, RuntimeEventCompleted, RuntimeEventFailed:
		return true
	default:
		return false
	}
}

func validRuntimeDigest(digest string) bool {
	if len(digest) != 64 || strings.ToLower(digest) != digest {
		return false
	}
	decoded, err := hex.DecodeString(digest)
	return err == nil && len(decoded) == 32
}

func validSubmissionID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	decoded, err := hex.DecodeString(id)
	return err == nil && len(decoded) == 16
}
