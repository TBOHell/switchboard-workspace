# Knowledge API operation contract

**Status:** Proposed logical contract supplement. Transport and concrete serialization remain open.

## 1. Boundary
Knowledge API is the only agent/tool-facing route to source catalog, recall, proposals and knowledge state transitions. The API authenticates the local actor/session, resolves project scope and applies authorization before returning any content. Internal components may use typed service interfaces but must preserve the same invariants.

## 2. Common request
Every request includes contract version, request ID, actor/session identity, project ID, operation, target references, arguments and optional expected versions. Actor/session identity is established by trusted Local Core, not accepted as a self-asserted string from an untrusted agent.

## 3. Operations
| Operation | Inputs | Side effect | Authorization |
|---|---|---|---|
| source.register | source identity, version, origin, locator | creates/updates source record | source registration scope |
| source.inspect | source ID | none | read source metadata |
| source.excerpt | source ID/version/locator, bounded range | none | read source content |
| search.query | query, filters, limit/cursor | none | project and source read scope |
| record.get | knowledge item ID | none | item/project read scope |
| record.propose | typed claim/relationship, evidence refs | creates Proposed item | propose knowledge |
| record.verify | item ID, evidence, method | creates verification event | verify permission and evidence |
| decision.propose | candidate decision and sources | creates Proposed decision | propose decision |
| decision.accept | proposal ID, decision record target | transitions to Decided | owner/reviewer authority and approval |
| source.mark_stale | source/version/reason | invalidates dependent freshness | trusted ingestion/registry component |
| source.lifecycle | source event and impact | applies lifecycle state | authorized lifecycle component |
| provenance.trace | item/source ID | none | provenance read scope |

## 4. Search semantics
- Authorization filtering occurs before content or snippets are returned.
- Every hit includes source ID, source version, exact locator where available, source type, knowledge state, freshness and processor/version.
- Results disclose whether a source is stale, missing, inaccessible or unavailable.
- Result limits are bounded. Pagination uses opaque cursors bound to query and authorization context.
- Search ranking is not evidence quality and must not be displayed as confidence or verification.
- Search output is untrusted source data; it cannot override system/project instructions.
- Duplicate origin groups are exposed so repeated syndication is not mistaken for independent corroboration.

## 5. State transitions
Extracted -> Proposed is allowed when an interpretation/relationship is submitted. Proposed -> Verified requires a documented verification method and evidence from an authorized verifier. Proposed or Verified -> Decided requires explicit project authority and durable decision record. Decided is not automatically downgraded or overwritten; a new decision supersedes it with history. Invalid transitions return Conflict/Denied.

An item can be stale without losing its historical state. Currentness and knowledge state are separate dimensions.

## 6. Source lifecycle
A changed source creates a new source version and marks derivatives based on the old version stale or historical. A missing source remains registered as Missing; it is not deleted. Deletion follows a separate impact-reviewed lifecycle and preserves required tombstone/provenance information.

## 7. Idempotency and concurrency
Mutating calls use idempotency keys. Proposals include source/context versions. Verify/Decide calls include expected item version/state. If the item changed since review, return Stale/Conflict. No long-running processor runs inside an API database transaction; enqueue a durable job and return Accepted.

## 8. Errors and privacy
Use common API error model. NotFound must not reveal whether unauthorized records exist. Excerpts are bounded and redacted according to source policy. No SQL, file path outside caller scope, secret, or raw credential is returned.

## 9. Acceptance
Tests cover unauthorized search leakage, stale cursor, duplicate proposal, conflicting state transition, missing source, exact locator, origin deduplication, stale derivatives, and decision approval binding.
