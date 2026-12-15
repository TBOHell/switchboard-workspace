# Handoff: apply path, change manifest (2026-12-15)

**Branch:** `impl/apply-path` (from `impl/sandbox-overlays`). Not merged; `main` untouched.

## Done
- Host drill of how a bwrap user-namespace overlay records changes (evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt section 3): deletions are 0:0 character devices, replaced directories carry `user.overlay.opaque=y` (this settles the earlier trusted.* versus user.* question), renames are a deletion plus an addition.
- New package `internal/staging`: `ReadChanges` (changes folder to change manifest with refusals and limits), `RecordBase` and `CheckBase` (stale-base detection per touched path). Unit tests, plus host test `TestHostReadChangesFromRealOverlay` (evidence/staging/manifest-host-test-steamdeck-2026-12-15.txt).
- staging-review-contract.md section 9 describes sandbox work-folder submissions; open-questions.md Staging bullet lists four owner decisions with recommendations.

## Not done
- No apply handler consumes the manifest yet (file write, Git commit, Asset revision).
- The launcher still does not build overlay mounts; the manifest reader has only been tested against hand-run bwrap overlays.
- `-race` runs only in CI (no C compiler on the host).

## Owner decisions pending
(a) work folder as a separate setting from the Switchboard home; (b) whole-submission versus per-path acceptance; (c) Git projects apply as a task-branch commit with `.git` changes refused; (d) rejected changes-folder retention. Recommendations are in status/open-questions.md.

## Next
After the decisions: a submission envelope for work-folder results (manifest digest for approval binding), then the plain-file apply handler using `internal/safefile` with a `CheckBase` precondition and a journal record.
