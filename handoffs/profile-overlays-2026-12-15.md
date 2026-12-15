# Handoff: profiles on copy-on-write overlays (2026-12-15)

Branch: `impl/profile-overlays` (from `impl/launcher-overlays`). Owner approval: "your reccomedations keep working" (switch all four profiles; standard refused until the disk watcher is built).

## What changed

- `internal/sandbox/profile.go`: each profile has a changes mode (`ChangesInMemory` / `ChangesOnDisk`). `RunProfile` mounts the work folder as an overlay at `/work` (lower = the work folder, RAM changes). Standard (disk) returns `ErrNoDiskWatcher` before anything starts. The high-risk throwaway copy, `ScratchRoot` and `ProfileResult.Copy` are removed.
- `internal/sandbox/bwrap.go`: **security fix.** Each pinned layer descriptor is also emitted as `--ro-bind-fd FD DEST` before the overlay at `DEST`, so bwrap closes it after setup.
- Tests: `profile_test.go` (copy cases removed; standard refusal; a `/var` work folder refused), `overlay_test.go` (bind lines before each overlay), `host_profile_test.go` (rewritten for overlays; new RAM-against-memory test), `host_overlay_test.go` (new `TestHostOverlayDescriptorsClosed` with a control), probe modes `fill` and `fdescape` in `host_test.go`.
- Docs: sandbox manager specification, ADR-0028 status paragraph, decision register, phase B progress.

## Security finding

`impl/launcher-overlays` (pushed, 2cf03b4) passes overlay layers as `/proc/self/fd/N`. bwrap only closes descriptors given to `--*-bind-fd`, so the command inherited them; the original's handle let a read-only sandbox create files in the original (`fdescape=4=ok original_written=true`). Found because `TestHostResearchEtcList` saw an extra fd 4. Fixed here; the host test shows no descriptor above 2 and its control (fix removed) writes the original. If `impl/launcher-overlays` is merged on its own, it carries the bug; the fix commit can be cherry-picked onto it.

## Evidence

- Unit: `go test ./...`; gofmt clean; `go vet` amd64 and arm64 on `./internal/...`; `scripts/verify.sh`.
- Host: `evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt` (858 PASS over 3 runs, nothing left behind).

## Behaviour changes to note

- Read-only and research sessions: writes in `/work` now succeed and are discarded, instead of EROFS.
- Standard sessions cannot run at all until the watcher exists.
- RAM changes count against the memory cap; filling it ends the session (oom-kill).

## Open points

- Disk watcher (2 GiB per changes folder, 50 GiB free floor), then unblock standard.
- Per-session changes-folder layout under the work folder and cleanup (mode-000 inner folder); 7-day retention of rejected changes.
- Lock so an original cannot change while an overlay sits on it.

## Next action

Build the per-session layout and the disk watcher, then let standard sessions run.
