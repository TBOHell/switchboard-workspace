# Local Core API wire protocol — proposed 0.1

**Status:** Recommended Linux-first wire contract. The API is logically defined; transport approval remains open.

## 1. Transport choice
Use Unix domain stream sockets (AF_UNIX) on Linux. Do not expose the Local Core API on TCP by default. Application, Workspace and CLI use the same Core endpoint. Managed agents/tools never receive that unrestricted endpoint; each session receives a broker endpoint exposing only its authorized operation set.

Candidate endpoint:
- Core: `$XDG_RUNTIME_DIR/switchboard/core.sock`
- Session broker: `$XDG_RUNTIME_DIR/switchboard/sessions/<session-id>/broker.sock`

The runtime directory and socket are owned by the user and use restrictive permissions. The exact paths are configuration details, not a public API guarantee.

## 2. Framing and serialization
Use UTF-8 newline-delimited JSON (NDJSON), one JSON object per frame. Each frame ends with one LF byte. Embedded newlines in strings are JSON-escaped. A frame is complete only after LF; partial frames remain buffered within a bounded limit.

Control/request/response frames are limited to 1 MiB by default. Larger artifacts use broker-issued handles and a separate bounded transfer path; do not put arbitrary large file payloads or host paths inside API JSON.

All frames include a protocol/schema version and request/event correlation ID. Unknown major protocol versions fail closed. Unknown optional fields may be ignored only where the schema explicitly permits; authorization-affecting unknown fields are rejected.

## 3. Request/response
A request carries `schema_version`, `request_id`, optional `idempotency_key`, project, operation, arguments, expected version and optional context manifest reference. A response echoes `request_id` and carries operation/status plus either an operation-specific result or structured error. Mutating operations require idempotency keys. A response is not a promise that an asynchronous operation has completed unless status/result says so.

The Knowledge API request and response schemas are the normative payload shapes. The Core derives actor/session identity from the authenticated connection and Core session registry; caller-supplied actor IDs are not authority.

### Implemented subset (2026-12-16)
The Core socket at `<home>/runtime/core.sock` takes NDJSON requests with `version` and `action`. Built actions: `health`, `target.add` and `run.start` (`request_id`, `idempotency_key`, `project`, `target`, `path`, all required). Unknown fields are refused, requests are limited to 16 KiB, and the reply echoes `request_id`. The idempotency key is required but not yet stored; `target.add` is safe to repeat because registering the same folder again changes nothing. Only the owner's own user account (peer UID) is accepted; no session capability exists yet.

`run.start` (`request_id`, `idempotency_key`, `project`, `target`, `profile`, `command`, all required; at most 256 arguments; `command[0]` must be an absolute, clean path) starts one sandboxed run. Sending it is the owner's approval for that run only: Core makes an in-memory session and a one-use exact `sandbox.run` grant, revokes and removes both when the run ends, and saves the run record. A used idempotency key is refused. The reply is a stream of NDJSON frames on the same connection: output frames with `version`, `request_id`, `stream` (`stdout` or `stderr`) and base64 `data` of at most 32 KiB, then one final frame with `done: true`, `ok`, `error` and `result` (`run_id`, `session_id`, `grant_id`, `started`, `exit_code`, `signal`, `enforcement`, `reasons`, `disk_breach`, `changes`). One request per connection; closing the connection cancels the run, and Core still saves its record.

`run.review` (`request_id`, `run_id`) and `run.apply` (`request_id`, `run_id`, `digest`) act on one run's kept changes. Any other field (`idempotency_key`, `project`, `target`, `path`, `profile`, `command`) is refused; `run.review` refuses `digest`. `run_id` is at most 128 bytes and `digest` at most 64. `run.review` replies with `review`: `run_id`, `project`, `target`, `path`, `changes` (each `kind`, `type`, `path`, `bytes`), `total_bytes`, `digest` (the first 12 hex characters of the sealed submission digest), `stale` with `stale_reason`, `git`, and `applied` when an apply is already recorded. `run.apply` is the owner's approval of exactly the sealed submission whose digest starts with the typed `digest` (12 to 64 lowercase hex). Core seals the run's changes again, refuses if the digest no longer matches, if any original changed since the run started or if the target is a Git working copy, then writes the changes through the staging apply path (journal, lock, copies of replaced files). The reply carries `apply` (`outcome`, `applied`, `total`, `stale`, `kept`, `evidence`, `reason`, `recovered`, `replayed`), also alongside an error when an apply started. A run's submission is applied at most once; repeating `run.apply` returns the recorded outcome with `replayed: true`. An older Core replies `unsupported action`.

## 4. Authentication and authorization
Use OS peer credentials (Linux `SO_PEERCRED`) as one identity signal, combined with a Core-issued short-lived session capability for scoped broker operations. Peer UID alone is insufficient to grant project authority. The capability is bound to session, project, operation set, target scope, policy version and expiry.

A session capability is not a provider credential. It authorizes only the brokered Switchboard actions needed by that session. Never place Git, cloud, marketplace or other reusable credentials in the sandbox.

Core reauthorizes each operation. Revocation invalidates the capability and closes broker channels where possible. Restarting Core invalidates old session capabilities; recovery issues new ones only after session inspection.

## 5. Event stream
Agent adapter events use the [Agent Event Protocol](agent-protocol.md) schema. Use a separate session event stream or dedicated broker channel so cancellation/control requests remain responsive while output is backpressured.

Event IDs are idempotency keys. Sequence numbers are strictly increasing per session. Core durably records critical lifecycle, message, tool and artifact events before acknowledging them. Retransmission of the same event ID and identical digest is acknowledged idempotently; conflicting reuse is a protocol error.

Resource telemetry may be coalesced. Critical events are never silently dropped. Buffers are bounded; a slow consumer applies backpressure or causes a controlled session failure rather than unbounded memory growth.

## 6. Cancellation and deadlines
Every request has a Core-enforced deadline. Long-running work returns an operation ID and may be polled/subscribed to; it does not hold an API connection indefinitely. Cancellation is a separate control operation and must not wait behind bulk artifact transfer. Cancellation is cooperative first, then enforced by the Sandbox Manager after a measured grace period.

## 7. Error handling
Malformed JSON, invalid frame boundaries, oversized frames, unsupported versions and authentication failures are rejected. Errors are structured and redacted; they do not disclose secret values or unauthorized project/source existence. A broken connection does not prove an operation failed: query its operation ID/idempotency key before retry.

## 8. Acceptance
Test peer identity spoofing, wrong session capability, expired/replayed capability, cross-project target substitution, oversized/partial frames, malformed JSON, duplicate request/event IDs, sequence gaps, slow event consumer, cancellation under backpressure, Core restart revocation and absence of an unintended TCP listener.
