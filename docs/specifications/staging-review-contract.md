# Staging and Review operation contract

**Status:** Proposed detailed contract for Phase A review.

## 1. Submission envelope
Every submission includes stable submission ID, project/task/session/actor, adapter/tool identity, submission type, creation time, base authority versions, source context versions, artifact manifest, checks/evidence, permissions used, provenance and requested disposition.

Artifacts are immutable after submission. A changed artifact creates a new submission version and invalidates prior review/approval.

## 2. Submission types
- Git patch/branch/worktree reference.
- New or modified asset/revision.
- Project-record/document change.
- Research Package.
- Knowledge claim/relationship/decision proposal.
- Tool output/conversion.
- Agent Director projection candidate.
- External contribution.

Each type has a validator and acceptance handler. Unknown types remain quarantined and cannot be applied.

## 3. Review states
Received -> Quarantined -> Validating -> ReadyForReview -> Approved | Rejected | NeedsChanges | Stale. Application after approval moves through Applying -> Applied | ApplyFailed -> Verified. Rejected and superseded submissions remain auditable under retention policy.

Approval is distinct from application and verification. An approved operation can fail to apply; a successful file write is not proof of semantic correctness.

## 4. Validation
Check artifact size/type, path traversal, symlinks, archive expansion, executable content, malware/scanner status where available, schema, source/base version, permissions, secrets, test evidence, and target conflicts. Validators are bounded and isolated. A scanner's absence is disclosed, not treated as clean.

## 5. Approval binding
Approval records reviewer, exact submission/version, target, operation, base version, content digest, parameters, expiry and policy. Any mismatch invalidates approval. High-impact operations require fresh confirmation at application time if preconditions changed.

## 6. Apply handlers
- Git: Repository Manager applies reviewed commit/patch under branch policy.
- Asset: Asset Registry records new revision or new asset; original replacement is separately authorized.
- Project records: safe-write/journal primitive with expected-version check.
- Knowledge: Knowledge API performs state transition; only authorized reviewer can Verify/Decide.
- Publication: Agent Director publisher requires destination/audience-specific approval.

## 7. Failure and recovery
Before apply, create recoverable operation record and capture expected prior state. On partial failure, mark ApplyFailed, preserve both source and target evidence, and do not auto-retry destructive steps. Retry requires idempotency check and fresh precondition validation.

## 8. Acceptance
Tampered submission invalidates approval; stale base blocks apply; duplicate delivery is idempotent; unknown type quarantined; failed apply preserves evidence; rejection leaves authority unchanged.

## 9. Sandbox work-folder submissions

A disk-backed sandbox session (ADR-0028, copy-on-write work folders) leaves its results in the overlay changes folder. After the session exits, the changes folder becomes a submission:

