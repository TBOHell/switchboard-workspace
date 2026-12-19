# Knowledge API operation contract

**Status:** Draft 0.1 operation contract; operation-specific schemas are defined. Transport is specified separately and remains subject to owner review.


## Integrated V1 contract extension

Retain existing draft operations; specify authorized concept identity, alias resolution, relation proposals/scoped traversal, view membership, relevance evidence, source-linked context, job priority/cancel and correction/deletion lineage through same Core envelopes. Model replacement changes adapter not Knowledge API authority/IDs. Do not implement speculative endpoint names or DDL without review.

## 1. Boundary
The Knowledge API is the only supported interface for agents/tools to query or propose Knowledge Engine records. SQLite is never exposed to agents. The Core binds actor/session identity from authenticated local IPC and policy state; caller-supplied actor IDs are hints, not authority.

Every request carries schema version, request ID, optional idempotency key, project ID, operation, arguments and optional expected source/record version. Every response carries request ID, operation, status, optional operation-specific result/error, freshness, provenance references and audit event reference. See the [request schema](../../schemas/knowledge-api-request.schema.json), [response schema](../../schemas/knowledge-api-response.schema.json) and [Local API wire protocol](local-api-wire-protocol.md).

## 2. Operations

| Operation | Required arguments | Successful result | Authority |
|---|---|---|---|
| `source.register` | source kind, canonical identity, version key, locator, origin group | stable source ID, immutable source-version ID, created/existing flag | Core/Engine registers; caller cannot choose an existing ID to overwrite |
| `source.inspect` | source ID | lifecycle state and known versions/freshness | project-scoped read |
| `source.excerpt` | source ID, source-version ID, locator, max bytes | bounded excerpt with exact locator and truncation flag | permission-filtered read |
| `search.query` | query, limit; optional filters/cursor | hits with item state, text, exact evidence source/version/locator, freshness and score | access filtering before retrieval |
| `record.get` | item ID | typed knowledge item, evidence, freshness and state history | project-scoped read |
| `record.propose` | item kind, statement, evidence references | new Proposed item ID | agent/tool may propose, never self-verify |
| `record.verify` | item ID, method, evidence references | Verified state event/reference | authorized verifier only; evidence required |
| `decision.propose` | project ID, statement, source references | Proposed decision item | agent may propose |
| `decision.accept` | proposal ID, durable decision-record reference, approval reference | Decided item/decision ID | authorized owner/reviewer only |
| `source.mark_stale` | source ID, source-version ID, reason | updated stale state | Core/authorized watcher |
| `source.lifecycle` | source ID, lifecycle event | event ID and resulting lifecycle state | Core/authorized lifecycle handler |
| `provenance.trace` | target reference | typed source/derivation/decision graph with nodes and edges | project-scoped read |

## 3. Result contracts
- **Source registration:** `source_id`, `source_version_id`, `created`, and whether the source identity already existed.
- **Source inspection:** source lifecycle plus each known source version and freshness.
- **Excerpt:** exact source/version/locator, bounded text and truncation indicator.
- **Search:** hits, total, optional cursor; every hit includes a knowledge item ID/kind/state, excerpt/statement, exact evidence locators and freshness. Partial results require explicit warning records.
- **Record get:** typed knowledge item (ID, kind, state, statement, author, timestamp, confidence if present, version) plus typed evidence (source ID, immutable version ID, exact locator, role, independence group and source freshness). Optional state history lists actor, method and evidence for every transition.
- **Proposal:** item ID, Proposed state and creation status.
- **Verification:** item ID, Verified state and immutable verification reference.
- **Decision:** decision ID, item ID, Decided state and durable project decision-record reference.
- **Lifecycle:** source ID, lifecycle event ID and resulting lifecycle state.
- **Provenance trace:** typed nodes (source, source version, extraction run, knowledge item, decision, message, artifact, submission or processor) and typed edges (derived from, supports, counters, produced by, supersedes, decided from, includes, reviewed by or published as).

Generic opaque item/provenance objects are not accepted as the long-term contract. Fields are explicit in the response schema; extensions require a versioned schema change.

## 4. State rules
- Extraction creates Extracted records.
- Agent interpretation/relationship submission creates Proposed records.
- Verified requires a recorded method and evidence, performed by an authorized verifier.
- Decided requires an authorized approval and durable project decision record.
- Confidence never promotes state.
- Claims with one shared origin group do not count as independent corroboration.
- A source version is immutable. New content creates a new source version and invalidates dependent derivatives.

## 5. Idempotency and concurrency
Mutating requests use idempotency keys scoped to actor/project/operation. Repeating the same key and same request returns the original operation/result. Reusing a key with different material parameters returns conflict. Source registration is idempotent by canonical identity/version policy; identical content does not merge distinct source identities unless identity policy says so.

Expected-version checks protect proposals/decisions from stale context. Long parsing/research occurs outside database write transactions. Results are committed in bounded transactions.

## 6. Errors
Structured errors include stable code/class, safe message, retryability, target reference and remediation hint where appropriate. Classes: denied, conflict, invalid, not found, unavailable, busy, stale, partial, failed, interrupted. Do not leak unauthorized source existence or secret values. Partial results include explicit warnings and are not represented as complete success.

## 7. Transport and security
Use the Local API wire protocol. Sandboxes receive a scoped broker that exposes only authorized operations. Network access is not part of the Knowledge API; external access is mediated by Gateway. All operations are audited with content-minimized summaries.

## 8. Acceptance
Fixtures cover every operation, invalid arguments, unauthorized project/source, stale version, duplicate idempotency key, conflicting replay, source deletion, partial processor result, permission change during request and audit record creation. Every recall result can be traced to exact source version and locator.
