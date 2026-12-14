# Agent adapter event protocol

**Status:** Draft 0.1 event contract; wire encoding, streaming/backpressure and provider-specific fidelity remain open.

## 1. Event envelope
Every event contains protocol version, unique event ID, session ID, monotonically increasing sequence number, UTC timestamp, adapter ID/version, event type, payload and optional provider request/correlation IDs.

The Core validates events against the schema and session state. Unknown required event types or malformed payloads fail the adapter session safely. Duplicate event IDs are idempotently ignored or acknowledged; conflicting duplicates fail. Sequence gaps are buffered only within a bounded reorder window; otherwise the session enters protocol-error handling.

## 2. Event families

| Family | Events | Required payload semantics |
|---|---|---|
| Session | accepted, started, waiting, completed, failed, cancelled | execution location/local boundary/model isolation; state, reason, timestamps and retryability |
| Message | received, sent | message ID, speaker kind/identity, ordered content parts, capture fidelity |
| Tool | requested, started, completed, failed | tool/capability/request ref, operation ID, authorization ref, result refs or error |
| Artifact | produced | artifact ID/type, content digest and staged content reference |
| Resource | usage, limit | sample time, CPU/memory/storage/process use, limit and action |
| Permission | denied | operation, target, denial reason and enforcement state |
| Checkpoint | created | checkpoint ID and immutable state manifest reference |
| Handoff | ready | handoff reference |

## 3. Content representation
Messages preserve boundaries, speaker and ordered content parts where adapter supports them. Content parts may be text, tool call/result, image reference, attachment reference or opaque provider payload. Each message declares capture fidelity: complete, partial, metadata-only or unavailable. Never invent missing message text or tool details.

Large artifacts are transferred through bounded staged references, not arbitrary host paths. The adapter supplies digest/size/type and a broker-issued artifact handle; Core validates and stores it before review.

## 4. Streaming and backpressure proposal
- Critical lifecycle, permission, tool and artifact events are never silently dropped.
- Resource samples may be coalesced to the latest value under load.
- Message output uses bounded buffers and explicit backpressure; adapter must pause or terminate safely rather than exhaust Core memory.
- Sequence numbers and durable event journal support reconnect/replay within retention.
- Cancellation is out-of-band and must remain responsive while message streams are backpressured.
- Timeout, adapter crash, provider disconnect and user cancellation are distinct terminal/interrupted reasons.

Exact queue sizes, replay window and cancellation latency are target/runtime measurements, not fixed by this draft.

## 5. Local versus remote execution
For local runtimes, execution location is local_process/local_model_service and model isolation is local_sandboxed. For remote APIs, execution location is remote_api and model isolation is remote_external; the local connector still has a local sandbox boundary. The event must not imply the remote model itself is contained by Podman/Bubblewrap.

## 6. Conformance
Test event ordering, duplicate/replay, malformed payload, missing capture data, tool permission denial, partial artifact, cancellation during stream, slow consumer/backpressure, provider disconnect, resource exhaustion and remote/local isolation labels across two adapters.
