# M4 — Live Files

**Depends on:** M2 and M3  
**Goal:** extend automatic source freshness through safe stable-save registration and knowledge refresh, without interfering with native editing. This follows M3 and M3.5; basic source/version freshness required by the first Librarian is delivered earlier.

## Scope
- Floor Watch on declared Live roots; watcher events are hints, not proof of a completed save.
- Reconciliation after wake/resume, watcher overflow, restart and scan gaps.
- Per-application stable-save profiles starting with Krita; quiet period is measured, not universal.
- Candidate verification with before/after metadata or fingerprint checks to reject mid-read mutation.
- Multi-file asset boundary/snapshot policy.
- Separate Revision Registration and Knowledge Engine Understanding queues.
- Resource-aware scheduler, pause/backoff and editing-session/conflict status.
- Distinguish Missing, Inaccessible and Offline locations.

## Acceptance
- Rapid-save drills produce correct stable revisions.
- No partial file enters processing.
- Revision Registration and Understanding are separate.
- Watcher restart/sleep/wake does not lose changes.
- Mid-read mutation is rejected.
- Multi-file packages are not marked complete without a stable snapshot boundary.
- Member addition/removal/mutation during capture is detected and does not replace the prior complete revision.
- Monitoring/understanding does not alter originals.
