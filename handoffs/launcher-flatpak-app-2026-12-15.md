# Handoff: read-only Flatpak application files mount (2026-12-15)

Branch `impl/launcher-flatpak-app`, from `impl/launcher-etc`. Builds ADR-0029 item 1 (owner decision 2026-12-15).

## What changed

- `internal/sandbox/bwrap.go`: `flatpakAppFiles` path shape and `isFlatpakAppFiles`. In `validate`, a source with that shape skips only the `/var` refusal, and only when it is read-only; a read-write mount of it gets its own refusal. All other refused sources still apply to it.
- `internal/sandbox/flatpak.go` (new): `FlatpakAppFiles(appID, arch, branch)` reads the system install's `active` link and returns the commit's `files` path without running `flatpak`. `checkAppFiles` requires the pinned folder to be a root-owned directory that group and others cannot write.
- `internal/sandbox/launcher.go`: `prepare` runs `checkAppFiles` on the pinned descriptor when the pinned path has the app-files shape. The shape is checked on the given path and again on the pinned path, as for every mount.
- Tests: refusal cases in `bwrap_test.go` (read-write, `active` link, below `files`, commit folder, short and upper-case commit, two-part ID, runtime, repo, `/var/lib/flatpak`, traversal, other `/var` tree) and an accept case; `flatpak_test.go` (new); host test `host_flatpak_test.go` (new) with probe mode `appfiles`.
- Docs: sandbox manager specification (refused sources), ADR-0028 evidence bullet, ADR-0029 item 1 marked built.

## Evidence

- Unit: `go vet ./...`, `go test ./...` pass.
- Host: `evidence/sandbox/flatpak-app-files-host-tests-steamdeck-2026-12-15.txt`; whole sandbox package 3 runs, 714 PASS, 0 FAIL, 0 SKIP, no scopes left.

## Open points

- The root-owner refusal has no host test: a non-root folder of the right shape cannot be made under `/var` without root. The unit test covers the check itself.
- Only the mount is tested. Running Chromium from `/app` under the launcher (with `--no-sandbox`, local pages only, *Partly enforced*) belongs with the browser broker, which is not built.
- No profile uses the mount yet; it is reachable only through `Launcher.Run` with a custom spec. A Tool Chest entry or instance profile should name the application, and the launcher should resolve it with `FlatpakAppFiles` at launch time.
- A Flatpak update can remove the resolved commit folder. The pin holds the old folder open for a running launch; a new launch resolves the new commit.

## Next action

The work-folder setting with its no-overlap check (decision a), then the whole-submission plain-file apply handler (decisions b and c).
