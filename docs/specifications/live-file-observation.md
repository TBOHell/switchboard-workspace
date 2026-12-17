# Live file observation and stable revision registration

**Status:** Proposed M4 behavior contract.


## V1 incremental freshness

Cycle 3 delivers minimum supported stable-save registration and dependent refresh. Richer app/package profiles follow. Watcher events are hints; use stable revision evidence, authorized bounded resource-aware jobs and persisted provenance; no full-corpus rescan default.

## 1. Principle
Filesystem watcher events are hints that something may have changed. They are not proof of a completed save and are not a source of asset identity. Periodic reconciliation is required because events can be coalesced, dropped or missed during sleep, process restart or filesystem failure.

## 2. Observation model
A watched root declares asset scope, exclusions, symlink policy, polling/reconciliation schedule, application save profiles and resource budget. Floor Watch records observed paths/events and schedules candidate inspection. It never writes to original files.

## 3. Stable-save profile
A profile may define:
- Event patterns (write, close, rename, temp-file replacement).
- Quiet period and maximum wait.
- Expected file/package membership.
- Application-specific completion marker or lock behavior if reliable.
- Size/mtime/fingerprint recheck count.
- Retry/backoff and error handling.

A default quiet period is only a measured starting value, not a universal rule. If no reliable completion signal exists, the system may only report probable stability; high-risk processors wait for explicit confirmation or stronger evidence.

## 4. Candidate verification
1. Observe candidate event/path.
2. Resolve declared root and symlink policy.
3. Check file type/size/resource limits.
4. Wait for profile's quiet/completion criteria.
5. Capture stat and open/read source.
6. Recheck stat/fingerprint after read.
7. If changed during read, discard candidate and retry.
8. Ask Asset Registry to register revision idempotently.
9. Queue Understanding only after revision record is durable.

## 5. Multi-file projects
Applications may save a package consisting of multiple files. Project/asset profile declares the asset boundary and snapshot strategy. If atomic package consistency cannot be established, register observations as incomplete and do not present them as one complete revision. Do not infer that a folder is one asset solely because it contains many files.

## 6. Queues
- **Revision Registration:** records stable file/revision/location metadata and project status.
- **Understanding:** previews, metadata extraction, text extraction, FTS indexing and relationships.

Registration has priority over expensive understanding. Understanding can be delayed, paused or rescheduled without losing revision history. Reprocessing never changes originals.

## 7. Sleep, wake and watcher loss
On startup/resume, reconcile watched roots against Registry state. Record inaccessible/offline separately from missing. A missed event is repaired by scan; a missing file is not deleted automatically.

## 8. Acceptance
Test temp-write/rename, rapid saves, autosave, multi-file package, same-size changes, mid-read mutation, watcher overflow, sleep/wake, network/removable offline, permission denied, disk full and duplicate event delivery.
