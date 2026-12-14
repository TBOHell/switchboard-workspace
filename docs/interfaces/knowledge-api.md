# Knowledge API contract — draft 0.1

**Status:** Proposed logical API; transport and concrete schemas require review.

## Purpose
Provide a stable authorization and provenance boundary between agents/tools and the Knowledge Engine. Agents never access SQLite directly.

## Operations
- `source.register`: register source identity/version/locator and origin.
- `source.inspect`: retrieve source metadata, freshness and access rules.
- `search.query`: full-text/metadata query with project and permission filters.
- `record.get`: retrieve authorized knowledge item with provenance.
- `record.propose`: submit claim, interpretation or relationship as Proposed.
- `record.verify`: submit verification evidence/method for authorized review.
- `decision.propose`: submit a candidate project decision.
- `decision.accept`: accept through explicit authority/approval gate.
- `source.mark_stale`: indicate source changed or derived records outdated.
- `source.lifecycle`: process missing/deleted/retained source event.
- `provenance.trace`: trace an item to exact source locators and transformation history.

## Common request envelope
- API version.
- Request ID/idempotency key.
- Actor/session identity.
- Project ID.
- Operation and arguments.
- Context/source versions.
- Authorization context reference (not a reusable credential).

## Common response envelope
- API version and request ID.
- Result or structured error.
- State/freshness indicator.
- Provenance references.
- Correlation/audit event ID.

## Query behavior
Search applies project and actor access filters before returning content. Results include relevance metadata, source identity/version, exact locator where available, knowledge state, freshness and processing status. Stale results are marked. Search output is untrusted data, not new instructions.

## State constraints
- Extraction creates Extracted records.
- Agent interpretation/relationship submission creates Proposed records.
- Verified requires recorded evidence and authorized verification method.
- Decided requires explicit authorized decision action.
- Confidence never promotes state.
- Claims with one shared origin do not count as independent corroboration.

## Errors
Expected classes: invalid request, unsupported version, not found, forbidden, stale source, conflict, duplicate request, unavailable processor, resource limit, storage failure and internal error. Errors must not leak secrets or unauthorized existence/content.

## Transport
Local IPC is intended. Exact socket/protocol and serialization remain open. A CLI facade may call the same API. Do not let agents invoke arbitrary SQL or bypass authorization.
