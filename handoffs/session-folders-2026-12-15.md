# Handoff: per-session changes folders and cleanup (2026-12-15)

Branch: `impl/profile-overlays`. Owner direction: "push and continue wokring" (next slice after the profile switch and the fd-leak backport).

## What changed

- New `internal/sandbox/session_folder.go`:
  - `NewSessionFolder(work)` makes `<work>/sessions/<id>/changes` and `<work>/sessions/<id>/overlay` with a random 16-hex id. The work folder must be absolute, clean, not a symlink, owned by the user and private; `sessions` and each new folder are checked the same way, created mode 700, and opened by handle (`O_NOFOLLOW`).
  - `SessionFolder.Overlay(original, dest)` returns the disk `Overlay` for the launcher.
  - `SessionFolder.Lock()` takes a non-blocking `flock` on the session folder (`ErrSessionInUse` if held); `Release` is idempotent.
  - `RemoveSessionFolder` checks the id, takes the lock, and removes through open handles: symlinks and files are unlinked (never followed), folders owned by someone else are refused, folders the owner cannot enter (the kernel's mode-000 folder, read-only folders) are opened up first; depth capped at 4096. A missing session is not an error.
- Tests: `session_folder_test.go` (unit), `TestHostSessionFolderOverlay` in `host_overlay_test.go`.
- Docs: sandbox manager specification, ADR-0028 overlay section, decision register, phase B progress.

## Evidence

- Unit: `go test ./...`; gofmt clean; `go vet` amd64 and arm64 on `./internal/sandbox/`; `scripts/verify.sh`.
- Host: `evidence/sandbox/session-folders-host-tests-steamdeck-2026-12-15.txt` (whole package 303 PASS, 0 FAIL, 0 SKIP; nothing left behind). The kernel's overlay folder was mode 000 and removal cleared it.

## Not changed

- Nothing calls session folders yet; standard sessions are still refused (`ErrNoDiskWatcher`).
- The fd-leak fix is now also on `impl/launcher-overlays` (ce0790d, CI green); `impl/launcher-overlays-fdfix` points at the same commit and can be deleted.

## Open points

- Disk watcher: 2 GiB per changes folder, 50 GiB free floor (refuse new disk sessions, pause running ones).
- Wire standard sessions to `NewSessionFolder` + `Lock`, then lift `ErrNoDiskWatcher`.
- 7-day retention of rejected changes folders (counted against the floor); lock so an original cannot change under an overlay.

## Next action

Build the disk watcher, then wire standard sessions to session folders.
