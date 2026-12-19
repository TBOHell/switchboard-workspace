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

## Accepted sandbox backend decision

- [ADR-0028 — Bubblewrap with a systemd user scope as the managed sandbox backend](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md): accepted 2026-12-14. Supersedes the ADR-0023 evaluation proposal. io_uring is blocked and the reviewed seccomp allow list is the starting filter. The launcher, filter builder and regression drills remain pending.

## Accepted knowledge-first direction

Owner explicitly approved ADR-0030–0040 and all seven reviews on 2026-12-17. See [foundational principles](../vision/foundational-principles.md) and [integrated roadmap](../implementation/roadmap.md). Delivery sequence supersedes earlier serial milestone language; detailed proposed contracts and implementation status remain separate.
