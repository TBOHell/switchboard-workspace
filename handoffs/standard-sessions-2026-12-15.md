# Handoff: standard sessions wired to session folders and the disk watcher (2026-12-15)

Branch: `impl/profile-overlays`. Owner direction: "keep building until you need my input" (wire standard sessions, lift `ErrNoDiskWatcher`; on a breach, end the session and keep its changes for review).

## What changed

- `internal/sandbox/launcher.go`:
  - New `Launcher.WorkFolder` (the Switchboard work folder; set before `Startup`).
  - `prepare` refuses an overlay whose changes or kernel work folder overlaps the original, in either direction.
- `internal/sandbox/profile.go`:
  - `ErrNoDiskWatcher` removed; new `ErrNoWorkFolder` and `ErrDiskLimit`.
  - `RunProfile` sends standard sessions to `runOnDisk`: free-floor check, `NewSessionFolder`, `Lock`, disk overlay at `/work`, `DiskWatch` whose breach callback cancels the run. The session folder is returned in `ProfileResult.Changes` (kept for review, also after a breach); a session that never started has its folder removed.
  - Readiness records the work folder; a launcher with a different one refuses the run.
  - Label reasons `ReasonDiskPolling` (every standard run) and `ReasonDiskNotPaused` (a breach the launcher could not pause).
- Tests: `profile_test.go` (labels, refusals), `overlay_prepare_test.go` (overlap cases), `host_profile_test.go` (standard run in `TestHostProfileWorkFolderAccess`, new `TestHostStandardSessionDiskLimit`).
- Docs: sandbox manager specification, ADR-0028 overlay section, decision register, phase B progress.

## Evidence

- Unit: `go test ./...`; gofmt clean; `go vet` on amd64 and `GOARCH=arm64 go vet ./internal/...`; `scripts/verify.sh`.
- Host: `evidence/sandbox/standard-sessions-host-tests-steamdeck-2026-12-15.txt` (whole package 319 PASS, 0 FAIL, 0 SKIP; 0 units left).

## Limits of this evidence

- The test temp folders are tmpfs with about 7 GiB free, below the default 50 GiB floor. The first host run refused the standard session for exactly that reason (correct behaviour); the work-folder test then used the default cap and interval with no floor. The default floor and the home file system were not exercised on the host.
- Overshoot remains: the breach run was paused at 76–87 MiB with a 32 MiB cap at 50 ms.

## Not built

- Core does not set `WorkFolder` yet, and `home.CheckWork` (overlap with Switchboard storage and originals) is not called from the launcher.
- The lock that keeps an original from changing while a session's overlay sits on it (Core).
- Resume (thaw) after the owner frees space; ended sessions are not resumable.
- 7-day retention of rejected changes folders.

## Next action

Owner input may be needed on resume vs. end-only and on retention; otherwise next is wiring `home.CheckWork` into the work-folder setting.
