# ADR-0031: Progressive Knowledge Enrichment

**Status:** Accepted owner direction, 2026-12-17. Supplements ADR-0030. Detailed schemas, algorithms and milestone sequencing remain to be designed.

## Central principle

Every registered asset has a stable identity independent of its physical location. The Local AI Librarian progressively enriches assets through interpretation, classification, concept discovery and contextual relationships. The Knowledge Engine preserves these relationships in a reusable, searchable, multi-nodal structure. Actual project work provides additional evidence that strengthens, challenges or extends existing associations.

Previously established knowledge remains accessible without repeated inference.

## Product identity

Switchboard is a local-first, multi-nodal, cross-pollinating knowledge environment.

> Its physical location does not determine where it belongs intellectually.

Physical storage is independent of intellectual organization. Normal user interaction takes place through user-defined knowledge structures, views, inferences and connections, not physical directories. Provide simple mounted-storage intake and explicit transfer into Switchboard-managed storage, followed by registration and progressive Librarian enrichment. Preserve ordinary filesystem compatibility, declared authority, safe migration and recovery; do not silently move originals or override Git authority. Knowledge Engine stores derived knowledge and references, not necessarily original file bytes.

## Organization and identity

Assets and concepts both have persistent identities. Support multiple independent organizational layers beyond asset identity, tags and contextual relationships. Users can create their own overlapping structures without moving or duplicating original files. Exact layer taxonomy and relationship schema remain open. Cross-project discovery respects access policy.

## Continuous enrichment

The Librarian builds initial classifications, concepts and contextual associations, and maintains them through background work and interactions with users and other Switchboard components. Continuous responsibility does not require continuous inference or permanent model residency. The Engine uses this scaffolding to traverse relationships, discover candidate connections and support cross-pollination; semantic interpretation uses the Librarian when needed. Preserve evidence and provenance for new inferences. Actual use provides soft evidence of relevance, not factual verification or authority. Explicit review remains necessary for Verified and Decided transitions.

## Accepted safeguards

- Progressive, interruptible resource-aware ingestion on the approved Latitude 7420 benchmark.
- Canonical concepts, aliases and deduplication to avoid uncontrolled tag proliferation.
- Provenance, negative feedback and independent relevance/confidence/verification/authority dimensions to prevent self-reinforcing errors.
- Immediate registration and basic deterministic search before enrichment completes.
- Conventional software first: do not use expensive inference for operations conventional software can perform more reliably.
- Evaluate relational node/edge representation in SQLite before introducing a dedicated graph database.

## Workspace direction

Deliver an early minimal windowed Linux application for actual user testing; expand to a full-screen project workspace; ultimately support Switchboard as the primary graphical working environment over Linux (e.g. Arch or Ubuntu). This is not a decision to implement a custom compositor or display server. Existing Linux infrastructure should be evaluated.

## Delivery implications

Develop Engine and Librarian together in integrated vertical slices: registration/retrieval, grounded local answers, change detection and maintenance, project continuity. Include a minimal usable graphical interface in early cycles. Retain engineering checkpoints while revising dependencies after the seven-point architecture review. Do not treat this ADR as evidence of implementation completion.


## Consolidation — 2026-12-17

The owner explicitly approved all seven review directions and self-hosting standard. The [foundational principles](../../docs/vision/foundational-principles.md) and [integrated roadmap](../../docs/implementation/roadmap.md) now consolidate ADR-0030–0040. Earlier references to serial milestones or future review/consolidation are historical; the integrated delivery sequence is current. This addendum does not change the recorded principle or approve unresolved technical details.
