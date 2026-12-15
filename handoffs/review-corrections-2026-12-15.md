# Handoff: review corrections (2026-12-15)

Branch: `impl/profile-overlays`. Everything below is committed and pushed. Never touch or merge `main` (it is at `ef0fe12`); merging needs the owner's explicit approval.

## Task

The owner pasted an independent review of c347fbe ("Implementation Priorities and Required Corrections"): protect original project files, close staging races, make the Local Core the authority over agent execution. No new architecture. Every finding was revalidated against the code before changing it.

## Commits

| Commit | What |
|---|---|
| 5e7c831 | Staging: launch-time base, concurrent-change protection (advisory lock + per-swap recheck), apply recovery. Regression tests 1–6, 10. |
| 6d0d052 | Sandbox: descriptors closed in a marker child, not in the launcher process. |
| 6c5dbf0 | Core: work folder checked at every project registration. Regression test 9. |
| 4988fd0 | Core-owned run path (`core.Runner`): session ID + target ID + fixed profile only; exact `sandbox.run` grant; launch base recorded before a standard start. |
| af2bb5b | Durable run records (interim file store under `staging/runs`) and startup reconcile. Regression tests 7 and 10. |
| (this commit) | Revocation while running: 1 s recheck stops the run; changes kept. Regression test 8. Docs and status. |

## Evidence

- Unit: `go test ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `python3 tests/validate_docs.py` pass on the drill host.
- Race: CI only (`go test -race ./...`); the drill host has no C compiler.
- Host: not rerun for these commits. No new host enforcement is claimed.
- Mutation checks: disabling the revocation cancel makes every stop case fail; negative controls are listed in `status/phase-b-progress.md`.

## Owner decisions open (flagged in `status/decision-register.md` Proposed and `status/open-questions.md`)

1. Run-record store: interim files under `staging/runs` vs. the SQLite database (ADR-0019/0020 still open).
2. Targets in memory only; a persistent target/original registry is not built.
3. Revocation recheck interval (1 s) and semantics (stop, keep changes for review, never apply or delete).

## Limits still true

- The per-originals lock is advisory: it coordinates Switchboard only. Other apps editing originals are caught by detection (stale apply, per-swap recheck), not prevented.
- A partly applied change is recovered by classification from the step log; recovery never writes on its own.
- Nothing calls `Apply` from the Core run path yet, and no real agent is connected to originals.
- Research and Flatpak GUI stay Partly Enforced; the Gateway brokers web access; remote inference is external and not locally sandboxed.

## Next

1. Owner decisions above; then move run records into SQLite if approved.
2. Persistent target/original registry through `AdmitOriginal`; status in health and `sb status`.
3. Review/apply wiring from the run record (launch base → Seal → Apply), then 7-day retention with review states.
