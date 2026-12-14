# M0 — Foundations

**Depends on:** none  
**Goal:** establish repository structure, test harness, crash-safe record primitives and recovery baseline.

## Scope
- Go module and initial package layout.
- CLI/core configuration conventions.
- Safe-write library: temporary file, flush/sync as required, atomic rename where supported; document directory durability/platform behavior.
- Idempotency/request journal for retried operations.
- Golden runner, fault/drill runner, offline runner.
- Initial project record and authority declaration specification.
- Backup bundle format and M0 record restore drill.
- Minimal health/check command.

## Out of scope
Desktop GUI; agent runtime; Gateway implementation; full SQLite Knowledge Engine; marketplace; remote desktop/multi-device sync.

## Acceptance
- Interrupted write is old or new complete record, never mixed.
- Duplicate request ID does not apply a non-idempotent write twice.
- Offline runner verifies core suite makes no network request.
- Backup restores project record set.
- Mixed project fixture declares Git authority, referenced asset authority, project-record authority and derived-index authority.
- No operation silently repairs an original file.
