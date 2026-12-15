# Handoff: Core starts the sandbox and checks the work folder (2026-12-15)

Branch: `impl/profile-overlays`. This slice is committed and pushed (see `git log`). Never touch or merge `main` (it is at `ef0fe12`).

## Owner decisions (2026-12-15, all recommendations accepted; recorded in `status/decision-register.md`)

1. **Core starts the sandbox at serve.** It runs `home.EnsureWork` against the Switchboard home and the registered originals, sets `Launcher.WorkFolder`, then runs `Startup`. A failure blocks agent sessions only; Core keeps running.
2. **After a disk breach, the session ends and its changes are kept.** There is no resume or thaw.
3. **Retention is 7 days, ask first.** Applied or discarded changes folders are deleted after 7 days. Unreviewed changes are never deleted without asking; they go on a cleanup list.

## Files changed

- `internal/core/sessions.go` (new, `linux && amd64`): `Sessions`, `Blocked()`, `Recovered`, `StartSessions`. Recovery runs even when the work folder is refused; `Ready` stays nil then. Errors from `home.EnsureWork` pass through unprefixed (they already name the work folder).
- `internal/core/sessions_other.go`, `internal/core/sessions_other_test.go` (new): stub that always reports blocked.
- `internal/core/sessions_test.go` (new): unit cases plus `TestHostStartSessions` (gated by `SWITCHBOARD_HOST_TESTS=1`).
- `cmd/sb/main.go`: `serve` calls `core.StartSessions(ctx, root, nil, ...)` after the instance lock and prints ready or blocked. Originals are `nil` (no registry yet).
- Docs: `docs/specifications/sandbox-manager.md` (Core startup, retention, no resume), `status/decision-register.md`, `status/phase-b-progress.md`.

## Evidence

- Unit: `go test ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `scripts/verify.sh` all pass.
- Host: `evidence/sandbox/core-sessions-host-tests-steamdeck-2026-12-15.txt` (351 PASS, 0 FAIL, 0 SKIP, no units left; plus the `sb serve` smoke test).
- Known vet gaps from before this slice: arm64 vet of `./...` fails in `scripts/g1-drills/chromium-offline`; darwin vet fails in Linux-only `healthipc`.

## Next: approved order

1. **7-day retention, ask first.** This needs a review state on each changes folder (applied, discarded or unreviewed). Delete applied and discarded folders after 7 days. Put unreviewed folders on a cleanup list; never delete them without asking.
2. The lock that stops an original from changing while a session overlay sits on it.
3. A persistent original registry. When an original is registered, recheck it against `Sessions.Work`.
4. Show the sessions status in health and `sb status`. Send the recovery audit to the journal instead of stdout.
5. The Repository Manager commit path.

## Rules to carry forward

- Read `AGENTS.md` first.
- Never merge to `main` or touch it.
- Install nothing.
- There is no `gh` CLI, so PRs are opened by the owner: give them a compare link plus a title and body.
- Never use another project's token file for this repo.
- Keep unit evidence separate from host evidence.
- Don't claim enforcement from configuration alone.
