# M3 — Knowledge Engine

**Depends on:** M2 and minimum G1 isolation evidence for untrusted processors; G1 runs in parallel after M0  
**Goal:** catalog source material, index supported content, preserve provenance and provide source-backed recall.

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


## Governing direction — ADR-0031 (2026-12-17)

[Progressive Knowledge Enrichment](https://github.com/TBOHell/switchboard-workspace/blob/docs/knowledge-first-product-core-2026-12-17/decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md) governs this document wherever older wording conflicts. Implement persistent concept identity and source-linked relationship scaffolding incrementally with Librarian; evaluate SQLite relational edges before graph database.
