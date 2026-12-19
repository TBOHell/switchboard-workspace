# V1 milestone task breakdown

**Status:** execution map for the approved [integrated roadmap](roadmap.md). Individual tasks are proposed implementation sequencing within accepted direction, not approval of detailed technical choices. Milestone IDs remain component/evidence tracks. Existing verified work is retained.

## Cycle 0 — Foundation/reuse and target inventory (start here)

- C0.1 Compare actual local branch against documentation branch and current remote; inventory shared Core, authority, IPC, journal, write, permissions, context/Entry Pack, handoff, sandbox, staging and backup contracts. Note existing test evidence, gaps, branch SHA and risks.
- C0.2 Run applicable verifier and identify required target-machine recovery/isolation gates. Establish independent known-good preview home, test home and recoverable snapshots. Never use live knowledge for experiments.
- C0.3 Inventory Latitude OS/kernel/CPU/RAM/storage/iGPU/namespace support. Benchmark Go SQLite candidates and local model/runtime candidates in parallel with later slices; obtain approvals for open schema/durability and runtime choices as needed.
- C0.4 Define a minimal authorized Core-to-GUI interaction, test corpus, target evidence plan and bounded first work package. Choose GUI toolkit by evidence, not assumption.

**Done when:** documented existing implementation and gaps, accepted task-specific contracts and recovery/isolation checks, explicit next slice. No broad M1 expansion.

## Cycle 1 — Register, find and open (M2/M3/early M7)

- C1.1 Implement minimum canonical asset ID, revision/location/source-version and project association through shared Core; hash is matching evidence, not identity.
- C1.2 Explicit managed import from mounted storage: preview, copy/verify/register, safe migration confirmation, recovery, source retention until verified and authorized. Referenced and Git-authoritative sources preserved. No silent original moves/deletion. Handle missing, copies, ambiguous duplicates and stable saves.
- C1.3 Implement durable source catalog and tested SQLite/FTS5 path, authorized deterministic metadata/text search and exact source locator/freshness. Use trusted bounded text inputs first. Enable formats only with correct processing/isolation evidence.
- C1.4 Provide minimal windowed Projects/Library view: import, find, open in native application, meaningful processing status and source inspection. Shared API; no direct DB.
- C1.5 Test permissions, copy/move/rebuild, stable identity, interruption, restore, offline and model-unavailable access. Install earliest dependable preview once appropriate evidence passes; use Switchboard docs as first corpus.

**Done when:** owner can safely import a copy of real material and find/open it without manually sorting physical directories. Preview remains limited/degraded without Librarian.

## Cycle 2 — Understand and connect (M2/M3/M3.5/early M7)

- C2.1 Decide minimal persistent concept IDs, aliases, typed relation/evidence records, tags distinct but linked, overlapping user-defined views. Evaluate SQLite edges; avoid invented migration-ready DDL.
- C2.2 Implement deterministic traversal/retrieval and provenance, bounded semantic retrieval additive to exact search, proposals/reviews and identity deduplication.
- C2.3 Implement provider-neutral Librarian capability contract and fake adapter conformance tests; benchmark and select compatible local runtime/model with user approval of consequential choices.
- C2.4 Implement grounded Q&A and initial enrichment/classification, concept and relationship proposals, exact citation checking, reusable inference outputs. Validate hostile source instructions and authorization before content retrieval.
- C2.5 Add GUI concept/project views, evidence drill-down, Librarian interaction, freshness/conflict and proposed/verified distinction. Test runtime failure and model-swap preservation of identities/relationships/history.

**Done when:** owner can find related material, ask a grounded local question and reuse stored associations without repeating inference.

## Cycle 3 — Maintain and discover (M2/M3/M3.5/minimum M4/early M7)

- C3.1 Connect authorized imports and stable revisions to bounded extraction/refresh jobs with durable retry, cancellation and staleness. Basic open/edit/save/new revision for supported files; prevent partial read.
- C3.2 Resource-aware scheduler: interactive/foreground first; maintenance above discretionary exploration; CPU, memory, thermal, battery, storage budget and backoff. No unbounded rescans or permanent model-residency requirement.
- C3.3 Bounded autonomous discovery across authorized contexts; identify useful novel associations and gaps, record source/version/locator, deduplicate, correct/reject and inspect. Use project activity as soft relevance evidence, not verification.
- C3.4 Expose meaningful progress, errors, pause/cancel/prioritize and evidence without queue admin. Test interruption, restart, contention, duplicate suppression and negative feedback.

**Done when:** changes are detected/refreshed with reliable revision history; unexpected useful connection is discoverable; ordinary applications remain responsive while work progresses.

## Cycle 4 — Remember and resume (M3/M3.5/minimum M6/early M7)

- C4.1 Reuse Entry Packs, handoff and project decision records. Define durable conversation/message/attachment identities and permissioned meaningful-work events; finalize retention/deletion policy before exposing capture.
- C4.2 Incremental interpretation of concepts, episodic/semantic/procedural knowledge, alternatives, rationale, decisions, rejection, supersession, methods and outcomes; preserve source and context. Never elevate inferred preferences to authority.
- C4.3 Compose bounded authorized new-session context from shared knowledge; no isolated model/chat memory silo or blanket surveillance.
- C4.4 Test correction/deletion lineage, scope, independent evidence, decision provenance, hostile content and continuity after model replacement/restart.

**Done when:** owner resumes a real project with useful historical reasoning and relevant assets/decisions, no manual transcript reconstruction.

## Cycle 5 — Consolidate and release V1

- C5.1 Verify all eight V1 acceptance categories (see acceptance matrix) on the Latitude, actual workday/session and representative mixed corpus. Record tested workload/quantitative thresholds, limitations and open defects.
- C5.2 Offline test, target durability, safe migration/restore, update/rollback, model replacement and capability-specific enforcement. Independent recovery from a known-good snapshot using external tools.
- C5.3 Package a stable windowed Linux installation; keep experimental builds/data separate; preserve ordinary Git and external editing. Support Switchboard's ongoing development with a real project, not a mock demo.

**Done when:** all foundational V1 gates pass with retained evidence and owner release approval. Do not label preview as V1.

## Later component expansion (retained, not V1 blockers)

M4 rich live-file/multi-file profiles; M5 Workshop/Tool Chest tool trust, launch, update, permissions and isolation; M6 general managed adapters, Researcher/Director, teams, delegation and staging; M7 mature windowed/full-screen/headless interfaces, theme designer and eventual desktop workspace; G2/G3 optional Gateway and enforcement only before enabling network capabilities. G1 evidence remains mandatory for exposed processing/agent features. Existing milestone specs retain individual detailed contracts and gates.

## Every task handoff

Include branch/base SHA, reviewed dependencies and approved decisions, code/docs/test changes, evidence environment, blocked/skipped tests, risks, recovery notes and exact next task. Never reset, force-push or merge main without owner's separate approval.
