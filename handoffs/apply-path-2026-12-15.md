# Handoff: apply path, change manifest (2026-12-15)

**Branch:** `impl/apply-path` (from `impl/sandbox-overlays`). Not merged; `main` untouched.

## Done
- Host drill of how a bwrap user-namespace overlay records changes (evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt section 3): deletions are 0:0 character devices, replaced directories carry `user.overlay.opaque=y` (this settles the earlier trusted.* versus user.* question), renames are a deletion plus an addition.
- New package `internal/staging`: `ReadChanges` (changes folder to change manifest with refusals and limits), `RecordBase` and `CheckBase` (stale-base detection per touched path). Unit tests, plus host test `TestHostReadChangesFromRealOverlay` (evidence/staging/manifest-host-test-steamdeck-2026-12-15.txt).
- Sealed submission record (`internal/staging/submission.go`): canonical JSON with digest, strict decode, `Validate`, `Approve`/`CheckApproval` approval binding (self-approval refused, expiry, operation and target bound), `VerifyContent` tamper check. Type changes now sort deletion first so the digest is deterministic. Unit tests in submission_test.go; host test extended to seal and re-verify a real overlay folder.
- staging-review-contract.md section 9 describes sandbox work-folder submissions; open-questions.md Staging bullet lists four owner decisions with recommendations.

## Not done
- No apply handler consumes the submission yet (file write, Git commit, Asset revision).
- Approval does not yet bind the policy and parameters fields of contract section 5; approvals are not persisted anywhere.
- `internal/safefile` needs a 0700 parent, so the plain-file handler needs its own project-file writer.
- The launcher still does not build overlay mounts; the manifest reader has only been tested against hand-run bwrap overlays.
- `-race` runs only in CI (no C compiler on the host).

## Owner decisions pending
(a) work folder as a separate setting from the Switchboard home; (b) whole-submission versus per-path acceptance; (c) Git projects apply as a task-branch commit with `.git` changes refused; (d) rejected changes-folder retention. Recommendations are in status/open-questions.md.

## Next
After the decisions: the plain-file apply handler with `CheckApproval`, `VerifyContent` and `CheckBase` preconditions and a journal record; then the work-folder no-overlap check and launcher overlay mounts.
