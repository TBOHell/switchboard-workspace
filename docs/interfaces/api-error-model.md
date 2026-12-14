# Core API error and idempotency model

**Status:** Proposed common contract for CLI, GUI, adapters and internal callers.

## Response classes
- **Success:** operation completed and result reference is durable.
- **Accepted:** asynchronous operation/job was durably queued; not yet complete.
- **Denied:** policy or approval refused operation.
- **Conflict:** expected version/state differs from current state.
- **Invalid:** malformed request or unsupported value.
- **NotFound:** target does not exist within caller's authorized scope.
- **Unavailable:** dependency, Gateway, runtime or storage is unavailable.
- **Busy:** resource is temporarily locked or at concurrency limit.
- **Stale:** source/context/approval is no longer current.
- **Partial:** operation produced partial effects; recovery record required.
- **Failed:** operation failed without known partial effects.
- **Interrupted:** outcome uncertain; inspect operation journal before retry.

## Error envelope
Fields: schema version, request ID, operation ID if created, stable error code, class, safe human message, retryability, affected target reference, expected/current version where safe, remediation hint and correlation ID. Never include stack traces, secrets or unauthorized content in user-facing errors.

## Idempotency
Side-effecting operations accept an idempotency key scoped to actor/project/operation. Same key + same normalized request returns original result. Same key + different request returns Conflict. Key retention must exceed the maximum client retry window and be included in recovery policy.

Read-only queries need not use idempotency keys. A timed-out operation returns outcome-unknown until journal inspection establishes result; callers must not blindly repeat.

## Version preconditions
Mutation requests may include expected record version, source fingerprint, Git base commit or submission digest. Mismatch returns Stale/Conflict and does not apply mutation.

## Cancellation
Cancellation is best-effort for external processes. API distinguishes cancellation requested from process stopped and cleanup complete. Partial side effects remain visible and require recovery.
