# Implementation roadmap

**Status:** Adopted order; detailed milestone specs are maintained in this directory.

## Phase A — Complete specification
1. Product foundation and accepted architecture decisions.
2. Component specifications and boundaries.
3. Data model and authority model.
4. Interface/API contracts.
5. Security, permissions and threat model.
6. Testing and acceptance criteria.
7. M0-M7 and G1-G3 milestone specs.
8. Consistency review and owner approval.

Phase B begins only after explicit owner approval.

## Phase B — Main milestone chain
- **M0 Foundations:** repository layout, home/runtime, safe writes, journal, test harness, authority declarations, backups/restore and offline baseline.
- **M1 Agent Operations foundations:** project records, instructions, routes, handoffs, permission resolution, adapter contract foundation, local Repository Manager inspection/fetch policy.
- **M2 Library:** canonical asset IDs, revisions, locations, associations, discovery and rebuild.
- **M3 Knowledge Engine:** SQLite/FTS5, cataloguing, extraction, provenance, Research Package intake, Knowledge API and recall. Untrusted processors require minimum G1-verified isolation.
- **M4 Live Files:** Floor Watch, stable-save detection, Revision Registration, Understanding queue and scheduling.
- **M5 Workshop/Tool Chest:** tool contract, native application integration, sandboxed processors and session tracking.
- **M6 Agent Runtime/Conversations:** managed adapters, session-scoped local isolation, Researcher, Agent Director, conversation lifecycle and multi-agent coordination. Remote inference remains external; remote publication requires Gateway.
- **M7 Desktop App:** Application, Workspace and Headless profiles over shared Local Core.

## Gateway track
- **G1 Feasibility:** starts immediately after M0, parallel with M1/M2. Test rootless process/container isolation and filesystem/network/resource/credential/IPC restrictions on target hardware.
- **G2 Gateway Service:** follows G1; destination/purpose/data policies, brokered credentials and activity records.
- **G3 Enforcement:** follows G2 and M5; prove controlled components cannot bypass Gateway. Required before enabling network-managed cloud agents or network-enabled tools.

## Dependency rules
M5 requires G1 evidence. M6 managed agents require tested sandbox backend. M3 untrusted processors require a minimum G1-verified isolation profile; unsupported processors remain disabled. Network-enabled managed agents require G3 or remain disabled/clearly uncontrolled. Local agents and Local Core never depend on Gateway. Remote fetch requires authorized route. Researcher design begins in Phase A; external research execution needs approved Gateway. Agent Director generation/local export works offline; remote publication/submissions require Gateway after G2/G3 plus review workflow.

## Development controls
One bounded step per session; reviewed milestone spec and testable “Done when”; task branches/worktrees; protected integration requires approval; update code/tests/docs/decisions/handoffs together. Marketplace, remote-work and broad cloud orchestration are not implicit scope.
