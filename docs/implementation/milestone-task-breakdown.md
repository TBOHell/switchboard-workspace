# Milestone task breakdown

**Status:** Proposed implementation task map. Detailed milestone specifications and owner-approved contracts remain authoritative. This is planning, not authorization to begin Phase B.

## M0 — Foundations
1. Establish Go module, package boundaries and CLI configuration.
2. Define project-home discovery and safe path canonicalization.
3. Implement atomic/safe write primitive with fault-injection tests.
4. Implement operation journal and idempotency semantics.
5. Define project record layout and authority declaration validation.
6. Define backup bundle manifest and recovery-area restore.
7. Add health/check and offline test harness.
8. Verify startup does not require network or silently repair data.

**Gate:** safe-write, idempotency, mixed-authority fixture, backup/restore and offline evidence.

## M1 — Agent Operations foundations
1. Finalize project manifest semantics/schema after owner selects serialization.
2. Implement project entry/context resolver with source version stamps.
3. Implement role/adapter compatibility registry and conformance fixtures.
4. Implement task/permission resolution and audit records.
5. Implement handoff/checkpoint schema and validator.
6. Implement local Git inspection and repository registration.
7. Implement fetch policy representation; only enable fetch after Gateway path exists and controlled refspec checks pass.
8. Add stale context and ambiguous authority stop conditions.

**Gate:** two adapter fixtures receive equivalent policy; entry pack is reproducible; local Git state accurate offline; no unauthorized remote operation.

## M2 — Library and Asset Registry
1. Finalize asset/revision/location schema and ID encoding.
2. Implement safe scanner with bounded traversal, exclusions and symlink policy.
3. Implement registration and reversible move/copy/replacement candidate handling.
4. Implement project associations and multi-project references.
5. Implement missing/inaccessible/offline distinction.
6. Implement revision capture and idempotency.
7. Implement registry rebuild/reconciliation.
8. Add matching-rule and adversarial filesystem drills.

**Gate:** all identity drills pass; rebuild preserves canonical IDs/associations; originals never moved/deleted implicitly.

## M3 — Knowledge Engine
1. Select Go SQLite driver from benchmark evidence.
2. Implement migrations, connection policy, foreign keys, writer coordinator and backup API.
3. Implement source identity/version catalog and processor registry.
4. Enable untrusted processors only after minimum G1-verified isolation is available; otherwise keep them disabled or use an explicitly approved trusted-input mode.
5. Implement extraction run model and initial text/PDF/image/Krita stations.
6. Implement FTS5 indexing with source/version/locator references.
7. Implement Knowledge API authorization, search and provenance trace.
8. Implement Proposed/Verified/Decided transitions and review gate.
9. Implement Research Package validation/intake.
10. Implement backup/restore for non-rebuildable knowledge.

**Gate:** source-linked recall, state-transition tests, FTS rebuild equivalence, concurrency/crash/restore evidence, and no untrusted processor execution outside verified isolation.

## M4 — Live Files
1. Define per-application save-completion profiles.
2. Implement Floor Watch and bounded reconciliation scans.
3. Implement stable-save candidate detector and mutation recheck.
4. Implement Revision Registration queue.
5. Implement independent Understanding queue and processor scheduling.
6. Implement sleep/wake and watcher-gap recovery.
7. Implement editor-session/conflict detection where available.

**Gate:** rapid-save, temp-rename, multi-file save, crash, sleep/wake and no-partial-read drills.

## M5 — Workshop and Tool Chest
1. Finalize Tool Chest contract, package trust and capability evidence model.
2. Implement install/inspect/approve/configure/disable lifecycle.
3. Implement Launch-level native app integrations.
4. Implement processor tool execution through Sandbox Manager.
5. Implement session tracking and conflicting-editor warnings.
6. Verify per-tool filesystem/network/resource enforcement.
7. Implement update compatibility, rollback and permission-diff review.

**Gate:** tool install grants no permissions; capability declarations match tests; ungranted operations denied where claimed.

## M6 — Agent Runtime and Conversations
1. Finalize agent event protocol and capability manifest.
2. Implement adapter host and session state machine.
3. Implement local sandbox lifecycle and scoped session pack.
4. Implement stop/cancel/resource limit and interrupted-session recovery.
5. Implement conversation capture and owner-approved lifecycle.
6. Implement Researcher role and package production/intake.
7. Implement Agent Director generation/local export; remote publication only after G2/G3.
8. Implement multi-agent coordination without shared-writer workspaces.
9. Implement staging/review and apply handlers for supported output types.
10. Distinguish local inference from remote inference; remote provider execution is never labelled locally sandboxed.

**Gate:** two adapters pass equivalent role tests; local isolation/cleanup verified; remote egress boundary recorded; remote publication uses Gateway; output cannot bypass staging; data lifecycle drills pass.

## M7 — Desktop App
1. Evaluate toolkit against Linux integration, accessibility, file dialogs, native app launch, packaging and maintenance.
2. Implement Application profile.
3. Implement Workspace profile using same core operations.
4. Implement Headless service lifecycle without unintended network listener.
5. Implement separate status dimensions, approval, activity and recovery views.
6. Run end-to-end offline, upgrade and recovery tests.

**Gate:** same core semantics across CLI/UI; profiles pass offline/recovery tests; human-operation tests pass.

## G1 — Sandbox and network feasibility
1. Capture target hardware/OS/kernel/user namespace capabilities.
2. Evaluate rootless Podman and Bubblewrap.
3. Test filesystem/path/symlink and process isolation.
4. Test network denial, DNS, IPv4/IPv6, raw sockets, loopback/LAN and proxy bypass.
5. Test credentials, IPC, resource controls and cleanup.
6. Test native apps individually.
7. Publish evidence matrix with enforcement classifications.

**Gate:** no unsupported security claims; backend selected only from evidence.

## G2 — Gateway service
1. Define component identity and network request contract.
2. Implement destination/purpose/data policy evaluation.
3. Implement credential broker integration.
4. Implement audit and redaction.
5. Implement safe behavior on Gateway failure.
6. Test authorized/denied destination and local independence.

**Gate:** requests match approved policy; no secret exposure; local core remains functional.

## G3 — Network enforcement
1. Start managed tools/agents with network denied.
2. Route approved egress through Gateway.
3. Apply proven isolation to native apps where possible.
4. Run adversarial bypass suite.
5. Expose partial/uncontrolled states in UI and docs.
6. Gate cloud/network-enabled adapters on verified result.

**Gate:** every component labelled controlled passes bypass tests; all others remain restricted or visibly uncontrolled.
