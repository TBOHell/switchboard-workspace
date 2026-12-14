# Implementation roadmap

**Status:** Phase B authorized by owner on 2026-12-14. M0 implementation/test acceptance is complete; M1 is active.

## Phase A — Specification baseline
The consolidated Phase A specification is the implementation baseline at commit `2bc3847da2890c36f94d785e1f7bacb92204a257`. Owner approval authorizes Phase B. Unresolved proposals and target-machine evidence gates remain open and continue to constrain dependent milestones; approval does not silently accept every proposed ADR.

## Phase B — Main milestone chain
- **M0 Foundations — implementation/test acceptance complete:** private home/runtime, safe writes, journal, local health IPC, explicit-input backup/restore, mixed-authority fixture and offline verification. Target-filesystem and target-storage drills remain release gates.
- **M1 Agent Operations foundations — active:** project context records, instructions, routes, handoffs, permission resolution, adapter contract foundation and local Repository Manager inspection. Project Manifest serialization remains subject to ADR-0018.
- **M2 Library:** canonical asset IDs, revisions, locations, associations, discovery and rebuild.
- **M3 Knowledge Engine:** SQLite/FTS5, cataloguing, extraction, provenance, Research Package intake, Knowledge API and recall. Untrusted processors require minimum G1-verified isolation.
- **M4 Live Files:** Floor Watch, stable-save detection, Revision Registration, Understanding queue and scheduling.
- **M5 Workshop/Tool Chest:** tool contract, native application integration, sandboxed processors and session tracking.
- **M6 Agent Runtime/Conversations:** managed adapters, session-scoped local isolation, Researcher, Agent Director, conversation lifecycle and multi-agent coordination. Remote inference remains external; remote publication requires Gateway.
- **M7 Desktop App:** Application, Workspace and Headless profiles over shared Local Core.

## Gateway track
- **G1 Feasibility:** starts after M0 and proceeds in parallel with M1/M2. Test rootless process/container isolation and filesystem/network/resource/credential/IPC restrictions on target hardware.
- **G2 Gateway Service:** follows G1; destination/purpose/data policies, brokered credentials and activity records.
- **G3 Enforcement:** follows G2 and M5; prove controlled components cannot bypass Gateway. Required before enabling network-managed cloud agents or network-enabled tools.

## Dependency rules
M5 requires G1 evidence. M6 managed agents require tested sandbox backend. M3 untrusted processors require a minimum G1-verified isolation profile; unsupported processors remain disabled. Network-enabled managed agents require G3 or remain disabled/clearly uncontrolled. Local agents and Local Core never depend on Gateway. Offline operation is a release gate, not a later enhancement.

## Development controls
One bounded step per session; reviewed milestone spec and testable “Done when”; task branches/worktrees; protected integration requires approval; update code/tests/docs/decisions/handoffs together. Marketplace, remote-work and broad cloud orchestration are not implicit scope.
