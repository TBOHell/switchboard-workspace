# ADR-0049 — Remember source-linked concepts and reviews

Accepted by the owner on 2026-12-18.

## Context

The desktop rehearsal can locate terms and compare two authorized documents. Its working index ends with the read session. The current catalog verifies its full schema, and ADR-0042 grants reads only. Saving derived knowledge requires a distinct owner choice.

## Decision

Offer an explicit **Remember concepts** action for a selected managed document and its current revision. Explain that derived information can reveal sensitive subjects. Record project-scoped stable concept IDs, labels, alias provenance, asset ID, revision, source digest, offsets, extraction method and version, and typed relationship proposals in the existing SQLite catalog using a new verified migration. Do not keep another copy of the passage, questions or session grants. Tags and user views remain separate.

Treat shared mentions as suggestions. Preserve owner acceptance, rejection and corrections as review events. Never merge identities solely because labels match. Revalidate every contributing source before exposing a link, count or quote. Suppress stale dependencies immediately. A new revision needs a new explicit save. Revocation ends access. A separate forget action should preview affected records and disclose backup retention before removal. No automatic indexing, cross-project sharing, model access or destruction.

## Alternatives and effects

Session-only extraction minimizes retained information but loses reviews. A dedicated graph service introduces another operational and recovery boundary. Relational joins passed a small restart trial with both driver candidates. The Library, Knowledge Engine, Librarian, desktop and backup inventory must preserve identities and review lineage through recovery.

## Evidence still required

Before enabling persistence, test a disposable catalog upgrade and rollback, old-client refusal, hostile rows, changed permissions, rejected and ambiguous links, recovery of reviews, storage cost and Latitude performance. The trial tables are disposable and do not define production DDL. Approval of this direction does not authorize changing an installed catalog or processing live documents.
