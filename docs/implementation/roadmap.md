# Implementation roadmap

**Status:** Phase B authorized by the owner on 2026-12-14. Product priority revised and accepted on 2026-12-17 under [ADR-0030](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md). This roadmap separates accepted direction from implementation/test status.

## Product priority

The Knowledge Engine and Local AI Librarian are Switchboard's product core. The near-term critical path is:

**M2 Library and Asset Registry → M3 Knowledge Engine and Store → M3.5 Local AI Librarian.**

Existing M1 Agent Operations work is retained as shared infrastructure, but its broad feature expansion is no longer the next product priority. Do not discard completed M1 work or rewrite its security/permission foundations. Limit additional M1 work to stability, security, already-approved obligations, and components needed by the knowledge-first path.

## Phase A — Specification baseline

The consolidated Phase A specification remains the baseline at commit `2bc3847da2890c36f94d785e1f7bacb92204a257`. Owner approval authorizes Phase B; it does not silently accept every proposed ADR or prove all contracts are implemented.

## Phase B — Main milestone sequence

- **M0 Foundations — implementation/test acceptance complete.** Private home/runtime, safe writes, journal, local health IPC, explicit-input backup/restore, mixed-authority fixture and offline verification. Target-filesystem and target-storage drills remain release gates.

- **M1 Agent Operations foundations — existing work retained; scope bounded.** The current implementation snapshot contains project context records, instructions/routes, handoffs, permission resolution, adapter/session foundations, Repository Manager inspection, Sandbox Manager integration and the initial `sb run` path. Preserve this work. Continue necessary security, correctness, context/authority and lifecycle fixes, plus integration required by the Librarian. Defer broad multi-agent orchestration, additional general-purpose agent features, and remote-provider expansion until after the first usable Local AI Librarian. M1 is not a prerequisite for completing all of M2/M3; only the project/authority/context foundations they actually consume are required.

- **M2 Library and Asset Registry — next implementation priority.** Stable asset IDs, revision/location records, project associations, safe source discovery/registration, ambiguity and missing-state handling, Git references, rebuild/reconciliation and identity drills. Original files are not silently moved, overwritten or deleted.

- **M3 Knowledge Engine and Store — primary engineering priority.** SQLite schema/migrations and durability, source/version catalog, processor registry, extraction, FTS5, Knowledge API, provenance, knowledge states, source-backed recall, staleness and recovery. Keep deterministic search/retrieval useful without a model. Untrusted processors remain disabled until the minimum G1-verified isolation profile exists.

- **M3.5 Local AI Librarian v0 — new core milestone.** Benchmark local models/runtimes on target hardware in parallel with M2/M3. Deliver bounded, local-inference Librarian workflows using the Knowledge API: grounded questions and answers, project/session briefs, freshness/conflict reporting, Proposed summaries/relationships, and visible resource-aware maintenance. No cloud dependency, direct database access, silent source mutation, or self-promotion to Verified/Decided.

- **M4 Live Files — continuous freshness expansion.** Floor Watch, stable-save detection, reconciliation, Revision Registration, separate Understanding queues, sleep/wake recovery and multi-file snapshot handling. Basic source/version freshness needed for M3 and M3.5 belongs in those milestones; the full live-edit monitoring workflow does not block first Librarian delivery.

- **M5 Workshop and Tool Chest.** Native-application launch/integration, processor package management, tool trust and update lifecycle, session tracking and enforcement evidence.

- **M6 Agent Runtime and Conversations.** Broader provider-independent managed adapters, conversation lifecycle, Researcher, Agent Director, multi-agent coordination, staging/review integration and advanced agent execution. This expands the system around the knowledge core; it does not replace or own it.

- **M7 Desktop App and profiles.** Application, Workspace and Headless presentation over the shared Local Core, with the Librarian and knowledge workflows as the primary user experience.

## Gateway and isolation tracks

- **G1 Sandbox feasibility/evidence:** continue in parallel where needed for safe local processing and managed local components. Prioritize evidence required by Knowledge Engine processors and local model/runtime execution. Each capability is classified separately; unsupported processors remain disabled or explicitly constrained.
- **G2 Gateway Service:** defer broad implementation until a specific optional network-enabled capability needs it. Local knowledge capture, indexing, retrieval and core Librarian workflows do not wait for G2.
- **G3 Network Enforcement:** required before enabling network-managed cloud agents or network-enabled tools. It is not a prerequisite for the knowledge-first local core.

## Dependency rules

- M2 depends on M0 and the minimum project/source-authority records needed to register assets; it does not wait for every M1 agent feature.
- M3 depends on stable Library/Asset Registry identity and revision references. SQLite durability, backup/restore and source provenance are release-critical.
- M3 may use trusted, bounded built-in processors while G1 evidence is incomplete; untrusted processors stay disabled until the applicable isolation profile is verified.
- M3.5 depends on usable M3 source-backed retrieval and Knowledge API operations. Local model/runtime evaluation starts earlier, in parallel with M2/M3.
- M4 improves automatic source freshness but is not a prerequisite for the initial Librarian if explicit registration/refresh and reliable source versions are available.
- Local Core and core Librarian workflows never depend on the Network Gateway.
- Agent submissions remain staged and reviewed; Librarian/agent interpretations never silently become Verified or Decided.

## Development controls

One bounded step per session; each step has a reviewed spec, testable “Done when”, and clear acceptance evidence. Preserve the existing M1 implementation and history. Use task branches/worktrees, protected integration and owner review. Update code, tests, specs, decisions and handoffs together. Do not expand optional marketplace, remote-work or broad cloud orchestration scope ahead of the knowledge-first core.

## Product success test

Can someone concentrate on their project for an entire working session without feeling like they are administering Switchboard? The Knowledge Engine must keep knowledge dependable; the Local AI Librarian must make it accessible and maintainable without exposing the user to the machinery.


## Governing direction — ADR-0031 (2026-12-17)

[Progressive Knowledge Enrichment](https://github.com/TBOHell/switchboard-workspace/blob/docs/knowledge-first-product-core-2026-12-17/decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md) governs this document wherever older wording conflicts. Deliver integrated vertical slices across M2/M3/M3.5, with early minimal graphical interface. Full milestone restructuring follows remaining review.
