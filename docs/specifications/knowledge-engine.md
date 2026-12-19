# Knowledge Engine specification

**Status:** Adopted product direction; detailed schema/processor/retrieval contracts are Phase A work.
**Product role:** The Knowledge Engine and Knowledge Store are one half of Switchboard's approved product core, paired with the Local AI Librarian under [ADR-0030](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md). The Engine maintains dependable, source-linked knowledge independently of any particular model or agent.


## Multi-nodal organization and progressive enrichment (ADR-0031–0040)

Assets and concepts have durable IDs independent of physical paths, model and runtime. Asset tags and Engine concepts are separate linked systems; user-defined overlapping views combine project, topics, assets, tags, concepts, contextual associations, evidence and history without copies. Exact taxonomy open. Canonical concepts, aliases and deduplication preserve provenance. Persist typed relationship candidates, evidence, negative feedback and distinguish relevance, confidence, state, freshness and authority. Deterministic traversal reuses established relationships; selective local inference creates proposed new understanding. Both continuous maintenance and bounded exploration are foundational. Acquisition registers immediately; processing stages recur incrementally on authorized meaningful interaction/revision events. Evaluate SQLite relational edges before dedicated graph database.

## 1. Purpose and metaphor
The system is named **Knowledge Engine**. Its conceptual model is a human library: collections, catalog, classification, indexes, cross-references, reference service, archive, research notes and curation.

Switchboard's product feature named **Library** is the asset catalog/storage/reference interface. It is distinct from the Knowledge Engine's broader library metaphor; it is one source collection the Engine understands.

## 2. Library model
| Library concept | Responsibility |
|---|---|
| Collection | Registered source material and source records |
| Catalog | Identity, title, type, metadata and provenance |
| Classification | Type/category/subject assignment |
| Index | Full-text and other retrieval indexes |
| Cross-reference | Links among sources, claims, assets, projects and decisions |
| Reference desk | Query, recall and source-backed retrieval |
| Archive | Historical records, provenance and prior states |
| Research notes | Extracted claims, interpretations and proposed findings |
| Curation | Review, verification, decision and retention |

## 3. Sources
Referenced/managed files, Git files at exact commit/path, conversations/messages, Research Packages, project instructions/decisions, tool outputs and user-approved external references. Extraction never silently changes original source content.

## 4. Processing
Acquisition -> Cataloguing -> Classification -> Extraction -> Indexing -> Cross-referencing -> Reference -> Archive -> Curation.

Format-specific stations declare actual support. Initial target: Markdown/plain text, PDF text with page/character locators, image metadata, tested Krita metadata, and CAD metadata-only. No universal format understanding is promised. Processors are isolated, bounded, versioned and prohibited from changing originals or promoting knowledge state.

## 5. Knowledge states
- **Extracted:** mechanically/programmatically derived from a source.
- **Proposed:** interpretation or relationship submitted for review.
- **Verified:** checked against adequate evidence with documented method.
- **Decided:** explicitly accepted as a project decision by an authorized actor.

Confidence is separate and never automatically changes state. Verified is not Decided. Freshness is a separate dimension from state.

## 6. Provenance
Every claim, passage, interpretation and relationship records source ID and exact locator, source version/fingerprint, processing method/version, agent/provider/tool attribution, creation/supersession times, state and review/decision record. Repetition from one origin counts as one evidence origin.

## 7. Database and indexing
SQLite is selected for structured metadata; FTS5 is initial full-text search. The Go driver awaits target-machine benchmark. WAL, coordinated single-writer, bounded readers, busy handling, foreign keys, backups, crash recovery and migrations are baseline design requirements to validate in M3.

Database access is behind Knowledge API. Agents/tools do not access SQLite directly. Large derived payloads may live in a managed content area referenced by stable IDs/checksums. Original material remains at declared authority. Proposals, Research Packages, reviews, decisions and curated notes require backup/restore.

## 8. Knowledge API
Authorized operations include source registration/inspection; search/recall; bounded source excerpt retrieval; extraction submission; claim/relationship proposal; verify/review; approve/decide; stale/missing/deleted handling; provenance/history query. Agents cannot run arbitrary SQL. See the Knowledge API operation contract.

## 9. Retrieval and freshness
Search applies project/source authorization before returning content. Results carry exact source version/locator, state, freshness and processor metadata. Relevance is not confidence or verification. FTS5 is the baseline; semantic retrieval is optional and additive. When source changes, dependent items are marked stale/superseded, then processed under scheduling policy. Recall discloses stale state and never silently substitutes a different version.

## 10. Acceptance
Recall contains exact source locators; unauthorized snippets are never exposed; states cannot be conflated; rebuild gives equivalent results; changed/deleted sources invoke lifecycle behavior; processor failures preserve previous outputs; restore succeeds; unsupported extractors are labelled.
