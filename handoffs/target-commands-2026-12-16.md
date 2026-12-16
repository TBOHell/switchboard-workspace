# Handoff — target commands (2026-12-16)

Branch: `impl/target-commands`, from `impl/target-registry` d43d985. `main` untouched (owner merges).

## Owner decision recorded (2026-12-16)

Targets are registered through Core: a `target.add` request on the existing Core socket, accepted only from the owner's own user account, following the draft 0.1 request shape (request ID and idempotency key). Core runs its folder checks and saves the target at once, with no restart. Session agents never get this socket.

## Files changed

- `internal/healthipc/health.go`: `target.add` action, `request_id`/`idempotency_key` fields, strict decoding (unknown fields refused), 16 KiB request limit, `Server.SetAddTarget`, client `AddTarget`.
- `cmd/sb/main.go`: `sb target add|list`; `serve` wires `target.add` to `Targets.Register`.
- Tests: `internal/healthipc/target_test.go` (new), `cmd/sb/main_test.go`.
- Docs: `docs/interfaces/local-api-wire-protocol.md` (implemented subset), `docs/interfaces/cli-command-surface.md`, `status/decision-register.md`, `status/phase-b-progress.md`.

## Evidence

- Unit: gofmt clean, `go vet ./...`, arm64 vet, `go test -count=1 ./...` pass; `validate_docs.py` passes.
- Race (SDK flatpak): `-race -count=3` on healthipc, cmd/sb, core: 0 DATA RACE, all ok.
- Host smoke: real `sb serve`, temp `SWITCHBOARD_HOME`. Add of a plain folder worked (absolute and relative); conflicting folder and a Git project refused (exit 1); list and status showed "1 ready, 0 unavailable"; `targets.json` mode 0600.
- Not shown: peer-UID refusal from another user account (needs a second account; the check is unchanged from health).

## Questions

- None blocking. Later: whether `target.remove` is wanted, and when to add an idempotency-key table (with ADR-0019/0020 storage).

## Next action

Owner review of `impl/target-commands`. Then: start a session against a registered target from the CLI, or `target.remove` if wanted.
