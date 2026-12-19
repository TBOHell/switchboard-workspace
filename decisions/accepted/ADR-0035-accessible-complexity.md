# ADR-0035: Accessible Complexity

**Status:** Accepted owner direction, 2026-12-17. Independent foundational principle.

## Principle

Switchboard will contain considerable architectural complexity. The user should not have to confront that complexity during ordinary work.

Switchboard presents information, capabilities and controls at the level appropriate to the user's current task. Deeper knowledge structures, operational mechanisms and advanced controls remain accessible when needed.

Routine complexity is managed by the system rather than transferred to the user. Simplification must not sacrifice transparency, user authority or access to underlying information.

## Permanent design standard

**Complexity should be accessible, not compulsory.**

Apply progressive disclosure throughout Switchboard, including the graphical interface, Librarian, Knowledge Engine, agent interactions and system configuration.

Support natural movement between working, understanding, inspecting, configuring and engineering levels of interaction. These are levels of access, not separate user modes or permission tiers. Existing authorization boundaries remain enforced.

Ordinary project work must not require routine administration of storage, knowledge structures, processing queues or inference. Preserve access to evidence, provenance, controls and diagnostics when needed. Do not conceal consequential decisions, failures or permission requirements.

## Delivery implications

Evaluate each integrated development cycle against the existing usability standard: Can someone concentrate on their project for an entire working session without feeling like they're administering Switchboard?

Exact interface layouts and disclosure mechanisms remain open. This decision does not approve the other proposed Part 5 principles or establish implementation completion.


## Consolidation — 2026-12-17

The owner explicitly approved all seven review directions and self-hosting standard. The [foundational principles](../../docs/vision/foundational-principles.md) and [integrated roadmap](../../docs/implementation/roadmap.md) now consolidate ADR-0030–0040. Earlier references to serial milestones or future review/consolidation are historical; the integrated delivery sequence is current. This addendum does not change the recorded principle or approve unresolved technical details.
