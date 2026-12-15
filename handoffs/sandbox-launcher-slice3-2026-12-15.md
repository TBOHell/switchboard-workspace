# Handoff — sandbox launcher, slice 3 (2026-12-15)

**Branch:** `impl/sandbox-launcher` (slice 1 `7ca8f0b`, slice 2 `6ba9a11`). `main` not touched.

## Owner decisions this session

- "keep going": continue after slice 2. Restart recovery was chosen because it needs no owner decision. Wiring the launcher to sessions does need decisions (see Questions), so it waits.

## Files changed

- `internal/sandbox/recover.go` (new): `Owner`, `Recovered`, `Launcher.Recover`.
  - Owner marker: `switchboard-sandbox owner=<pid>:<start time>` in the scope Description. The start time is field 22 of `/proc/<pid>/stat`, read after the last `)` so a command name with spaces or parentheses cannot shift it. Parsing is strict: no leading zeros, signs, zero values or trailing text.
  - An owner is alive only if `/proc/<pid>/stat` exists and has the same start time, so a reused pid reads as dead.
  - `Recover` lists `sb-sandbox-*.scope` units (names must match `sb-sandbox-<16 hex>`) and decides per scope:
    - owner alive → left running;
    - owner dead or unreadable, scope already ended → cleared with `reset-failed`;
    - owner dead or unreadable, scope active → `systemctl --user kill --signal=SIGKILL`, then wait for it to settle and `reset-failed`. SIGKILL rather than `stop`, which sends SIGTERM and waits up to 90 s by default.
  - Errors from single scopes are joined; the other scopes are still handled.
- `internal/sandbox/launcher.go`: `Run` writes the owner marker with `--description=`. `chainArgs` takes the owner.
- `internal/sandbox/recover_test.go` (new): unit tests.
- `internal/sandbox/launcher_test.go`: chain layout includes the description.
- `internal/sandbox/host_test.go`: launcher mode (`SB_TEST_LAUNCHER`), `TestHostRecoverEndsOrphanedScopes`, `TestHostRecoverNegativeIgnoreOwner`. Fixture loading split into `loadFixture` so launcher mode can use it.
- `evidence/sandbox/recover-host-tests-steamdeck-2026-12-15.txt` (new).
- Docs: ADR-0028 (recovery evidence; "Still needed" now says host reboot drill), `docs/specifications/sandbox-manager.md` status, `status/phase-b-progress.md`.

## Evidence

**Unit evidence:** owner marker round trip and refusals; start-time parsing including awkward command names and bad input; own start time matches `/proc/self/stat` field 22; reused pid or wrong start time reads as dead; the decision table; unit-list filtering; `Recover` refuses bad tools.

**Host enforcement, drill host only (Steam Deck, bwrap 0.12.0, systemd 261):** see the evidence file.
- Owners alive: the subprocess's scope and the test's own scope are both left running.
- Subprocess SIGKILLed (sandbox started without `--die-with-parent`, so 2 sandbox processes outlive it): `Recover` kills that scope, 0 survivors, unit not-found; the test's own scope is left running.
- A second pass does not see the orphan.
- Negative control: treating a live owner as dead kills its sandbox (0 survivors).
- The whole host suite passed 3 runs in a row; afterwards no `sb-sandbox-*` units or probe processes remained.

Not drilled: a host reboot. Transient user scopes are not expected to survive one, but that is not evidenced.

**CI:** host tests skip, so CI adds unit evidence only.

Local checks: `gofmt -l .`, `go vet ./...`, `go test ./...`, `scripts/verify.sh`, `scripts/seccomp/check_policy.sh`, private-data scan. `go test -race` runs only in CI.

## Questions for the owner

- Merge of the PR (`impl/sandbox-launcher` → `impl/m1-agent-operations`) needs your approval. The PR now holds slices 1–3.
- Session wiring: the limits and mounts for each sandbox profile (read-only inspection, standard scoped task, approved research, high-risk), and how the enforcement label is shown.

## Next action

After the owner's session-wiring decisions: wire `Launcher.Run` to an agent session, and call `Recover` once at start-up before any new sandbox starts.
