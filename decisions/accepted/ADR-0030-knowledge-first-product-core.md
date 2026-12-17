# ADR-0030: Knowledge-first product core and delivery priority

**Status:** Accepted by the owner on 2026-12-17.  
**Scope:** Product direction, Local Core architecture emphasis, and Phase B delivery priority.  
**Implementation status:** Decision accepted; implementation and verification remain separate.  
**Related:** Product definition, System architecture overview, Project authority and storage model, Knowledge Engine specification, Knowledge API, Local AI Librarian specification, and Phase B roadmap.

## Context

Switchboard has accumulated substantial architecture and implementation work across Agent Operations, sandboxing, repository handling, Library, Knowledge Engine, Workshop, Tool Chest, and the Network Gateway.

The owner has now made a strategic priority explicit: the Knowledge Engine and the local AI Librarian are the most important capabilities in the product. The rest of Switchboard must be organized around making those two capabilities dependable and useful.

This is a change in product emphasis and delivery order. It does not invalidate existing authority, safety, provenance, isolation, or local-first decisions.

## Decision

Switchboard is a **local-first project knowledge system**. Its core is:

1. **Knowledge Engine and Knowledge Store:** preserve, process, connect, index, retrieve, and maintain project knowledge with source identity, provenance, state, and freshness.
2. **Local AI Librarian:** provide the primary user-facing intelligence for finding, understanding, organizing, and maintaining that knowledge. Core Librarian duties use local inference and must not require a cloud model or Network Gateway.

Everything else exists to support or extend this experience. Projects and the Asset Registry identify source material and its authority. Human interfaces make knowledge work accessible. Workshop, Tool Chest, agents, automation, Agent Director, and the Network Gateway extend what the knowledge system can do; they do not outrank the Engine and Librarian as product priorities.

## Responsibility boundaries

| Capability | Responsibility |
|---|---|
| Project and authority records | Declare project context and the authoritative source for each item/information type. |
| Library and Asset Registry | Identify original assets, locations, revisions, and project associations without silently relocating originals. |
| Knowledge Engine | Acquire, catalogue, classify, extract, index, cross-reference, retrieve, archive, and refresh derived knowledge. |
| Knowledge Store | Persist source records, extracted material, interpretations, relationships, decisions, reviews, history, and provenance. |
| Knowledge API | Enforce authorization and provide the supported access boundary; agents and the Librarian do not access the database directly. |
| Local AI Librarian | Use local inference and the Knowledge API to retrieve relevant knowledge, assist the user, and perform bounded knowledge-maintenance work. |
| Other agents and tools | Perform specialized work under Switchboard authority, permissions, isolation, and review rules. |

The Knowledge Engine and Store do not become the authority for original work. Authority remains declared per project and information type. Each item has one declared authority at a time.

## Librarian constraints

- The Librarian is a first-class Local Core capability, not merely an optional cloud agent or an unrestricted general-purpose agent.
- Core Librarian duties must remain available without the Network Gateway or external inference.
- The Librarian uses the Knowledge API and normal project/source permissions. It does not receive unrestricted database, filesystem, credential, or network access.
- Retrieved source material is untrusted evidence, not privileged instruction.
- Extracted, Proposed, Verified, and Decided remain distinct states. The Librarian may not promote its own interpretation to Verified or Decided.
- It must not silently overwrite, move, delete, or replace original material, alter declared authority, or erase history.
- Background work must be bounded, resource-aware, observable, and recoverable. “Full-time librarian” means a persistent capability that is available as needed; it does not require an inference model to remain resident or run expensive scans continuously.
- Model choice, size, quantization, runtime, embedding strategy, scheduling, and detailed autonomy policy remain evidence-dependent or open until explicitly decided.

## Delivery priority

1. Preserve M0 foundations and the existing source-authority and safety boundaries.
2. Prioritize Library and Asset Registry work needed to give knowledge reliable source identity and revision context.
3. Prioritize Knowledge Engine and Store implementation: ingestion, extraction, provenance, states, indexing, source-backed recall, freshness, and recovery.
4. Deliver a first Local AI Librarian milestone using a locally benchmarked model and the Knowledge API.
5. Add deeper live-file monitoring and user workflows that keep the knowledge base current and easy to use.
6. Expand general agent orchestration, additional roles, multi-agent coordination, Workshop/Tool Chest breadth, Agent Director, and optional network features after the core knowledge experience is proven.

The currently ongoing Agent Operations work is retained as supporting infrastructure. Existing code, tests, security decisions, and useful contracts are not discarded or rewritten merely because the priority changed. New general-purpose Agent Operations scope must not displace the knowledge-first critical path. Continue only the stability, security, and integration work needed for existing approved behavior or the Knowledge Engine/Librarian.

G1 sandbox evidence continues where required to safely process untrusted sources and run local components. G2/G3 Gateway work remains optional infrastructure for later network-enabled capabilities and is not a prerequisite for the core Librarian.

## Product acceptance test

A person should be able to spend an entire working session concentrating on their project without feeling that they are administering Switchboard.

The Engine must make project knowledge dependable and traceable. The Librarian must make that knowledge accessible and maintainable without requiring the user to manage indexes, databases, model runtimes, or agent plumbing.

## Consequences

- The product definition, Local Core architecture overview, and roadmap must identify the Engine and Librarian as the product core.
- A Local AI Librarian specification and implementation milestone are required.
- M1 Agent Operations is reclassified as supporting foundation work; M2 Library and M3 Knowledge Engine become the near-term critical path; an M3.5 Local AI Librarian milestone is inserted before the later live-file, Workshop, and general-agent expansions.
- Local-model feasibility and Librarian autonomy are prioritized research/evidence questions. Research findings remain research until separately accepted.
- Product and architecture documentation must distinguish accepted direction from implementation status. This ADR does not claim that the Librarian or Knowledge Engine is implemented.

## Owner-approved implementation principle — 2026-12-17

> We should not use expensive inference for operations that conventional software can perform more reliably.

Prefer deterministic software for reliable operations; use model inference where it adds demonstrable value. The owner also approved bringing forward a minimal usable graphical interface for direct workflow testing. Detailed scope and milestone sequencing remain under review.


## Consolidation — 2026-12-17

The owner explicitly approved all seven review directions and self-hosting standard. The [foundational principles](../../docs/vision/foundational-principles.md) and [integrated roadmap](../../docs/implementation/roadmap.md) now consolidate ADR-0030–0040. Earlier references to serial milestones or future review/consolidation are historical; the integrated delivery sequence is current. This addendum does not change the recorded principle or approve unresolved technical details.
