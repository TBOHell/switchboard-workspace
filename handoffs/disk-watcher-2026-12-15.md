# Handoff: disk watcher, Partly enforced (2026-12-15)

Branch: `impl/profile-overlays`. Owner direction: "yes keep building" (a polling watcher labelled Partly enforced; a hard cap needs root).

## What changed

- New `internal/sandbox/disk_watch.go`:
  - `DiskLimits{SessionCap, FreeFloor, Interval}`; `DefaultDiskLimits` is 2 GiB, 50 GiB, 2 s. The interval must be 10 ms to 1 min.
  - `CheckFreeSpace(work, limits)` returns `ErrDiskFloor` when free space (for an unprivileged user) is below the floor.
  - `DiskWatch{Session, Limits, OnBreach}` on a `Launch`; `Result.DiskBreach` reports what happened (`Reason`, `Used`, `Free`, `Paused`, `PauseErr`, `Unit`).
  - Usage counts the blocks the files take on disk, each hard-linked file once, and never follows symlinks (walk by `O_PATH | O_NOFOLLOW` handles). An unreadable folder inside `changes` is a breach (fails closed); the kernel's mode-000 folder inside `overlay` is counted without its contents.
- `internal/sandbox/launcher.go`: with a `DiskWatch`, the launcher refuses to start on a breach, checks on each interval while the session runs, freezes the scope (`systemctl --user freeze`) on the first breach (retrying a failed freeze), calls `OnBreach` once, and stops the scope after a paused run. A `DiskWatch` without a scope is refused.
- Tests: `disk_watch_test.go` (unit), `TestHostDiskWatcherPausesSession` and `TestHostDiskWatcherRefusesStart` in `host_overlay_test.go`.
- Docs: sandbox manager specification (new bullet, run labels), ADR-0028 overlay section, decision register, phase B progress.

## Evidence

- Unit: `go test ./...`; gofmt clean; `go vet` on amd64 and arm64; `scripts/verify.sh`.
- Host: `evidence/sandbox/disk-watcher-host-tests-steamdeck-2026-12-15.txt` (whole package 314 PASS, 0 FAIL, 0 SKIP; 0 units left). A 512 MiB writer with a 32 MiB test cap was frozen at 83 MiB and did not grow while frozen; the control wrote all 512 MiB; a floor above the disk size refused the start.

## Limits of this evidence

- Overshoot is real: 51 MiB past the cap at a 50 ms interval on tmpfs. At the 2 s default a fast writer can go much further past 2 GiB before the pause. The label stays Partly enforced.
- The test folders were on tmpfs, not the home file system the real work folder uses.
- Killing a frozen scope relied on context cancel (SIGKILL) plus `systemctl stop`; it worked here, but has only been seen on this host.

## Not changed

- Standard sessions are still refused (`ErrNoDiskWatcher`); nothing calls the watcher yet.
- No resume (thaw) API.

## Open points

- Wire standard sessions: `NewSessionFolder` + `Lock` + `CheckFreeSpace` + `DiskWatch`, then lift `ErrNoDiskWatcher`. Decide what a breach does for standard sessions (end the session and keep the changes for review is the likely default).
- Resume after the owner frees space (thaw the scope).
- 7-day retention of rejected changes folders (counted against the floor); lock so an original cannot change under an overlay.

## Next action

Wire standard sessions to session folders and the watcher, then lift `ErrNoDiskWatcher`.
