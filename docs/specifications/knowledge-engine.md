# Knowledge Engine specification

**Status:** Adopted product direction; exact schema/extractor contracts remain Phase A work.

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

Format-specific stations declare actual support. Initial target: Markdown/plain text, PDF text with page locators, image metadata, tested Krita metadata, and CAD metadata-only. No universal format understanding is promised.

## 5. Knowledge states
- **Extracted:** mechanically/programmatically derived from a source.
- **Proposed:** interpretation or relationship submitted for review.
- **Verified:** checked against adequate evidence with documented method.
- **Decided:** explicitly accepted as a project decision by an authorized actor.

Confidence is separate and never automatically changes state. Verified is not Decided.

## 6. Provenance
Every claim, passage, interpretation and relationship records source ID and exact locator, source version/fingerprint, processing method/version, agent/provider/tool attribution, creation/supersession times, state and review/decision record. Repetition from one origin counts as one evidence origin.

## 7. Database and indexing
SQLite is selected for structured metadata; FTS5 is initial full-text search. The Go driver awaits target-machine benchmark. WAL, coordinated single-writer, bounded readers, busy handling, foreign keys, backups, crash recovery and migrations are baseline design requirements to validate in M3.

Local Core owns database access. Agents/tools use Knowledge API. Derivatives are rebuildable when source records exist. Proposals, Research Packages, reviews, decisions and curated notes require backup/restore.

## 8. Knowledge API
Authorized operations include source registration/inspection; search/recall; source excerpt retrieval; extraction submission; claim/relationship proposal; verify/review; approve/decide; stale/missing/deleted handling; provenance/history query. Agents cannot run arbitrary SQL.

## 9. Freshness
Every derivative identifies source revision. When source changes, dependent items are marked stale/superseded, then processed under scheduling policy. Recall discloses stale state and prefers current results. History remains traceable under retention rules.

## 10. Acceptance
Recall contains exact source locators; states cannot be conflated; rebuild gives equivalent results; changed/deleted sources invoke lifecycle behavior; restore succeeds; unsupported extractors are labelled.
