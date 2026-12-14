# Phase B progress

**Authorized:** 2026-12-14 by owner  
**Active milestone:** M0 — Foundations  
**Active branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0.1–M0.3 implementation slice

Implemented in the initial branch work:
- Go module and minimal `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private initial directory layout with symlink-root rejection.
- Same-directory atomic record replacement with file and parent-directory sync.
- Append-only JSONL idempotency journal with Linux `flock`, request digest conflict detection and durable append.
- Unit tests for directory permissions, symlink rejection, complete replacement and idempotent journal transitions.

## Verification
- Local commands: `go test -race ./...`, `go vet ./...`, `gofmt -l .`, and `SWITCHBOARD_HOME=<temporary-path> go run ./cmd/sb check`.
- Result: all local checks passed. The CLI initialized the private home and reported that no network was used.
- The first GitHub Actions run failed at the formatting gate because the journal source in that commit had not been gofmt-formatted. The journal was corrected in the following commit. A successful GitHub Actions run for the corrected commit is still pending verification.
- This is unit-level evidence only. No target-machine crash/power-loss drill, multi-process stress run, offline network trace, IPC enforcement, backup restore or host sandbox validation has been performed.
- The journal uses Linux-specific `syscall.Flock`; the project is Linux-first. Portability is not claimed.

## Known limitations
- The CLI currently exposes only `sb check`.
- No Core daemon, single-instance lock, IPC endpoint, database, project manifest runtime, backup bundle or restore implementation yet.
- Atomic rename semantics depend on the filesystem; the implementation syncs the file and parent directory but needs fault-injection testing on the target filesystem.
- A partial/corrupt journal record fails closed; journal repair/recovery policy remains to be implemented and tested.
- Directory ownership validation beyond symlink/type checks remains to be strengthened.

## Next tasks
1. Add concurrent-process and interrupted-append journal tests.
2. Add fault-injection tests for safe writes and document filesystem assumptions.
3. Add a cross-platform build boundary or explicitly constrain the package to Linux.
4. Implement Core single-instance lock and local-only health IPC.
5. Implement backup manifest and recovery-area restore drill.
6. Add offline CI validation and M0 acceptance harness.
