# Handoff — target registry (2026-12-15)

Branch: `impl/target-registry`, from `impl/profile-overlays` 4afdc3b. `main` untouched (owner merges).

## Owner decisions recorded (approved 2026-12-15)

1. Run records stay in the interim file store under `staging/runs`, behind `RunStore`, until ADR-0019/0020 are decided.
2. Targets are kept in a persistent registry: `projects/<project-id>/targets.json` in the ADR-0018 project folder. The full manifest may take it over later.
3. The 1 s revocation recheck is approved; a revoked run's changes are kept for review, never applied or deleted.

## Files changed

- `internal/core/targetstore.go` (new): `TargetStore`, `FileTargetStore`.
- `internal/core/targets.go`: `OpenTargets`, persistent `Register`, unavailable state, `ErrTargetUnavailable`, `Status()`.
- `internal/healthipc/health.go`: optional `sessions`, `sessions_reason` and `targets` in the health reply; `Server.SetStatus`.
- `cmd/sb/main.go`: `serve` opens the registry (a failure blocks sessions) and reports status; `sb status` prints sessions and targets.
- Tests: `internal/core/targetstore_test.go` (new), `internal/healthipc/health_test.go`, `cmd/sb/main_test.go`.
- `internal/core/run_test.go`: test-only fix for a hang in `TestRunStopsWhenPermissionRevoked` under `-race` (see phase-b-progress).
- `status/decision-register.md`, `status/open-questions.md`, `status/phase-b-progress.md`.

## Evidence

- Unit: gofmt clean, `go vet ./...`, arm64 vet, `go test -count=1 ./...` pass; `validate_docs.py` passes.
- Race (SDK flatpak): `-race -count=3` on core, healthipc, cmd/sb, staging, journal: 0 DATA RACE, all ok. Before the test fix, core timed out in the revocation test (tick send with no receiver).
- Host smoke: `sb serve` with a temp `SWITCHBOARD_HOME`, one existing and one missing target: missing one reported unavailable at startup; `sb status` showed "Targets: 1 ready, 1 unavailable".
- Not shown: whether the revocation-test hang also occurred on 4afdc3b (not run there; the cause is in test code that this branch did not otherwise change).

## Questions

- None blocking.

## Next action

Add a target registration command: an IPC request from `sb` to Core that registers a project/target/path through `Targets.Register`, plus `sb target add|list`. Ask the owner before choosing the request shape if it touches the local API draft 0.1.
