# Integrated Local AI Librarian — engineering handoff

Status: implementation handoff for accepted ADR-0030; detailed implementation choices below are proposed work, not additional accepted ADRs.

## Start here
Read [ADR-0030](../decisions/accepted/ADR-0030-knowledge-first-product-core.md), [roadmap](../docs/implementation/roadmap.md), [authority model](../docs/architecture/project-authority.md), [M2](../docs/implementation/milestones/M2-library.md), [M3](../docs/implementation/milestones/M3-knowledge-engine.md), [M3.5](../docs/implementation/milestones/M3.5-local-ai-librarian.md), [Librarian specification](../docs/specifications/local-ai-librarian.md) and [Knowledge API](../docs/interfaces/knowledge-api.md).

Fetch this documentation branch and inspect divergence from the actual local implementation branch before integrating. Preserve uncommitted work and existing M1 behavior. Do not reset, force push, or merge into main without owner approval. Reconcile newer accepted ADRs rather than replacing them. Record exact base commit, reusable components, missing dependencies and test results in the next handoff.

## Approved target hardware
Dell Latitude 7420; 11th-generation Intel Core i7 (exact SKU unconfirmed); 16 GB RAM; 256 GB SSD; integrated graphics. CPU-first inference; integrated GPU acceleration is optional experimental work. Useful background knowledge maintenance must coexist with responsive foreground project applications. Dynamically manage CPU, memory and battery use; yield to foreground work. No dedicated GPU or network dependency may be assumed.

## First implementation slice (proposed execution order)
1. Inspect existing project identity, authority, safe-write, journal, permissions, sandbox and session packages; reuse their contracts where applicable. Verify actual implementation and tests rather than treating documentation as code.
2. Implement the minimum M2 registered source/asset identity, revision, location and project association path. Referenced sources first; explicit managed migration remains supported direction, never silently relocate originals. Git history remains Git's responsibility.
3. Implement the M3 source catalog, durable store, bounded extraction, deterministic FTS5 retrieval, source/version/locator and freshness. Start with trusted built-in text processing; do not enable untrusted processors before G1 evidence. Benchmark SQLite drivers per existing protocol.
4. Add a replaceable local inference adapter and bounded Librarian service using the authorized Knowledge API. Start with a fake model for deterministic tests. Real model selection follows target-hardware evidence. Keep inference out of direct database/filesystem access.
5. Deliver one end-to-end project-scoped question: register a source, index it, retrieve permitted evidence, generate a grounded answer with validated citations and freshness. If evidence is absent, stale or conflicting, disclose that. Model unavailable: deterministic search still works.
6. Add project briefs and proposed summaries/relationships, then bounded background maintenance with cancellation, retry, resource budgets and visible status. Do not grant authority to change originals or self-promote records.

## Benchmark research (parallel, not model approval)
Record OS, CPU SKU, available memory, model/runtime versions, quantization, context length, corpus, thread settings and workload. Compare small local models using identical grounded QA, classification, conflict and citation tests. Measure peak RSS, latency, throughput, CPU, battery/thermal behavior where measurable, and concurrent foreground responsiveness. Compare idle/on-demand operation with background work. Keep results under research/evidence; do not invent numeric acceptance thresholds or claim tests on hardware not available.

## Tests and stop conditions
Test cross-project denial before excerpt retrieval; hostile source instructions; fabricated citations; missing/stale sources; conflicts; model timeout/crash/cancellation; offline operation; restart and idempotent jobs; source revision changes; no original mutation; no self-verification. Use existing test conventions. Keep proposed/verified/decided states distinct. No cloud fallback. Report unsupported formats and incomplete isolation honestly.

## Definition of first useful delivery
A user can ask a project question locally, receive source-linked results and continue ordinary work while the Librarian maintains knowledge within resource limits. A person should be able to concentrate on their project for an entire working session without feeling like they are administering Switchboard.

Do not wait for broad M1 orchestration or Gateway work. Do not claim M2/M3/M3.5 complete until their acceptance evidence exists. Keep each implementation step bounded and independently reviewable.


## Governing direction — ADR-0031 (2026-12-17)

[Progressive Knowledge Enrichment](https://github.com/TBOHell/switchboard-workspace/blob/docs/knowledge-first-product-core-2026-12-17/decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md) governs this document wherever older wording conflicts. Read ADR-0031 first. Develop integrated slices, not isolated completed subsystems. Prioritize multi-nodal enrichment and early user testing. Do not implement unapproved detailed schemas.