1. **Change manifest.** `internal/staging.ReadChanges` compares the changes folder with the originals and lists each added, modified or deleted path with type, mode, size and SHA-256. It never writes to either folder. Host-observed encoding: a deletion is a 0:0 character device, a replaced directory has `user.overlay.opaque=y`, and a rename appears as a deletion plus an addition. A file copied up only for a metadata change (for example a timestamp) with identical content and mode is not listed.
2. **Refusals.** The manifest is refused with `ErrRefused` for special files, setuid/setgid/sticky bits, names with control characters or invalid UTF-8, absolute symlinks or symlinks that leave the work folder, overlay redirect or metacopy markers (not interpreted), and the entry, per-file and total-size limits. A symlinked folder among the originals is never followed.
3. **Base record.** `RecordBase` fingerprints the original of every path the manifest touches (absent for additions; a whole-tree digest for directories). `CheckBase` at apply time lists paths whose originals no longer match; any listed path blocks apply (state Stale). Originals the session did not touch do not make a submission stale.
4. **Submission record and approval binding.** `NewSubmission` seals the manifest, base record and identity (submission ID, revision, project, task, session, actor, UTC creation time) into a `Submission`; `Validate` refuses unsorted or duplicate paths, unclean or escaping paths and symlink targets, content on deletions, non-permission mode bits, a size total that does not add up, and a base record that does not match the changes one-for-one. `Digest` is the SHA-256 of the canonical JSON encoding, and `DecodeSubmission` refuses unknown fields, trailing data and any encoding that is not canonical. `Approve` binds a reviewer, operation, project-scoped target and expiry to the submission ID, revision and digest and refuses the submitting actor as reviewer; `CheckApproval` fails if any of these differ or the approval is outside its time window. `VerifyContent` re-reads the changes folder before apply and fails with `ErrTampered` if anything differs from the sealed manifest, so a change made after approval invalidates it. A type change at one path is always listed deletion first, so the digest is deterministic. Not bound yet: the policy and parameters fields of section 5.
5. **Plain-file apply.** `Apply` (operation `apply-plain-files`) writes a whole approved submission into plain-file originals. Before touching the journal it validates the submission, refuses any path with a `.git` component (any letter case) and any originals folder that has a `.git` entry (`ErrGitProject`; those go through the Repository Manager), and checks the approval for this operation and target. It then claims the record `staging-apply/<id>/<revision>` in the operation journal, whose request digest binds the submission digest, operation and target: a completed record is returned as the recorded result without writing, a pending one (an earlier apply that never finished) fails with `ErrIncomplete` and is not retried, and the same revision against another target is a journal conflict. Immediately before writing it runs `VerifyContent` and `CheckBase`; a tampered changes folder or stale base is recorded as such with nothing written. Writes follow manifest order, walk the originals folder by folder with `O_NOFOLLOW` and never follow a symlink there; file content is copied to a temporary file in the target folder, checked against the sealed size and SHA-256, given its mode, synced and renamed into place; deleted folders are removed without following symlinks; folder modes are set last, deepest first. The apply is not atomic across files: a write failure after the first change is recorded as `partial` with the count written (`ErrPartial`), and both folders are left as they are for inspection.

Evidence: unit tests in `internal/staging` and the host test `TestHostReadChangesFromRealOverlay`, which reads a changes folder written by a real bwrap user-namespace overlay, seals it and re-verifies it with `VerifyContent` (evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt section 3; evidence/staging/manifest-host-test-steamdeck-2026-12-15.txt). The same host test then applies the sealed submission to the real originals with `Apply` and reads the changes folder again: it describes no remaining difference. Refusals, replay, pending records, stale and tampered submissions, read-only folders, deleted trees and symlinked folders among the originals are unit evidence only (`apply_test.go`, fake overlay probes). Nothing calls `Apply` yet: no command or Core path submits, approves or applies, and the plain-file apply does not yet check that the originals are not under a running session's overlay.

Owner decisions (2026-12-15; the work-folder check and plain-file apply are built, see item 5):
- **Work folder.** The work folder (`~/Switchboard/work` by default) is its own setting, separate from the Switchboard home. Core refuses a work folder that overlaps Switchboard storage or any registered original, in either direction. Built on `impl/work-folder` (2026-12-15): `internal/home.ResolveWork` reads `SWITCHBOARD_WORK` or defaults to `~/Switchboard/work`; `CheckWork` compares paths after resolving symlinks in their existing part and also refuses `/`, `/tmp`, `/var/tmp` and the user's home; `EnsureWork` creates the folder with mode 0700 and refuses an existing symlink, non-directory, folder owned by another user or non-private folder without changing it. Unit tests only. Nothing calls it yet: there is no originals registry for it to read and no command creates the work folder.
- **Acceptance unit.** A submission is accepted or rejected whole. Per-path acceptance can be added later as a new revision. Built: `Apply` writes every change or, if a check fails first, none.
- **Git projects.** Changes apply as a commit on a task branch through the Repository Manager, not as direct file writes. A submission with any path under `.git` is refused. Built for the plain-file apply (`ErrGitProject`); the Repository Manager commit path is not built.
- **Rejected changes.** Rejected changes folders are kept 7 days, then removed. They count against the 50 GiB free-disk floor.

## Handoff receipt and artifact review separation

A handoff acknowledgement records only the intended recipient's receipt of the exact handoff digest. It cannot change a staged submission's review state, authorize an apply handler, grant permissions or accept repository/asset/knowledge changes.

A staged artifact linked from a handoff uses `staging:submission:<submission-id>` plus its immutable candidate digest. The Staging verifier re-reads the private submission and checks project, task, actor, submission ID and candidate digest before review. Review approval remains distinct from Applying and Verified. A continuation session requires a received handoff and a new session bound to a Continue Entry Pack for that same project/task/handoff.
