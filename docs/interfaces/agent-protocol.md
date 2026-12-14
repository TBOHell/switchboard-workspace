# Agent adapter event protocol — draft 0.1

**Status:** Proposed protocol semantics; wire encoding/versioning requires review.

## Purpose
Normalize lifecycle and message exchange across agent providers without forcing a shared provider-specific chat format.

## Session state
`created -> resolving -> preparing -> running -> waiting -> stopping -> completed | failed | cancelled`.
State transitions are validated and audited. A terminal session cannot silently resume; continuation creates a new session linked to prior handoff/checkpoint.

## Event envelope
Every event carries:
- Protocol version.
- Event ID and session ID.
- Sequence number.
- Timestamp.
- Adapter ID/version and runtime identity.
- Event type.
- Payload.
- Correlation/request ID where applicable.

## Event types
- session.accepted / session.started / session.waiting / session.completed / session.failed / session.cancelled
- message.received / message.sent (when adapter supports)
- tool.requested / tool.started / tool.completed / tool.failed
- artifact.produced
- resource.usage / resource.limit
- permission.denied
- checkpoint.created
- handoff.ready

## Control operations
Start, send task/context, grant a scoped tool operation, cancel, stop, request status and retrieve staged artifacts. The adapter does not authorize itself; core services resolve every operation.

## Message representation
Preserve speaker/role, content parts, timestamps, source/provider, and tool call/result boundaries where supported. Mark unavailable metadata explicitly; never fabricate provider events.

## Failure semantics
Timeouts, partial output, adapter crash, lost connection, cancellation and resource-limit termination are distinct outcomes. Preserve partial output in staging when safe and mark incomplete. Cleanup only after capture.

## Conformance tests
Sequence validity, duplicate event idempotency, cancellation latency/semantics, malformed output, timeout, partial result, permission refusal, and equivalent role/task policy across two adapters.
