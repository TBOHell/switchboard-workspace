# Agent adapter event protocol

**Status:** Draft 0.1 event contract; payload schema exists. Transport uses the proposed Local API wire protocol.

## 1. Event envelope
Every event contains protocol version, unique event ID, session ID, monotonically increasing sequence number, UTC timestamp, adapter ID/version, event type, payload and optional provider request/correlation IDs. The schema is `schemas/agent-event.schema.json`.

The Core validates events against the schema and session state. Unknown required event types or malformed payloads fail the adapter session safely. Duplicate event IDs with identical content are acknowledged idempotently; conflicting reuse fails. Sequence gaps trigger bounded retransmission/recovery; an unresolved gap becomes a protocol error.

## 2. Event families

| Family | Events | Required payload semantics |
|---|---|---|
| Session | accepted, started, waiting, completed, failed, cancelled | execution location/local boundary/model isolation; state, reason, timestamps and retryability |
| Message | received, sent | message ID, speaker kind/identity, ordered content parts, capture fidelity |
| Tool | requested, started, completed, failed | tool/capability/request ref, operation ID, authorization ref, result refs or error |
| Artifact | produced | artifact ID/type, content digest and broker-issued staged content reference |
| Resource | usage, limit | sample time, CPU/memory/storage/process use, limit and action |
| Permission | denied | operation, target, denial reason and enforcement state |
| Checkpoint | created | checkpoint ID and immutable state manifest reference |
| Handoff | ready | handoff reference |

## 3. Content representation
Messages preserve boundaries, speaker and ordered content parts where adapter supports them. Content parts may be text, tool call/result, image reference, attachment reference or opaque provider payload. Each message declares capture fidelity: complete, partial, metadata-only or unavailable. Never invent missing message text or tool details.

Large artifacts are transferred through bounded staged references, not arbitrary host paths. The adapter supplies digest/size/type and a broker-issued artifact handle; Core validates and stores it before review.

## 4. Delivery, streaming and backpressure
- Critical lifecycle, message, permission, tool and artifact events are persisted before acknowledgement; the adapter retains unacknowledged events for retry within configured limits.
- Event IDs make retries idempotent. Sequence numbers are strictly increasing for a session.
- Resource samples may be coalesced to the latest value under load; critical events may not be dropped or coalesced.
- Message output uses bounded buffers and explicit backpressure; adapter must pause or terminate safely rather than exhaust Core memory.
- Cancellation uses a separate control channel and remains responsive while message streams are backpressured.
- Timeout, adapter crash, provider disconnect and user cancellation are distinct terminal/interrupted reasons.

Buffer sizes, retry window and cancellation latency are measured for each adapter/runtime; they are not assumed to be universal.

## 5. Local versus remote execution
For local runtimes, execution location is local_process/local_model_service and model isolation is local_sandboxed. For remote APIs, execution location is remote_api and model isolation is remote_external; the local connector still has a local sandbox boundary. The event must not imply the remote model itself is contained by Podman/Bubblewrap.

## 6. Conformance
Test event ordering, duplicate/replay, malformed payload, missing capture data, tool permission denial, partial artifact, cancellation during stream, slow consumer/backpressure, provider disconnect, resource exhaustion and remote/local isolation labels across two adapters.
