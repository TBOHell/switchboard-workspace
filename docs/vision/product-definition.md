# Switchboard product definition

**Status:** Adopted product direction. **Phase:** B — implementation.  
**Priority basis:** [ADR-0030 — Knowledge-first product core](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md).

## Purpose

Switchboard is a **local-first project knowledge system**. Its core is the Knowledge Engine and the Local AI Librarian.

The Knowledge Engine turns a person's accumulated project material into dependable, source-linked, searchable and connected knowledge. The Local AI Librarian uses local inference to help the person find, understand, connect and maintain that knowledge. Together they should make project knowledge useful over time without requiring the user to administer a database, index, model runtime or agent platform.

Projects, files, conversations, native applications, tools, agents and workflows exist to support or extend this core. Switchboard is not primarily a generic agent orchestrator, workflow runner, asset browser, or chat interface.

The product enables a person to:
- Keep original project material at its declared authority and make it discoverable without forced relocation.
- Build structured knowledge from approved project sources, conversations, decisions, research and tool outputs.
- Ask questions and resume work using local, source-backed retrieval.
- Understand relationships, provenance, freshness, conflicts and uncertainty.
- Let the Librarian perform bounded, observable knowledge-maintenance work.
- Use specialist tools and agents under explicit authority, permission, isolation and review rules.
- Continue essential knowledge work without network access.

## Product model

One Local Core provides Project/Authority records, Library and Asset Registry, Knowledge Engine, Knowledge Store, Knowledge API, and the Local AI Librarian. The Librarian uses a local model through a controlled runtime and accesses knowledge through the Knowledge API; it does not access the database directly.

Multiple human interfaces and agent adapters use shared Core contracts. An optional Network Gateway controls explicitly approved network-enabled components but is not required for local knowledge work or core Librarian duties.

Profiles over the same core:
- **Application:** normal windowed Linux application; primary.
- **Workspace:** full-screen project-oriented environment.
- **Headless:** local services without GUI. Headless does not imply a public listener, network server, remote desktop or remote-work feature.

## Core responsibility model

| Capability | Responsibility |
|---|---|
| Projects and Authority | Declare project scope, instructions, and authoritative source by project and information type. |
| Library and Asset Registry | Identify original assets, locations, revisions, and project associations without silently relocating originals. |
| Knowledge Engine | Acquire, catalogue, classify, extract, index, cross-reference, retrieve, archive, and refresh derived knowledge. |
| Knowledge Store | Persist source references, extracted material, interpretations, relationships, decisions, reviews, history, and provenance. |
| Knowledge API | Enforce authorization and provide the supported access boundary for all knowledge operations. |
| Local AI Librarian | Use local inference and the Knowledge API to answer, connect, organize, and maintain project knowledge within explicit limits. |
| Other agents, tools and workflows | Extend the system through the same source authority, permission, isolation and review rules. |

The Engine and Store do not become the authority for original work. Authority is declared per project and information type; each item has one declared authority at a time. Derived knowledge must retain the source version and locator from which it was produced.

## Principles

1. **Knowledge-first:** the Knowledge Engine and Local AI Librarian are the centre of the product.
2. **Local-first, network by exception:** core knowledge work and Librarian duties do not require cloud services or the Network Gateway.
3. **Explicit authority:** authority is declared per project and information type; no silent relocation or competing editable authority.
4. **Originals are protected:** the Engine records understanding and references, not replacements for source material.
5. **Provenance is mandatory:** material claims and relationships retain source, version, locator and processing history.
6. **Evidence states remain distinct:** Extracted, Proposed, Verified and Decided are separate; confidence is not verification.
7. **Librarian actions are bounded:** it cannot silently change originals, authority, or accepted decisions.
8. **Background work is observable:** processing is resource-aware, recoverable and clear about failures and stale inputs.
9. **Agent-agnostic:** roles and operating contracts are independent of model/vendor adapters.
10. **Isolation and permissions are explicit:** managed processors, tools and agents are constrained according to verified enforcement.
11. **Review before consequential change:** agent/Librarian proposals are staged; consequential changes require explicit authority.
12. **Local work remains independent:** network failure cannot compromise the Local Core.

## Primary workflows

- **Knowledge intake:** register sources and revisions, catalogue supported material, extract useful content, preserve provenance, and update indexes.
- **Ask the Librarian:** retrieve authorized project knowledge, answer with exact source references, and explain uncertainty, freshness and conflicts.
- **Project continuity:** assemble a grounded brief from project instructions, accepted decisions, current sources, open questions and relevant history.
- **Knowledge maintenance:** prioritize bounded refresh/reconciliation tasks and propose missing links, summaries, classifications or relationships for review.
- **Project work:** open and edit original assets in appropriate native applications; register stable saved revisions and refresh derived knowledge.
- **Specialist agent work:** delegate bounded tasks under project scope and permissions; review submissions before accepting changes.
- **External collaboration:** publish only a curated, approved read-only Agent Director projection; external submissions return through review.

## Non-goals

No built-in remote desktop streaming, remote application execution, remote GUI/session management, multi-device simultaneous editing, or network file sync as a substitute for Git or declared storage. The Knowledge Engine does not claim universal semantic understanding of every file format. The Librarian is not a truth oracle, autonomous project owner, unrestricted file editor, or substitute for user decisions. It must not promote its own interpretations to Verified or Decided, silently train models on user material, or automatically publish private context. Switchboard does not replace specialist CAD/creative applications.

## Delivery priority

1. Preserve the Local Core, project/source authority, safe-write, recovery and offline foundations already established.
2. Complete Library and Asset Registry foundations for stable source identity, revision, location and project association.
3. Build the Knowledge Engine and Store: source intake, extraction, provenance, states, indexing, source-backed recall, freshness and recovery.
4. Deliver a first Local AI Librarian using a locally benchmarked model and the Knowledge API.
5. Improve continuous source awareness, capture and everyday interfaces so the user does not manage the machinery.
6. Expand general agent orchestration, Workshop/Tool Chest breadth, multi-agent coordination, Agent Director, and optional network features.

Existing Agent Operations, handoff, sandbox and run-command work is retained as supporting infrastructure. It is not discarded, but broad new agent features must not displace the knowledge-first critical path.

## Technology direction

Linux first; Go Local Core; SQLite selected; FTS5 initial full-text search. The Go SQLite driver remains subject to target-machine benchmarks. Rootless Podman and Bubblewrap were evaluated for sandbox use; the accepted backend and its enforcement limits are recorded in the relevant ADRs. The local model/runtime, model size, quantization, context strategy, embeddings and reranking remain open pending target-hardware evaluation.

## Success

A person can concentrate on their project for an entire working session without feeling like they are administering Switchboard.

The Knowledge Engine makes project knowledge dependable, traceable and current. The Local AI Librarian makes that knowledge accessible and easier to maintain using local inference. The user should not need to manage databases, indexes, model processes, queues, or generic agent plumbing to get useful results.


## Governing direction — ADR-0031 (2026-12-17)

[Progressive Knowledge Enrichment](https://github.com/TBOHell/switchboard-workspace/blob/docs/knowledge-first-product-core-2026-12-17/decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md) governs this document wherever older wording conflicts. Product identity: local-first, multi-nodal, cross-pollinating knowledge environment. User-defined intellectual organization replaces routine physical-directory navigation.
