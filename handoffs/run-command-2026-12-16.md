# Handoff — run command (2026-12-16)

Branch: `impl/run-command`, from `impl/target-commands` cfd153f. `main` untouched (owner merges).

## Owner decision recorded (2026-12-16)

Typing `sb run <project> <target> --profile <name> -- <command>` over the owner-only Core socket counts as approval for that one run. Core creates a session and a one-use grant for exactly that target and profile, kept in memory only and gone when Core restarts. The run record is still saved. The full approval process stays open for later.

## Files changed

- `internal/core/ownerrun.go` (new, linux/amd64): `OwnerRuns.Run` — key check, profile and program-path checks, target resolve, lifecycle, in-memory session and exact grant, run, revoke and remove.
- `internal/core/ownerrun_types.go`, `internal/core/ownerrun_other.go` (new): request/result types, errors, other-platform refusal. `internal/core/run.go`: `ErrSessionsBlocked` moved out.
- `internal/healthipc/run.go` (new): `run.start` action, streamed frames, server handler and client `Run`. `internal/healthipc/health.go`: request fields, handler wait group, dispatch.
- `cmd/sb/run.go` (new), `cmd/sb/main.go`: `sb run`, `serve` wiring, usage.
- Tests: `internal/core/ownerrun_test.go`, `internal/healthipc/run_test.go`, `cmd/sb/run_test.go` (all new).
- Docs: `docs/interfaces/local-api-wire-protocol.md`, `docs/interfaces/cli-command-surface.md`, `status/decision-register.md`, `status/open-questions.md`, `status/phase-b-progress.md`.

## Evidence

- Unit: gofmt clean, `go vet ./...`, arm64 vet, `go test -count=1 ./...` pass; `validate_docs.py` passes.
- Race (SDK flatpak): `-race -count=3` on core, healthipc, cmd/sb: 0 DATA RACE, all ok (twice).
- Host smoke: see `status/phase-b-progress.md` "Run command". Standard run partly-enforced with changes kept, read-only run enforced, TERM gave 143, disk-floor refusal shown as not started, Ctrl-C gave 130 with the record saved.
- Smoke-found fixes: relative programs are now refused in Core before a record exists; a run that never started is no longer summarised as exit code 0 (`started` field).
- Not shown: refusal from another user account (needs a second account; same peer-UID check as health).
- Note: one early smoke run used the real work folder and left a session folder under `~/Switchboard/work/sessions`; it was removed. Later smoke runs set `SWITCHBOARD_WORK` to a temporary folder.

## Questions

- None blocking. Later: the full approval process (requests, reviewer, durable grants), and final snapshot limits and key storage with ADR-0019/0020.

## Next action

Owner review of `impl/run-command`. Then: reviewing and applying a run's kept changes from the CLI (`sb review`/apply through the existing apply path), or the full approval process.
