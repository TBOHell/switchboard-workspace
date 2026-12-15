# Handoff: work-folder setting and no-overlap check (2026-12-15)

Branch: `impl/work-folder` (from `impl/launcher-flatpak-app`). Owner decision (a), approved 2026-12-15 ("Your recommendations keep working").

## What changed

- `internal/home/work.go`:
  - `ResolveWork` reads `SWITCHBOARD_WORK`, otherwise `~/Switchboard/work`. This is a separate setting from `SWITCHBOARD_HOME`.
  - `CheckWork(work, home, originals)` refuses a work folder that is the same as, inside, or contains the Switchboard home or any registered original. Each path's existing part is resolved through symlinks first, so a symlink cannot hide an overlap. A dangling symlink is refused. It also refuses `/`, `/tmp`, `/var/tmp`, the temporary folder and the user's home, as well as relative, unclean and empty paths. It creates and changes nothing.
  - `EnsureWork` checks, creates the folder with mode 0700, then checks again. It refuses, without changing them, an existing symlink, a non-directory, a folder owned by another user or a non-private folder.
- `internal/home/work_test.go`: unit tests for every rule above, including a sibling with a shared name prefix that is accepted.
- Docs: the staging review contract, the sandbox manager specification and ADR-0028 now say what is built and that nothing calls it yet.

## Evidence

Unit tests only (`go test ./internal/home/`). No host test: the check is plain path logic with no sandbox involved.

## Open points

- Nothing calls `CheckWork` or `EnsureWork` yet. There is no registry of originals to pass in, and `sb check` / `sb serve` do not create the work folder. Wiring it into Core would change what those commands create on disk, so it waits for the session-start path.
- The check runs at the time it is called. A later symlink or move could create an overlap, so session start must check again.

## Next action

The whole-submission plain-file apply handler (decisions b and c): `CheckApproval`, `VerifyContent` and `CheckBase` before any write, refuse any path under `.git`, and a journal record.
