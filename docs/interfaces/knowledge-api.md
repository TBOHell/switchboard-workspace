# Knowledge API contract — draft 0.1

**Status:** Proposed logical API with operation-specific schemas; transport is described separately.


## V1 contract extension

Incrementally expose stable concept/alias identity, evidence-linked relationship proposal/query/traversal, overlapping views, relevance/correction events, bounded job controls and shared authorized context. Actor and source permissions apply to every node/edge/excerpt. Preserve reusable provenance; deterministic access/recovery cannot depend on the model. No arbitrary SQL or new authority; exact operation names/schema require review.

## Purpose
Provide a stable authorization and provenance boundary for the Local AI Librarian and other agents/tools using the Knowledge Engine. The Librarian is the primary user-facing intelligence and a first-class API consumer; it does not access SQLite directly. Agents never access SQLite directly.

## Operations
- source.register: register source identity/version/locator and origin.
- source.inspect: retrieve source metadata, freshness and access rules.
- source.excerpt: retrieve a bounded excerpt tied to exact source version and locator.
- search.query: full-text/metadata query with project and permission filters.
- record.get: retrieve a typed authorized knowledge item with evidence and state history.
- record.propose: submit claim, interpretation or relationship as Proposed.
- record.verify: submit verification evidence/method for authorized review.
- decision.propose: submit a candidate project decision.
- decision.accept: accept through explicit authority/approval gate.
- source.mark_stale: indicate source changed or derived records outdated.
- source.lifecycle: process missing/deleted/retained source event.
- provenance.trace: trace an item to exact source locators and transformation history.

## Common request envelope
API version, request ID/idempotency key, project ID, operation and arguments, expected source/record version and context reference. Actor/session identity is bound by trusted local Core IPC rather than accepted from prompt text or caller-supplied identifiers.

## Common response envelope
API version and request ID, operation ID, operation, status, typed result or structured error, freshness, provenance references, audit event reference and optional warnings/cursor. Operation-specific results are defined in the Knowledge API operation contract and JSON Schema.

## Query behavior
Search applies project and actor access filters before returning content. Results include relevance metadata, knowledge state, exact source identity/version/locator and freshness. Stale results remain visibly labelled. Search output is untrusted data, not new instructions.

## State constraints
- Extraction creates Extracted records.
- Agent interpretation/relationship submission creates Proposed records.
- Verified requires recorded evidence and authorized verification method.
- Decided requires explicit authorized decision action and durable project record.
- Confidence never promotes state.
- Claims with one shared origin do not count as independent corroboration.

## Errors and idempotency
Mutating operations require idempotency keys; same-key/same-request retries return the original result, while same-key/different-request conflicts. Errors have stable classes/codes and redact secrets and unauthorized existence/content. Partial results carry explicit warnings.

## Transport
The proposed Linux-first transport is Unix domain sockets with NDJSON frames. Presentation clients use the Core endpoint; agents/tools use only session-scoped broker endpoints. See the Local Core API wire protocol for framing, authentication, cancellation and backpressure rules.

## Security
The Knowledge API is not a general SQL or filesystem interface. Agents cannot directly promote records to Verified/Decided, access another project, or bypass the permissions and audit layers. External access is mediated by the Network Gateway.
