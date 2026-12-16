# Handoff — review and apply (2026-12-16)

Branch: `impl/review-apply`, from `impl/run-command` 7181ee9. `main` untouched (owner merges).

## Owner decisions recorded (2026-12-16)

- Next slice: `sb review` + `sb apply` for a run's kept changes, plain-file targets only; Git targets refused for now.
- Approval: `sb apply <run-id> <digest>` with the short digest `sb review` printed approves exactly that sealed submission; refused if it no longer matches.
- Actor: the run itself (`run:<run-id>`); reviewer `uid:<uid>`, so the reviewer-is-not-actor check stays.

## Files changed

- `internal/staging/submission.go`: `Inspect` (seal plus stale paths). `internal/staging/apply.go`: `RecordedApply`. Tests appended in `apply_test.go`, `submission_test.go`.
- `internal/core/review.go` (new, linux/amd64), `review_types.go`, `review_other.go`, `review_test.go` (new): `Reviews.Review` / `Reviews.Apply`.
- `internal/healthipc/review.go`, `review_test.go` (new): `run.review` / `run.apply`, clients `ReviewRun` / `ApplyRun`. `health.go`, `run.go`: request/response fields, dispatch, refusals of the new fields elsewhere.
- `cmd/sb/review.go`, `review_test.go` (new), `cmd/sb/main.go`: commands, `serve` wiring, usage.
- Docs: `docs/interfaces/local-api-wire-protocol.md`, `docs/interfaces/cli-command-surface.md`, `status/decision-register.md`, `status/open-questions.md`, `status/phase-b-progress.md`.

## Evidence

- Unit: gofmt clean, `go vet ./...`, arm64 vet, `go test -count=1 ./...` pass; `validate_docs.py` passes.
- Race (SDK flatpak): `-race -count=3` on core, staging, healthipc, cmd/sb: 0 DATA RACE, all ok.
- Host smoke: see `status/phase-b-progress.md` "Review and apply". Deletions are now shown on a real overlay; wrong, short and stale digests refused with the target unchanged; correct digest applied 4 of 4 with private evidence; repeat replayed; host-edited original refused as stale.
- Not shown: refusal from another user account; an interrupted apply (recovery not wired).
- Note: one smoke run used the default work folder and left `~/Switchboard/work/sessions/e15c2f5669ffe72e`; it was not removed (delete it by hand). Smoke folders `~/.cache/sb-smoke`, `~/sb-smoke-work.PO1V` and `/tmp/sbtarget.tkKU` are also left for deletion.

## Questions

- None blocking. Later: wire `RecoverApply` into Core start-up; whether a failed or stale apply should allow a new revision of the same run instead of a new run; Git targets through the Repository Manager.

## Next action

Owner review of `impl/review-apply`. Then: interrupted-apply recovery at Core start, or Git targets as a task-branch commit.
