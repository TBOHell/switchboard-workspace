# Decision and status model

## Decision records
Accepted architecture decisions live in `decisions/accepted/`. Proposals live in `decisions/proposed/`. Superseded decisions retain a link to their replacement and remain historical.

## Separate decision from implementation
A decision can be Accepted while its implementation is Pending. An implementation can be Implemented but not Verified. A test can be Blocked or Not Yet Testable; neither means Pass.

## Required labels
- Draft
- Proposed
- Accepted
- Superseded
- Implemented
- Verified
- Blocked
- Deferred

## Change authority
The owner approves changes to accepted architecture, security boundaries, destructive workflows, external publication and protected-branch integration. Agents can recommend; they cannot create approval by confidence or repetition.


## Accepted permission decision

- [ADR-0025 — Session-scoped default-deny permissions](../../decisions/accepted/ADR-0025-session-scoped-permissions.md): accepted 2026-12-14. Implementation is an initial pure resolver; persistence and enforcement remain pending.
