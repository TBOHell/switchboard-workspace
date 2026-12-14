# Agent adapter event protocol — draft 0.1

**Status:** Proposed protocol semantics; wire encoding/versioning requires review.

## Purpose
Normalize lifecycle and message exchange across agent providers without forcing a shared provider-specific chat format.

## Session state
`Requested -> Resolving -> Preparing -> Ready -> Running <-> Waiting -> Stopping -> Capturing -> Completed | Failed | Cancelled`. Interrupted sessions require recovery inspection and never auto-resume. See the detailed [managed session state machine](../specifications/agent-session-state-machine.md).

## Event envelope
Every event carries:
- Protocol version.
- Event ID and session ID.
- Monotonic sequence number within the session.
- Timestamp.
- Adapter ID/version and runtime identity.
- Event type.
- Payload.
- Correlation/request ID where applicable.

Duplicate event IDs are idempotently ignored or return the original acknowledgement. Sequence gaps are detectable; out-of-order events are buffered only within a bounded window, otherwise session enters a protocol-error state.

## Event types
- session.accepted / session.started / session.waiting / session.stopping / session.completed / session.failed / session.cancelled / session.interrupted
- message.received / message.sent (when adapter supports)
- permission.requested / permission.denied
- tool.requested / tool.started / tool.completed / tool.failed
- artifact.produced
- resource.usage / resource.limit
- checkpoint.created
- handoff.ready

## Control operations
Start, send task/context, request scoped permission, cancel, stop, request status and retrieve staged artifacts. The adapter does not authorize itself; core services resolve every operation.

## Message representation
Preserve speaker/role, content parts, timestamps, source/provider, and tool call/result boundaries where supported. Mark unavailable metadata explicitly; never fabricate provider events.

## Streaming and backpressure
Adapter output is consumed through a bounded event channel. If the consumer falls behind, apply explicit backpressure or spool to bounded durable storage. Never silently drop permission, lifecycle, tool-result or artifact events. Low-priority progress events may be coalesced under a documented policy.

## Failure semantics
Timeouts, partial output, adapter crash, lost connection, cancellation and resource-limit termination are distinct outcomes. Preserve partial output in staging when safe and mark incomplete. Cleanup only after capture.

## Conformance tests
Sequence validity, duplicate event idempotency, out-of-order event handling, backpressure, cancellation latency/semantics, malformed output, timeout, partial result, permission refusal, and equivalent role/task policy across two adapters.
