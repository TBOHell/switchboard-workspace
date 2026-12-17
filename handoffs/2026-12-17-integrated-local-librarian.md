# Integrated Local AI Librarian and Knowledge Engine — engineering handoff

**Status:** All seven architecture reviews and self-hosting standard explicitly owner-approved 2026-12-17. Start Cycle 0 now; this is an implementation direction, not a completed code or hardware claim.

## Required reading (in order)

1. [Repository instructions](../AGENTS.md) and [foundational principles](../docs/vision/foundational-principles.md).
2. [V1 roadmap](../docs/implementation/roadmap.md), [task breakdown](../docs/implementation/milestone-task-breakdown.md), [acceptance matrix](../docs/testing/acceptance-matrix.md).
3. [Library](../docs/specifications/library-asset-registry.md), [Engine](../docs/specifications/knowledge-engine.md), [Librarian](../docs/specifications/local-ai-librarian.md), [Knowledge API](../docs/interfaces/knowledge-api.md), and applicable authority/security contracts.
4. [Decision register](../status/decision-register.md), [open questions](../status/open-questions.md), [Phase B evidence](../status/phase-b-progress.md), any later local handoffs. ADR-0030–0040 exact decisions are accepted; proposed detailed contracts are not automatically approved.

## Branch integration (first action)

Documentation branch: `docs/knowledge-first-product-core-2026-12-17`. At planning review, it was 45 documentation commits ahead of and zero behind remote `impl/run-command` at `7181ee98554335a96919744dff8c4e8a3a03f86f`; consolidation adds documentation only. Fetch and verify actual local working tree, branches and current remote refs first. Preserve uncommitted work; inspect divergence and reconcile with newer accepted decisions and implementation. Bring updated docs into an appropriate task branch with normal review; do not reset, force-push, or merge main. Reuse existing code only where verified suitable. The current local machine may contain newer work than GitHub.

## Cycle 0 — first engineering assignment

Perform a read-only implementation inventory, then propose one bounded integrated Cycle 1 slice:
- Identify reuse candidates: Core/home and authority, safe-write/journal, IPC, backup/recovery, project context, Repository Manager, permissions, sandbox/session/run-command, staging and handoffs; record test and compatibility status, not assumptions.
- Establish target environment and baseline test corpus; verify independent known-good/data and disposable experiment separation. Record recovery path; retain Git and external editor/terminal/filesystem access.
- Identify exact missing durable identity, revision/source and permitted Knowledge API operations; map contracts and review open SQLite, schema and toolkit decisions. Do not design new global infrastructure without demonstrating existing gap.
- Prepare one smallest complete usable vertical slice: explicit safe registration/intake of a supported document; basic authorized deterministic search with source locator; minimal windowed UI to import, find and open it. Test from UI through Core to store, including permissions, source safety, offline/rebuild/restore. Install earliest dependable preview only when relevant safety gates pass.
- Start local benchmark work in parallel. Implement compatible fake adapter for tests when useful; real local model and role-conformance follow from evidence, not an assumed brand. Cycle 2 introduces actual local grounded assistance and durable concept/relationship enrichment.

Proceed through Cycle 3 stewardship and discovery, Cycle 4 contextual memory, Cycle 5 V1 consolidation. Do not wait to finish all M2/M3/M1/M7 in isolation. Maintenance and autonomous exploration are both foundational; minimum live-file revision refresh and conversation continuity are early delivery, not deferred optional add-ons.

## Target hardware (fixed baseline)

Dell Latitude 7420; 11th-generation Intel Core i7 (exact SKU unconfirmed); 16 GB RAM; 256 GB SSD; integrated graphics; Linux. CPU-first inference; integrated GPU optional experiment. Useful background stewardship must coexist with responsive foreground project applications. No dedicated GPU, cloud inference or perpetual resident model assumed. Existing G1 evidence from historical drill host/Steam Deck is not Latitude evidence.

Benchmark actual OS/CPU SKU, model/runtime/version/quantization/context/threads, representative corpus and workload. Measure source-grounded quality, classification, useful new relations, citation fidelity, latency, throughput, peak memory, CPU, thermal/battery/storage pressure where measurable, foreground responsiveness, cancellation and recovery. Establish measurable thresholds with owner after evidence. Compare candidate SQLite drivers, model and GUI choices separately. No invented performance targets.

## Non-negotiable boundaries

**We should not use expensive inference for operations that conventional software can perform more reliably.**

Persistent stable asset/concept IDs and accumulated knowledge outlast model/runtime and physical paths. Full operation requires compatible local Librarian; deterministic retrieval/recovery remain in degraded mode. No cloud fallback. Preserve source authority, Git workflows, permission filtering before excerpts and traversal, provenance, correction/deletion lineage and evidence states. Usage and inferred preferences do not confer authority. No silent originals mutation, self-verification, direct model SQL or unrestricted filesystem access. Only verified capability-specific isolation supports untrusted processing. Foreground work wins; maintenance precedes discretionary exploration. No blanket surveillance or routine queue administration.

## Reporting and stop conditions

Every task includes test/evidence with exact commit/host, changed files, reusable components and gaps, open decisions/approval needed, known limitations, risks, recovery steps and next task. Test hostile content, stale/missing/conflicting evidence, duplicate/ambiguous IDs, cross-project denial, interruption/recovery, model failure/replacement, offline and foreground load as relevant. Stop on unresolved consequential authority/security/storage decisions, instead of guessing. Keep development and real knowledge separate.

**V1 release gate:** Switchboard V1 must support the ongoing development of Switchboard itself without requiring the user to maintain a separate manual knowledge management workflow. Use the actual project on the laptop, not a mock demo; preserve external recovery. **Switchboard must never be required to repair Switchboard.**
