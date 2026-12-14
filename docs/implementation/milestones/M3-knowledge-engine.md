# M3 — Knowledge Engine

**Depends on:** M2; G1 starts alongside  
**Goal:** catalog source material, index supported content, preserve provenance and provide source-backed recall.

## Scope
SQLite persistence/migrations; FTS5; Go driver benchmark on target hardware; WAL and coordinated single-writer design; bounded readers/busy handling; backup/restore; Knowledge API; library-model stages (Acquisition, Cataloguing, Classification, Extraction, Indexing, Cross-reference, Reference, Archive, Curation); initial extractors for Markdown/text, PDF text with page locators, image metadata, tested Krita metadata, CAD metadata-only; knowledge states/provenance; Research Package intake as Proposed.

## Acceptance
- Recall results include exact source/version locators.
- FTS5 works for initial supported sources.
- Derived indexes rebuild equivalently.
- Concurrent reads and coordinated writes remain consistent.
- Database backup/restore succeeds.
- Driver performance measured on target hardware and documented.
- Proposals and Research Packages survive restore.
- No item becomes Decided without approval.
