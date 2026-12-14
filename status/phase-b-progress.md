# Phase B progress

**Authorized:** 2026-12-14 by owner  
**Active milestone:** M0 — Foundations  
**Active branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0.1–M0.4 implementation slice

Implemented:
- Go module and `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private initial directory layout with symlink-root rejection.
- Same-directory atomic record replacement with file and parent-directory sync.
- Append-only JSONL idempotency journal with Linux `flock`, request digest conflict detection and durable append.
- Journal tests for idempotency, request conflicts, concurrent duplicate requests and fail-closed handling of malformed records.
- Linux single-instance Core lock using non-blocking `flock`.
- Local Unix-domain health IPC with protocol versioning, peer UID verification, restrictive socket permissions, bounded request line, and safe socket cleanup.
- CLI commands: `sb check`, `sb serve`, and `sb status`.

## Verification

Local checks performed:
- `go test -count=1 ./internal/healthipc ./internal/instance ./cmd/sb` passed.
- `go test ./...`, `go vet ./...`, and formatting checks passed on the initial foundation packages before the latest IPC integration. A full integrated run against the exact Git branch tree remains to be repeated.
- The earlier GitHub Actions run exposed a typo in the original home symlink test; that test was corrected. Subsequent runs exposed formatting and test issues which were corrected in later commits. The GitHub Actions workflow has not yet produced a successful run for the latest branch head; do not treat CI as green.
- The latest IPC tests verify same-UID health round-trip, socket mode, socket cleanup, and refusal to replace an existing regular file.
- These are unit tests only. No target-machine crash/power-loss drill, process-level stress test, offline network trace, IPC adversarial test, backup restore or host sandbox validation has been performed.

## Known limitations

- The Core is only a minimal health daemon; no project services or application API are exposed.
- No database, project manifest runtime, backup bundle or restore implementation yet.
- IPC authorizes same-UID local clients only; per-operation capabilities and policy checks are not implemented.
- The IPC protocol is an internal prototype, not yet a stable public interface.
- A stale socket path is intentionally not unlinked automatically. Recovery requires an explicit, verified cleanup path to be implemented.
- Atomic rename semantics depend on the filesystem; fault-injection testing remains required.
- A partial/corrupt journal record fails closed; explicit repair/recovery policy remains open.
- Directory ownership validation beyond current symlink/type checks remains to be strengthened.
- The instance lock and peer credential checks use Linux-specific syscalls; portability is not claimed.

## Next tasks

1. Repeat full integrated tests and static checks against the exact branch head; make CI reliably run on task branches.
2. Add multi-process lock and IPC shutdown/restart tests.
3. Implement backup manifest and recovery-area restore drill.
4. Add fault-injection tests for safe writes and journal append recovery.
5. Add offline acceptance harness and verify no outbound connections.
6. Complete M0 acceptance fixture for mixed project authority declarations.
