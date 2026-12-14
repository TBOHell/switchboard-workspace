# Phase B progress

**Authorized:** 2026-12-14 by owner  
**Completed milestone:** M0 — Foundations (implementation/test acceptance)  
**Active milestone:** M1 — Agent Operations foundations  
**Active branch:** `impl/m1-agent-operations`  
**M0 implementation branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0 completion record

M0.1–M0.6 implementation is complete at the code/test level.

Implemented:
- Go module and `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private home initialization with root/child symlink rejection, current-user ownership checks, protected-path rejection and refusal to reuse an existing permissive root.
- Same-directory atomic record replacement with file and parent-directory sync; parent ownership, type and private-mode checks.
- Append-only JSONL idempotency journal with Linux `flock`, no-follow opens, owner/private-parent checks, strict SHA-256 digest validation, explicit pending-to-completed state transitions, complete-line validation, parent sync after file creation and durable append.
- Journal tests for idempotency, request conflicts, concurrent duplicate requests within one process and across eight OS processes, invalid digests, malformed records, incomplete final append rejection, private-parent enforcement and symlinked parent/lock/journal path refusal.
- Linux single-instance Core lock using non-blocking `flock`, no-follow lock-file opens, owner checks and private runtime-directory validation.
- Local Unix-domain health IPC with protocol versioning, peer UID verification, restrictive socket permissions, bounded request line, unsupported-version and oversized-request rejection, safe socket cleanup and verified stale-socket recovery after instance-lock acquisition.
- CLI commands: `sb check`, `sb serve`, and `sb status`.
- Explicit-input backup bundle creation with versioned manifest, SHA-256 integrity checks, bounded record sizes, no-follow source opens and safe destination-parent validation.
- Restore to a new private recovery directory, with full payload validation, file and directory syncs before publication, no-follow regular-file bundle opens and no overwrite/merge behavior.
- Test-only mixed-authority fixture for Git source, referenced non-Git asset, project decision record and rebuildable derived index.

## M0 verification

- GitHub Actions run [49389543037](https://github.com/TBOHell/switchboard-workspace/actions/runs/49389543037) passed. The workflow formatted Go sources and committed the formatting-only change as `7139816` before running the integrated verifier. The current M0 branch includes that formatted source tree.
- CI passed race-enabled Go tests, `go vet`, build, home initialization, Core startup/status/shutdown, forced termination and stale-socket recovery.
- Local `scripts/verify.sh` passed against a reconstructed working tree matching the branch implementation.
- Local `scripts/verify-offline.sh` passed using an unprivileged Linux user+network namespace, a temporary Go cache and disabled Go module fetching. This demonstrates that the current M0 verifier process tree completes without network access.
- The hosted CI runner cannot create an unprivileged network namespace; its offline step reports a skip notice. This is not recorded as a CI offline pass.
- The test-only authority fixture passes. It is not the canonical Project Manifest schema.

## Remaining environment/release gates

These do not block beginning M1, but must be completed on the actual target machine before claiming production durability or isolation:
- Crash/power-loss and directory-sync drills on the target filesystem.
- Backup/restore drill on target storage, including real project record sets.
- Repeat offline verifier on the target machine.
- G1 sandbox feasibility and bypass-resistance testing on target hardware.
- Adversarial IPC and process-race testing beyond the current bounded tests.

## M0 limitations carried forward

- Core is a minimal health daemon; no project services or application API are exposed.
- No database, project manifest runtime, backup scheduling, retention, encryption, incremental snapshots, large-file support or database online backup.
- Backup inputs are explicitly selected by a caller; no automatic project-wide inclusion policy exists.
- IPC authorizes same-UID local clients only; per-operation capabilities and policy checks are not implemented.
- IPC protocol remains an internal prototype, not a stable public interface.
- Partial/corrupt journal records fail closed; explicit repair/recovery policy remains open.
- Linux-specific syscalls are used; portability is not claimed.
