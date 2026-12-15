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
Before apply, create recoverable operation record and capture expected prior state. On partial failure, mark ApplyFailed, preserve both source and target evidence, and do not auto-retry destructive steps. Retry requires idempotency check and fresh precondition validation. For sandbox work-folder submissions this is built as described in section 9 items 5 and 6: the launch base is the expected prior state, before-copies and a synced step log are the evidence, and `RecoverApply` classifies an interrupted apply without writing.

## 8. Acceptance
Tampered submission invalidates approval; stale base blocks apply; duplicate delivery is idempotent; unknown type quarantined; failed apply preserves evidence; rejection leaves authority unchanged.

## 9. Sandbox work-folder submissions

A disk-backed sandbox session (ADR-0028, copy-on-write work folders) leaves its results in the overlay changes folder. After the session exits, the changes folder becomes a submission:

1. **Change manifest.** `internal/staging.ReadChanges` compares the changes folder with the originals and lists each added, modified or deleted path with type, mode, size and SHA-256. It never writes to either folder. Host-observed encoding: a deletion is a 0:0 character device, a replaced directory has `user.overlay.opaque=y`, and a rename appears as a deletion plus an addition. A file copied up only for a metadata change (for example a timestamp) with identical content and mode is not listed.
2. **Refusals.** The manifest is refused with `ErrRefused` for special files, setuid/setgid/sticky bits, names with control characters or invalid UTF-8, absolute symlinks or symlinks that leave the work folder, overlay redirect or metacopy markers (not interpreted), and the entry, per-file and total-size limits. A symlinked folder among the originals is never followed.
3. **Launch base.** `RecordLaunchBase` snapshots the originals when a session is launched, before the agent can see or change anything. It records the type, mode and fingerprint of every entry, plus the device and inode of the originals folder, and binds them to the session, project, task and apply target. The snapshot is bounded by `SnapshotLimits`; originals over the limits are refused with `ErrSnapshotTooLarge` and never truncated. The launch base is kept for the whole session. `Seal` reads the changes folder, takes the base entries for the touched paths from the launch base (absent for additions; a whole-subtree fingerprint, modes included, for folders), and checks the current originals against them. Any touched original that changed since launch refuses the seal with `ErrStale` ("since launch"). Originals the session did not touch do not block it. A base taken at seal time would hide an edit made during the session, so seal and apply accept only the launch base (`TestRegressionEditAfterLaunchRefusesSeal`).
4. **Submission record and approval binding.** `NewSubmission` seals the manifest, base record and identity (submission ID, revision, project, task, session, actor, UTC creation time) into a `Submission`; `Validate` refuses unsorted or duplicate paths, unclean or escaping paths and symlink targets, content on deletions, non-permission mode bits, a size total that does not add up, and a base record that does not match the changes one-for-one. `Digest` is the SHA-256 of the canonical JSON encoding, and `DecodeSubmission` refuses unknown fields, trailing data and any encoding that is not canonical. `Approve` binds a reviewer, operation, project-scoped target and expiry to the submission ID, revision and digest and refuses the submitting actor as reviewer; `CheckApproval` fails if any of these differ or the approval is outside its time window. `VerifyContent` re-reads the changes folder before apply and fails with `ErrTampered` if anything differs from the sealed manifest, so a change made after approval invalidates it. A type change at one path is always listed deletion first, so the digest is deterministic. Not bound yet: the policy and parameters fields of section 5.
5. **Plain-file apply.** `Apply` (operation `apply-plain-files`) writes a whole approved submission into plain-file originals. Its steps, in order:
   1. Check the approval for this operation and target.
   2. Validate the submission and its launch base; the request must carry the launch base the submission was sealed against.
   3. Refuse Git: any path with a `.git` component (any letter case), or an originals folder with a `.git` entry, gives `ErrGitProject` (those go through the Repository Manager).
   4. Open the originals folder and check it is still the launch folder (same device and inode; a folder replaced by a copy is stale).
   5. Take an exclusive, non-blocking lock for the originals in a private lock folder. While one Switchboard apply holds it, any other Switchboard apply to the same originals fails with `ErrBusy` and writes nothing.
   6. Claim the journal record `staging-apply/<id>/<revision>`. Its request digest binds the submission digest, operation and target. A completed record is returned as the recorded result without writing (`Replayed`). A pending record (an earlier apply that never finished) fails with `ErrIncomplete` and is never retried. The same revision against another target is a journal conflict.
   7. Under the lock, run `VerifyContent` (a tampered changes folder gives `ErrTampered`) and compare every touched original with the launch base (a changed one gives `ErrStale`). Both are recorded with nothing written.
   8. Write each change in manifest order and check again at the moment of each write. A replaced original is swapped out atomically with `renameat2(RENAME_EXCHANGE)` and the displaced entry is compared with the launch base. A deleted original is moved aside with `RENAME_NOREPLACE` and compared the same way. If the displaced entry no longer matches (someone changed it after the pre-write check), it is put back, the path is recorded as stale, and the apply continues with the other paths. If it matches, it is copied into the evidence folder (`before/<step>`), the copy is checked against the launch base, and only then is the entry removed. Every step (intent, temp, backup, done, stale) is appended to `steps.jsonl` in the evidence folder and synced before the next one.
   9. Walk the originals folder by folder with `O_NOFOLLOW` and never follow a symlink. A parent swapped for a symlink during the apply makes that path stale, and nothing is written outside the originals (`TestRegressionParentSwappedToSymlinkDuringApply`).

   Outcomes are `applied`; `stale` (nothing written); `partial` (`ErrPartial`: some paths written, the stale ones listed, the originals in those paths kept); and `failed` (`ErrApplyFailed`). The apply is not atomic across files and is never rolled back automatically. A partial apply keeps the before-copies and step log as evidence.

   **Recovery.** `RecoverApply` handles an apply left pending, for example after the process was killed. It reads the step log and compares each path with its before state and after state, and it never writes. It completes the journal record as `applied` (every path in its after state), `failed` ("nothing was written") or `partial`, with `Recovered` set. Repeating recovery or apply after that returns the recorded result (`TestRegressionKilledApplyRecovers`).

