# Permission policy contract — draft 0.1

**Status:** Proposed schema and evaluation order; owner review required.

## Policy subject
Project, agent role, adapter/runtime, session, tool, or human actor.

## Independent grant dimensions
- Filesystem: resource/path, operation (read/write/create/delete/execute), scope and expiry.
- Tool: tool ID/version, capability, parameters and session scope.
- Network: destination, protocol/port where enforceable, purpose, direction, data class, operation and expiry.
- Repository: repository ID, operation, branch/remote/target and protected status.
- Resources: CPU, memory, storage, processes, time, concurrency and rate limits.

## Evaluation
1. Identify actor/session and task.
2. Load system safety policy.
3. Load project authority and policy.
4. Load role requirements and adapter capability.
5. Apply task-specific grants and approved exceptions.
6. Intersect grants with technically enforceable mechanisms.
7. Deny when required enforcement is unavailable, unless a documented owner-approved lower-assurance mode is permitted.
8. Record decision and enforcement evidence.

## Approval token semantics
Approval binds to actor/session, operation, target, parameters/content fingerprint where practical, destination, expiry and preconditions. Any material change requires fresh approval. Approvals are single-use for destructive/high-impact operations unless explicitly designed otherwise. Replay and expiry are rejected.

## Enforcement result
Every decision returns allowed/denied plus enforcement state (enforced, partly enforced, declared-only, unavailable), reason code, mechanism and audit reference.

## Defaults
Deny network; restrict filesystem to declared paths; no automatic tool authorization; no implicit repository write/integration; finite resource budgets; no credential disclosure.

## Open
Exact policy language, selector syntax, inheritance and approval UX are pending owner review.
