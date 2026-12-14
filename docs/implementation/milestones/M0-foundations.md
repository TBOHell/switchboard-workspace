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
- Backup bundle format and M0 record restore drill.
- Minimal health/check command.
- Startup/shutdown and interrupted-operation recovery behavior.

## Out of scope
Desktop GUI; agent runtime; Gateway implementation; full SQLite Knowledge Engine; marketplace; remote desktop/multi-device sync; public TCP listener.

## Implementation slices
1. **M0.1 — Go and home bootstrap:** module, `sb check`, configured home resolution, private directory layout and symlink rejection.
2. **M0.2 — Safe record persistence:** same-directory temporary write, file sync, atomic rename and parent-directory sync; interruption/fault tests.
3. **M0.3 — Idempotency journal:** durable append-only operation records, cross-process writer lock, duplicate request handling and conflict detection.
4. **M0.4 — Runtime lifecycle:** single-instance lock, local-only IPC and versioned health request/response.
5. **M0.5 — Backup baseline:** manifest and restore-to-recovery-area for M0 project records.
6. **M0.6 — Offline and recovery gates:** offline test runner, startup recovery, shutdown and fault drills.

## Acceptance
- Interrupted write is old or new complete record, never mixed.
- Duplicate request ID does not apply a non-idempotent write twice; same key with different digest conflicts.
- Offline runner verifies core suite makes no network request.
- Backup restores project record set.
- Mixed project fixture declares Git authority, referenced asset authority, project-record authority and derived-index authority.
- Core single-instance and shutdown/recovery behavior is safe.
- IPC is local-only, restrictive and authenticated/authorized per request.
- No operation silently repairs an original file.

## Current implementation status
See [Phase B progress](../../../status/phase-b-progress.md). A passing unit test does not establish crash consistency or host security; fault-injection and target-environment evidence remain required.