6. **What the concurrency protection covers.** The lock coordinates Switchboard applies only. It is an advisory `flock` and does not stop other programs (an editor, FreeCAD, a sync client) from writing the originals. Against those, Switchboard relies on detection, not locking:
   - It checks the launch base before writing.
   - It checks again at each write, against the displaced entry, and restores the entry on mismatch.
   - It verifies the backup before removing anything.

   Remaining limits:
   - A program that still holds an original open after it was swapped out can write to the displaced copy after the backup is taken; that write is lost.
   - A short window remains between comparing a displaced entry and swapping it back.
   - Temporary names are random and assumed not to be guessed.
   - A filesystem without `renameat2` fails closed (the apply stops).
   - Only touched paths are compared.
   - The launch snapshot reads the whole originals tree within its limits; a cheaper per-project-type snapshot (for example Git object IDs, or file-system snapshots) is future work.
   - Evidence copies keep the originals' modes exactly (the backup check compares them), so removing a read-only evidence folder needs owner access restored first.

Evidence: unit tests in `internal/staging` and the host test `TestHostReadChangesFromRealOverlay`, which reads a changes folder written by a real bwrap user-namespace overlay, seals it and re-verifies it with `VerifyContent` (evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt section 3; evidence/staging/manifest-host-test-steamdeck-2026-12-15.txt). The same host test then applies the sealed submission to the real originals with `Apply` and reads the changes folder again: it describes no remaining difference. Refusals, replay, pending records, stale and tampered submissions, read-only folders, deleted trees, symlinked folders among the originals, and the launch-base, concurrency, mid-apply change, kill-and-recover and path-swap regressions are unit evidence only (`apply_test.go`, `regression_test.go`, fake overlay probes; each regression has a negative control that turns the protection off and shows the overwrite). These unit tests use real `renameat2`, `flock` and `O_NOFOLLOW` calls on the test host's filesystem; they do not show sandbox enforcement. Core's run path (`core.Runner`) records the launch base before a standard session starts and keeps it in the run record, but nothing calls `Apply` yet: no command or Core path submits, approves or applies, and the plain-file apply does not yet check that the originals are not under a running session's overlay.

Owner decisions (2026-12-15; the work-folder check and plain-file apply are built, see item 5):
- **Work folder.** The work folder (`~/Switchboard/work` by default) is its own setting, separate from the Switchboard home. Core refuses a work folder that overlaps Switchboard storage or any registered original, in either direction. Built on `impl/work-folder` (2026-12-15): `internal/home.ResolveWork` reads `SWITCHBOARD_WORK` or defaults to `~/Switchboard/work`; `CheckWork` compares paths after resolving symlinks in their existing part and also refuses `/`, `/tmp`, `/var/tmp` and the user's home; `EnsureWork` creates the folder with mode 0700 and refuses an existing symlink, non-directory, folder owned by another user or non-private folder without changing it. Unit tests only. Nothing calls it yet: there is no originals registry for it to read and no command creates the work folder.
- **Acceptance unit.** A submission is accepted or rejected whole. Per-path acceptance can be added later as a new revision. Built: `Apply` writes every change or, if a check fails first, none.
- **Git projects.** Changes apply as a commit on a task branch through the Repository Manager, not as direct file writes. A submission with any path under `.git` is refused. Built for the plain-file apply (`ErrGitProject`); the Repository Manager commit path is not built.
- **Rejected changes.** Rejected changes folders are kept 7 days, then removed. They count against the 50 GiB free-disk floor.

## Handoff receipt and artifact review separation

A handoff acknowledgement records only the intended recipient's receipt of the exact handoff digest. It cannot change a staged submission's review state, authorize an apply handler, grant permissions or accept repository/asset/knowledge changes.

A staged artifact linked from a handoff uses `staging:submission:<submission-id>` plus its immutable candidate digest. The Staging verifier re-reads the private submission and checks project, task, actor, submission ID and candidate digest before review. Review approval remains distinct from Applying and Verified. A continuation session requires a received handoff and a new session bound to a Continue Entry Pack for that same project/task/handoff.
