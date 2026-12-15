# Handoff: launcher copy-on-write overlay mounts (2026-12-15)

Branch: `impl/launcher-overlays` (from `impl/apply-plain-files`). Implements the launcher part of the ADR-0028 overlay decision (owner, 2026-12-15; "Your recommendations keep working").

## What changed

- `internal/sandbox/bwrap.go`: `Overlay` (original, changes folder, overlay work folder, mount point; changes and work empty means RAM) and `Spec.Overlays`. Args emit `--overlay-src` then `--overlay UPPER WORK DEST` or `--tmp-overlay DEST`, after the mounts and before the filter. Validation is shared with mounts (`checkDest`, `checkSource`) and adds the overlay rules listed in the sandbox manager specification. A working folder inside an overlay counts as mounted.
- `internal/sandbox/launcher.go`: `prepare` pins every layer with `O_PATH`, requires directories, requires the changes and work folders inside a writable root, and refuses caller-set overlay descriptors. Descriptor order: filter, mounts, overlay layers, then `/etc` copies.
- Tests: `overlay_test.go` (argument order, descriptor paths, 37 refusal cases, pinning and refusals in `prepare`); `host_overlay_test.go` and probe mode `overlay` in `host_test.go`.

## Evidence

- Unit: `go test ./internal/sandbox/`.
- Host: `evidence/sandbox/overlay-host-tests-steamdeck-2026-12-15.txt` (disk overlay: original untouched, changes folder held exactly the change, the addition and a deletion marker; RAM overlay: nothing on disk; changes folder outside the roots refused before bwrap).

## Open points

- Profiles do not use overlays yet. Switching them replaces the high-risk throwaway copy and makes stray writes in read-only and research sessions succeed (discarded) instead of failing. That changes existing behaviour, so scope and consequences go to the owner before the switch.
- No lock yet stops an original changing while an overlay sits on it.
- No changes-folder layout under the work folder, no cleanup (mode-000 inner folder), no 2 GiB cap / 50 GiB floor watcher, no 7-day retention.

## Next action

Explain the profile switch to the owner, then build it with the per-session folder layout under the work folder and cleanup.

## Follow-up: descriptor leak fixed (2026-12-15)

The overlay layer descriptors in this slice leaked into the sandboxed command (bwrap does not close `/proc/self/fd/N` paths), so a command could create files in the original through them. Found on `impl/profile-overlays`; the fix (`--ro-bind-fd FD DEST` before each overlay, which bwrap closes) and its host test with a control are backported here on `impl/launcher-overlays-fdfix`. Evidence: `evidence/sandbox/launcher-overlays-fd-fix-host-tests-steamdeck-2026-12-15.txt`.
