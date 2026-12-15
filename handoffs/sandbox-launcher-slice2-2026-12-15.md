# Handoff — sandbox launcher, slice 2 (2026-12-15)

**Branch:** `impl/sandbox-launcher` (slice 1 is `7ca8f0b` on the same branch). `main` not touched.

## Owner decisions this session

- "do what you reccomend": keep slice 1 on the branch without a PR, build slice 2 on the same branch, then open one PR for both into `impl/m1-agent-operations`.

## Files changed

- `internal/sandbox/launcher.go` (new): `Launcher`, `Launch`, `Limits`, `Tools`, `Result`, `Launcher.Run`.
  - Chain: `systemd-run --user --scope --quiet --unit=sb-sandbox-<16 hex> -p MemoryMax -p MemorySwapMax=0 -p TasksMax -p CPUQuota -p RuntimeMaxSec -- prlimit --rtprio=0:0 --nice=0:0 --memlock=65536:65536 -- env -i -- bwrap …`. Host tools are given by absolute paths. They receive only `PATH` plus `XDG_RUNTIME_DIR` and `DBUS_SESSION_BUS_ADDRESS`, which `systemd-run --user` needs. `env -i` and bwrap `--clearenv` clear them again before the sandbox starts.
  - Resolves symlinks in mount sources (sources must exist), the host home and the runtime directory, then runs `Args` again on the resolved spec.
  - Filter on fd 3 from a memfd sealed against writes, shrinking, growing and further sealing.
  - Every inherited fd > 2 is marked close-on-exec before the chain starts. The chain gets Pdeathsig SIGKILL.
  - After exit it polls `systemctl --user show` until the scope has settled (up to 5 s), reports its Result, and runs `reset-failed` if it is still loaded.
  - `runOptions` exists for negative controls in tests only; `Run` always uses the full chain.
- `internal/sandbox/launcher_test.go` (new): unit tests, no host tools.
- `internal/sandbox/host_test.go` (new): opt-in host tests. `TestMain` runs probe mode when `SB_SANDBOX_PROBE` is set. The tests skip unless `SWITCHBOARD_HOST_TESTS=1` and the tools and a user systemd are present.
- `internal/sandbox/bwrap.go`, `filter.go`: doc comments updated (the launcher now resolves and starts).
- `evidence/sandbox/launcher-host-tests-steamdeck-2026-12-15.txt` (new).
- Docs: ADR-0028 (host-test evidence; "Still needed" trimmed), `docs/specifications/sandbox-manager.md` status, `status/phase-b-progress.md`.

## Evidence

**Unit evidence (no process started):** the exact chain; each negative-control option removes exactly one duty; 8 limit refusals; tool path refusals; the tool environment; unit names; unit state parsing and settling; memfd contents, seals and close-on-exec; the fd sweep; symlink resolution and refusal; refusal before start for bad tools, limits, spec and a missing filter.

**Host enforcement, drill host only (Steam Deck, bwrap 0.12.0, systemd 261):** see the evidence file.
- The full launch holds all 13 probe checks.
- All 14 negative controls change as expected.
- die-with-parent: 0 survivors; with it removed, 2 survivors (killed by the test).
- The scope's cgroup has the requested memory, swap, pids and CPU limits; with no scope, none of them.
- `RuntimeMaxSec=2` gives Result `timeout`; `MemoryMax=64M` gives `oom-kill`. Both scopes are not-found afterwards.
- Context cancel leaves 0 survivors.
- Passed 3 runs in a row. Afterwards there were no leftover units or probe processes.

`--cap-drop ALL` has no negative control: it shows no difference for an unprivileged bwrap.

**CI:** host tests skip, so CI adds unit evidence only.

Local checks: `gofmt -l .`, `go vet ./...`, `go test ./...`, `scripts/verify.sh`, `scripts/seccomp/check_policy.sh`, private-data scan. `go test -race` runs only in CI (no C compiler here).

## Questions for the owner

- Merge of the PR (`impl/sandbox-launcher` → `impl/m1-agent-operations`) needs your approval.

## Next action

Wire `Launcher.Run` to an agent session (Agent Operations), including how session limits are chosen and how the enforcement label is shown. Then come credentialed agent runs through the Gateway and restart recovery (finding and resetting `sb-sandbox-*` scopes left by a crashed launcher).
