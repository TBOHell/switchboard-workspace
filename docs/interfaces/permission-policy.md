# Permission policy contract — draft 0.1

**Status:** Proposed schema and evaluation order; owner review required.

## Policy subject
Project, agent role, adapter/runtime, session, tool, or human actor.

## Independent grant dimensions
- Filesystem: resource/path, operation (read/write/create/delete/execute), scope and expiry.
- Tool: tool ID/version, capability, parameters and session scope.
- Network: destination, protocol/port where enforceable, purpose, direction, data class, operation and expiry.
- Repository: repository ID, operation, branch/remote/target and protected status.
- Knowledge: project/source/item scope, operation (recall/excerpt/propose/verify/decide) and state transition authority.
- Publication: Agent Director destination/audience, included data classes, projection version and approval.
- Resources: CPU, memory, storage, processes, time, concurrency and rate limits.

## Evaluation
1. Identify actor/session and task from trusted Core state.
2. Apply system hard denials.
3. Apply project policy and declared authority.
4. Apply role/adapter capability restrictions.
5. Apply task-specific grants.
6. Require exact human approval where policy designates it.
7. Intersect policy grants with technically enforceable controls.
8. Deny when required enforcement is unavailable unless a documented owner-approved lower-assurance exception exists.
9. Issue short-lived, operation/target-scoped authorization and audit evidence.

Any applicable deny wins. Lower scopes cannot broaden higher-level grants. Effective permission is a restrictive intersection, not a union.

## Approval token semantics
Approval binds to reviewer authority, actor/session, operation/version, exact target/destination, parameters/content digest where practical, expected base/source version, expiry and preconditions. Any material change requires fresh approval. High-impact/destructive operations are single-use by default. Replay and expiry are rejected.

## Enforcement result
Every decision returns allowed/denied plus enforcement state (enforced, partly enforced, declared-only, unavailable), reason code, mechanism and audit reference. Policy permission and technical enforcement are separate facts.

## Defaults
Deny network; restrict filesystem to declared roots; no automatic tool authorization; no implicit repository write/integration; no implicit knowledge verification/decision; no external publication without review; finite resource budgets; no credential disclosure.

## Open
Exact structured selector syntax, inheritance details, approval token format and UI are pending owner review. See the Permission selector language and Permission evaluation documents.
