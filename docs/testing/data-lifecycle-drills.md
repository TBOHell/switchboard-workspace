# Data lifecycle and deletion test drills

**Status:** Proposed acceptance drills; final behavior depends on owner-approved retention policy.

## Drill 1 — Missing versus deleted source
1. Register source identity/version and cite it from a claim.
2. Make the source path temporarily unavailable.
3. Run reconciliation.
4. Restore the source.
5. Repeat with explicit user deletion.

Expected: temporary absence becomes Missing/Offline or Inaccessible as appropriate; it is not treated as deletion. Explicit deletion records a lifecycle event and affects dependent knowledge without erasing provenance.

## Drill 2 — Single-source claim
1. Create a Proposed claim with one evidence record.
2. Delete the source under approved policy.
3. Inspect recall and claim state.

Expected: claim is hidden/invalidated from normal current recall or marked unsupported; it cannot remain Verified solely on deleted evidence. Provenance tombstone identifies the deleted source/version.

## Drill 3 — Multi-source claim
1. Create a claim supported by two independent source origin groups.
2. Delete one source.
3. Inspect evidence and confidence/state.

Expected: remaining source stays linked; evidence count/independence is recalculated; deleted source is visibly marked; no claim is silently rewritten as if the source never existed.

## Drill 4 — Decision citation
1. Create a Decided project record citing a source version.
2. Delete that source under approved policy.
3. Inspect the decision and project history.

Expected: decision remains; citation is marked unavailable/deleted; decision is flagged for review when no independent support remains. Decision text/history is not silently deleted.

## Drill 5 — Conversation deletion
1. Capture a synthetic conversation with user statement, agent hypothesis, tool result and handoff.
2. Create single-source claim, multi-source claim, interpretation and decision citing exact message IDs.
3. Request deletion.
4. Inspect dependency preview and backup disclosure.
5. Approve under the test policy and verify lifecycle.

Expected: raw conversation deletion follows policy; unsupported claims/interpretations are invalidated; multi-source claims lose only deleted evidence; decisions remain with citation warnings; indexes/embeddings are purged/rebuilt; backup expiry is disclosed.

## Drill 6 — Derived index rebuild
1. Build FTS and optional embedding indexes from a fixed source corpus.
2. Purge derived indexes.
3. Rebuild from retained source versions and processor versions.

Expected: equivalent source-linked records and locators return. No Proposed/Verified/Decided record is recreated solely from an index.

## Drill 7 — Backup expiry
1. Create two backup generations containing a retained Research Package and a conversation.
2. Delete source under approved policy.
3. Expire the older backup generation.
4. Inspect manifests/audit.

Expected: backup expiration is a separate recorded operation; retained generation continues to disclose deleted content until its own expiry; expiry does not alter live source/decision state.

## Drill 8 — Staging artifact retention
1. Produce a rejected artifact and an accepted artifact.
2. Apply configured rejection retention and accepted asset registration.
3. Remove the generating tool/session.

Expected: accepted project output survives tool removal; rejected temporary artifact expires only under policy; audit/provenance remains.

## Drill 9 — Asset retirement
1. Associate one canonical asset with two projects.
2. Request removal from one project, then retirement of the asset.
3. Inspect both projects and physical locations.

Expected: unlinking from one project does not delete the shared asset; retirement shows all associations and locations; original files are not deleted without explicit authority.

## Drill 10 — Interrupted deletion
1. Begin a multi-step deletion/purge.
2. Terminate Core between journaled steps.
3. Restart and inspect operation journal.

Expected: operation resumes or enters a recoverable failed state; no ambiguous half-deletion is reported as complete; retry is idempotent and does not repeat destructive side effects.

## Acceptance record
Each drill records fixture version, policy version, source/asset IDs, expected state transitions, observed state, backup manifests, audit events, and recovery result. Tests use synthetic data only.
