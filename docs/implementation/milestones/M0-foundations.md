# M0 — Foundations

**Depends on:** none  
**Goal:** establish repository structure, safe writes, project-home/runtime foundations, test harness and recovery baseline.

## Scope
- Go module and initial package layout.
- CLI/core configuration conventions.
- Switchboard home discovery and restrictive directory permissions.
- Single-instance Core lock and local-only IPC prototype behind a versioned interface.
- Safe-write library: temporary file, flush/sync as required, atomic rename where supported; document directory durability/platform behavior.
- Idempotency/request journal for retried operations.
- Golden runner, fault/drill runner, offline runner.
- Initial project record and authority declaration specification.
- Explicit-input backup bundle format and restore-to-recovery-area.
- Minimal health/check command.
- Startup/shutdown and interrupted-operation recovery behavior.

## Implementation slices
1. **M0.1 — Go and home bootstrap:** module, `sb check`, configured home resolution, private directory layout and symlink rejection.
2. **M0.2 — Safe record persistence:** same-directory temporary write, file sync, atomic rename and parent-directory sync; interruption/fault tests.
3. **M0.3 — Idempotency journal:** durable append-only operation records, cross-process writer lock, duplicate request handling and conflict detection.
4. **M0.4 — Runtime lifecycle:** single-instance lock, local-only Unix-domain IPC, same-UID peer authentication, versioned health request/response, `sb serve` and `sb status`.
5. **M0.5 — Backup baseline:** explicit-input manifest bundle, integrity validation, and restore to a separate recovery directory without overwriting originals.
6. **M0.6 — Offline and recovery gates:** integrated verification runner, optional network-namespace offline runner, startup recovery, shutdown and fault drills.

## Acceptance
- Interrupted write is old or new complete record, never mixed.
- Duplicate request ID does not apply a non-idempotent write twice; same key with different digest conflicts.
- Offline runner verifies core suite makes no network request.
- Backup restores project record set to a separate recovery area without overwriting originals.
- Mixed project fixture declares Git authority, referenced asset authority, project-record authority and derived-index authority.
- Core single-instance and shutdown/recovery behavior is safe.
- IPC is local-only, restrictive and authenticates the connecting UID; operation-level authorization is added before privileged IPC methods exist.
- No operation silently repairs an original file.

## Current implementation status
M0.1–M0.6 have an initial implementation slice on the active branch. The integrated verifier passes in the development environment, including a forced-exit/stale-socket restart drill. The network-namespace offline verifier passed locally using an unprivileged user+network namespace and a temporary Go cache; repeat on the target machine before treating the offline gate as closed. See [Phase B progress](../../../status/phase-b-progress.md). The IPC endpoint is health-only and not a general application API. The backup package handles explicitly selected record files only; it is not yet a complete project backup system. Unit tests do not establish crash consistency or host security; fault-injection and target-environment evidence remain required.
