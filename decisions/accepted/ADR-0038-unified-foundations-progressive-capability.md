# ADR-0038: Unified Foundations, Progressive Capability

**Status:** Accepted owner direction, 2026-12-17. Foundational principle and permanent development standard.

## Principle

Switchboard develops new capabilities upon shared, durable architectural foundations.

Knowledge, identity, authority, context, security and continuity are system-wide responsibilities rather than independently implemented features of individual subsystems.

Existing engineering is preserved and extended wherever it satisfies current architectural requirements. New development prioritizes usable, integrated capabilities over isolated subsystem completeness.

Optional capabilities must not delay the delivery of foundational functionality or compromise the integrity of the Local Core.

## Permanent development standard

**Build the smallest complete working capability, not the largest incomplete subsystem.**

Limit capability scope rather than compromising security, data integrity, recovery or correctness. Each integrated cycle must yield a usable, testable capability.

## Delivery direction

Preserve existing Core, durability, local IPC, backup/recovery, permissions, repository inspection and staging foundations where verified suitable. Evaluate reuse of Entry Packs, handoffs, context resolution, source versioning and provider-neutral execution infrastructure for system-wide continuity and Librarian operations. The Librarian has a permanent stewardship responsibility distinct from task-based general agents; share security and knowledge infrastructure.

Prioritize asset identity, managed intake, durable knowledge, Engine/Librarian, minimal GUI, background stewardship, concept/relationship discovery and conversation continuity. Defer advanced general-agent orchestration, optional network/cloud capabilities and mature workspace/tool integrations where they do not serve foundational delivery. Do not defer security enforcement required by exposed capabilities.

Retain original local-first, authority, offline-operability, Gateway separation and controlled-agent principles. Verify reuse against the active implementation branch before assigning work. Detailed component contracts and milestone dependencies remain to be consolidated after Part 7. This decision is not evidence of implementation completion.


## Consolidation — 2026-12-17

The owner explicitly approved all seven review directions and self-hosting standard. The [foundational principles](../../docs/vision/foundational-principles.md) and [integrated roadmap](../../docs/implementation/roadmap.md) now consolidate ADR-0030–0040. Earlier references to serial milestones or future review/consolidation are historical; the integrated delivery sequence is current. This addendum does not change the recorded principle or approve unresolved technical details.
