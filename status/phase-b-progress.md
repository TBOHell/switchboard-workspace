# Phase B progress

**Authorized:** 2026-12-14 by owner  
**Active milestone:** M0 — Foundations  
**Active branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0.1–M0.5 implementation slice

Implemented:
- Go module and `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private initial directory layout with symlink-root rejection.
- Same-directory atomic record replacement with file and parent-directory sync.
- Append-only JSONL idempotency journal with Linux `flock`, request digest conflict detection and durable append.
- Journal tests for idempotency, request conflicts, concurrent duplicate requests and fail-closed handling of malformed records.
- Linux single-instance Core lock using non-blocking `flock`.
- Local Unix-domain health IPC with protocol versioning, peer UID verification, restrictive socket permissions, bounded request line, safe socket cleanup and verified stale-socket recovery after instance-lock acquisition.
- CLI commands: `sb check`, `sb serve`, and `sb status`.
- Explicit-input backup bundle creation with versioned manifest, SHA-256 integrity checks, bounded record sizes and no-follow source opens.
- Restore to a new private recovery directory, with full payload validation before publication and no overwrite/merge behavior.

## Verification

Local checks performed:
- `go test -count=1 ./internal/backup` passed.
- `go test -count=1 ./internal/healthipc ./internal/instance ./cmd/sb` passed.
- `go vet` passed for the above packages; formatting check passed for the backup package.
- The original foundation packages passed their initial local full-suite checks before the latest IPC and backup integration. A complete integrated run against the exact branch head still needs to be repeated.
- The earlier GitHub Actions runs exposed a typo in the original home symlink test and formatting issues. Those code issues were corrected in later commits, but the latest branch head has not yet produced a successful Actions run. CI is not green/verified.
- Backup tests cover create/restore, existing destination refusal, traversal and absolute path rejection, checksum mismatch, cleanup after failed restore, and symlink source refusal.
- These are unit tests only. No target-machine crash/power-loss drill, process-level stress test, offline network trace, IPC adversarial test, backup restore drill on target storage or host sandbox validation has been performed.

## Known limitations

- The Core is only a minimal health daemon; no project services or application API are exposed.
- No database, project manifest runtime, backup scheduling, retention, encryption, incremental snapshots, large-file support or database online backup yet.
- Backup inputs must be explicitly selected by a caller; no automatic project-wide inclusion policy exists.
- IPC authorizes same-UID local clients only; per-operation capabilities and policy checks are not implemented.
- The IPC protocol is an internal prototype, not yet a stable public interface.
- Startup now checks a stale socket only after acquiring the Core instance lock. It removes only a current-user-owned socket whose connection attempt returns ECONNREFUSED, and refuses active, foreign-owned, replaced or non-socket paths. This remains a unit-tested prototype; process-race and target-host drills are still required.
- Atomic rename semantics depend on the filesystem; fault-injection testing remains required.
- A partial/corrupt journal record fails closed; explicit repair/recovery policy remains open.
- Directory ownership validation beyond current symlink/type checks remains to be strengthened.
- Linux-specific syscalls are used; portability is not claimed.

## M0.6 acceptance harness

- Added `scripts/verify.sh`: formatting, race-enabled full Go tests, `go vet`, build, home initialization, daemon startup/status/shutdown and socket cleanup.
- Added `scripts/verify-offline.sh`: attempts to run the full verifier inside a Linux network namespace with Go module fetching disabled. This host cannot create the namespace; it exits 77 and therefore offline isolation is **not verified** here.
- Added a test-only mixed-authority fixture for Git source, referenced non-Git asset, project decision record and rebuildable derived index. It is explicitly not the canonical Project Manifest schema.

## Next tasks

1. Repeat the integrated verifier on the exact GitHub branch tree and obtain a successful CI run.
2. Add process-boundary lock tests and more IPC protocol/adversarial tests.
3. Add fault-injection tests for safe writes and journal append recovery.
4. Run the offline verifier on a host that can create a network namespace.
5. Perform a target-filesystem backup/restore drill before treating M0 recovery as accepted.
6. Keep unresolved manifest serialization, SQLite driver, sandbox and other owner decisions open until their dependent milestones.
