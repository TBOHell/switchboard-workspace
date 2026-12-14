# Phase B progress

**Authorized:** 2026-12-14 by owner  
**Active milestone:** M0 — Foundations  
**Active branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0.1–M0.5 implementation slice

Implemented:
- Go module and `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private initial directory layout with symlink-root rejection, current-user ownership checks, and refusal to reuse the user's home, shared system temp roots or an existing permissive root without owner correction.
- Same-directory atomic record replacement with file and parent-directory sync, plus current-user ownership, real-directory and private-mode validation for the parent.
- Append-only JSONL idempotency journal with Linux `flock`, no-follow opens, owner/private-parent checks, strict SHA-256 digest validation, explicit pending-to-completed state transitions, complete-line validation and durable append.
- Journal tests for idempotency, request conflicts, concurrent duplicate requests within one process and across eight OS processes, invalid digests, malformed records, incomplete final append rejection, private-parent enforcement and symlinked parent/lock/journal path refusal.
- Linux single-instance Core lock using non-blocking `flock`, no-follow lock-file opens, owner checks and private runtime-directory validation.
- Local Unix-domain health IPC with protocol versioning, peer UID verification, restrictive socket permissions, bounded request line, safe socket cleanup and verified stale-socket recovery after instance-lock acquisition.
- CLI commands: `sb check`, `sb serve`, and `sb status`.
- Explicit-input backup bundle creation with versioned manifest, SHA-256 integrity checks, bounded record sizes and no-follow source opens.
- Restore to a new private recovery directory, with full payload validation, file and directory syncs before publication, safe destination-parent checks, no-follow regular-file bundle opens and no overwrite/merge behavior.

## Verification

Local checks performed:
- `scripts/verify.sh` passed locally against a reconstructed working tree matching the current source: race-enabled full Go tests, `go vet ./...`, CLI build, home initialization, Core startup/status/shutdown, forced termination, stale-socket recovery on restart, and socket cleanup. It reports gofmt differences as a follow-up rather than failing.
- The exact GitHub branch head has not been checked out as a complete local clone; this local run used the branch source and test fixtures reconstructed in a temporary workspace. It is strong package/integration evidence, but should be repeated from a normal clone before merge.
- `scripts/verify-offline.sh` was attempted. This host cannot create a network namespace, so it exited 77. Offline network isolation remains not verified.
- GitHub Actions has not produced a successful run for the latest branch head. CI is not green/verified.
- GitHub Actions run 49387876336 passed on commit `35316ab6cb033d3b606f0daa357657f65ee2ea88`, including the integrated M0 verifier. A follow-up journal change now syncs the parent directory when creating journal/lock files; that newest commit still needs its own Actions result.
- The workflow now runs gofmt on implementation-branch pushes and commits only formatting changes back to that same task branch before testing. The integrated verifier still reports any remaining formatting differences; this avoids leaving routine source formatting as a manual blocker.
- Safe-write fault-injection tests prove a pre-rename failure preserves the old complete record and a post-rename failure leaves the new complete record visible (durability is still uncertain until parent-directory sync succeeds); unsafe, symlinked and permissive parent directories are rejected.
- Backup tests cover single- and multi-file nested create/restore, existing destination refusal, traversal and absolute path rejection, checksum mismatch, cleanup after failed restore, symlink source/bundle refusal, special-file bundle refusal, and refusal of symlinked or group/world-writable destination parents.
- These are unit tests only. No target-machine crash/power-loss drill, process-level stress test, offline network trace, IPC adversarial test, backup restore drill on target storage or host sandbox validation has been performed.

## Known limitations

- The Core is only a minimal health daemon; no project services or application API are exposed.
- No database, project manifest runtime, backup scheduling, retention, encryption, incremental snapshots, large-file support or database online backup yet.
- Backup inputs must be explicitly selected by a caller; no automatic project-wide inclusion policy exists.
- IPC authorizes same-UID local clients only; per-operation capabilities and policy checks are not implemented.
- The IPC protocol is an internal prototype, not yet a stable public interface.
- Startup now checks a stale socket only after acquiring the Core instance lock. It removes only a current-user-owned socket whose connection attempt returns ECONNREFUSED, and refuses active, foreign-owned, replaced or non-socket paths. The integrated verifier exercises a forced process exit and successful restart. Target-host race and filesystem drills remain required.
- Atomic rename semantics depend on the filesystem; fault-injection testing remains required.
- A partial/corrupt journal record fails closed; explicit repair/recovery policy remains open.
- Directory ownership validation beyond current symlink/type checks remains to be strengthened.
- Linux-specific syscalls are used; portability is not claimed.

## M0.6 acceptance harness

- Added `scripts/verify.sh`: formatting, race-enabled full Go tests, `go vet`, build, home initialization, daemon startup/status/shutdown and socket cleanup.
- Added `scripts/verify-offline.sh`: runs the full verifier inside an unprivileged Linux user+network namespace with Go module fetching disabled and a temporary Go cache. It passed locally; the M0 suite and Core lifecycle therefore completed with network access isolated for the verifier process tree. CI also attempts this check and records an explicit skip notice if its runner lacks namespace capability.
- Added a test-only mixed-authority fixture for Git source, referenced non-Git asset, project decision record and rebuildable derived index. It is explicitly not the canonical Project Manifest schema.

## Next tasks

1. Repeat the integrated verifier on the exact GitHub branch tree and obtain a successful CI run.
2. Add process-boundary lock tests and more IPC protocol/adversarial tests.
3. Add fault-injection tests for safe writes and journal append recovery.
4. Run the offline verifier on a host that can create a network namespace.
5. Perform a target-filesystem backup/restore drill before treating M0 recovery as accepted.
6. Keep unresolved manifest serialization, SQLite driver, sandbox and other owner decisions open until their dependent milestones.
