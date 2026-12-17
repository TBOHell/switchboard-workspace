# M3 — Knowledge Engine

**Depends on:** minimum usable M2 identities and source versions and applicable G1 evidence before any untrusted processing; G1 runs in parallel after M0  
**Goal:** catalog source material, index supported content, preserve provenance and provide source-backed recall.


## Integrated V1 delivery

This is a component track in the [integrated V1 roadmap](../roadmap.md), not a serial milestone blocker. Cycle 1 delivers durable authorized text retrieval; Cycle 2 persistent concepts/aliases, typed evidence-linked relationships, overlapping views and additive semantic search; Cycle 3 incremental maintenance and cross-pollination; Cycle 4 shared contextual memory. Accept deterministic traversal/reuse, model-independent IDs/relationships/history, deduplication/negative feedback, relevance separate from state, and recovery. Consider SQLite edges before a dedicated graph DB.

## Scope
- Finalize relational schema, migrations and source/content-store boundary.
- Benchmark the shortlisted Go SQLite drivers on target hardware using the [driver evaluation](../../specifications/sqlite-driver-evaluation.md) protocol and proposed [SQLite profile](../../specifications/sqlite-implementation-profile.md).
- Configure and test foreign keys, WAL candidate, synchronous durability, coordinated single writer, bounded readers, busy handling, checkpoint and backup/restore.
- Implement source catalog, processor registry, extraction runs and immutable source-version references.
- Implement processor contract with isolated, bounded processors.
- Initial stations: Markdown/text, PDF text with page/character locators, image metadata, tested Krita metadata; CAD metadata-only and labelled as such.
- Implement FTS5 with source/version/locator metadata and deterministic rebuild for fixed processor/configuration.
- Implement Knowledge API authorization, search/recall, excerpts, provenance trace, proposal and state-transition operations.
- Implement Library-model stages (Acquisition, Cataloguing, Classification, Extraction, Indexing, Cross-reference, Reference, Archive, Curation).
- Implement knowledge states Extracted, Proposed, Verified, Decided; confidence remains separate.
- Intake Research Packages as Proposed; validate source locators, conflicts and origin groups.
- Preserve proposals, Research Packages, reviews and decisions with backup/restore.

## Acceptance
- Recall results include exact source/version/locator and freshness.
- Unauthorized sources/snippets never appear.
- FTS5 works for initial supported sources; rebuild gives equivalent source-linked records.
- Processor failures/partial results do not replace previous successful derivatives.
- Driver selection is supported by reproducible target-hardware benchmark and full correctness/durability suite.
- Concurrent reads and coordinated writes remain consistent under fault tests.
- Database backup/restore succeeds.
- Proposals and Research Packages survive restore.
- Nothing becomes Verified or Decided without authorized evidence/review.
- No untrusted processor runs outside the minimum G1-verified isolation profile.
