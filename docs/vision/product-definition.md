# Switchboard product definition

**Status:** Adopted product direction. **Phase:** B — implementation.  
**Priority basis:** [Approved foundational principles](foundational-principles.md), ADR-0030–0040. All seven review directions owner approved on 2026-12-17.

## Purpose

Switchboard is a **local-first, multi-nodal, cross-pollinating knowledge environment** that progressively develops, preserves and applies knowledge through ordinary project work.

It combines a managed asset environment, a persistent Knowledge Engine and a Local AI Librarian to provide continuity, organization, understanding and discovery across projects.

Switchboard allows users to concentrate on their work while the environment continuously maintains and enriches their accumulated knowledge.

The Knowledge Engine turns a person's accumulated project material into dependable, source-linked, searchable and connected knowledge. The Local AI Librarian uses local inference to help the person find, understand, connect and maintain that knowledge. Together they should make project knowledge useful over time without requiring the user to administer a database, index, model runtime or agent platform.

Projects, files, conversations, native applications, tools, agents and workflows exist to support or extend this core. Switchboard is not primarily a generic agent orchestrator, workflow runner, asset browser, or chat interface.

The product enables a person to:
- Import project material explicitly into Switchboard-managed storage where appropriate, or reference declared originals (including native Git). Intellectual organization is independent of physical location; ordinary browsing does not require physical-folder navigation.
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

[Progressive Knowledge Enrichment](foundational-principles.md#primary-principle--progressive-knowledge-enrichment) is the main principle. The complete owner-approved foundational standards, including persistent intelligence/selective inference, continuous stewardship and discovery, contextual memory, progressive disclosure, shared Core and self-hosting, are recorded in [foundational principles](foundational-principles.md).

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

Develop the Library/Asset Registry, Knowledge Engine, required replaceable local Librarian and minimal windowed Application together through integrated usable cycles. Start with registration/retrieval, then grounded local answers and concept relationships, then maintenance/discovery, then shared contextual continuity and V1 consolidation. Maintain a safe preview on the Latitude 7420 and use actual Switchboard development to validate improvements. The model is required for full operation; existing knowledge and recovery remain accessible during degraded inference.

Provide a mature full-screen Workspace later, then develop Switchboard toward a primary Linux graphical working environment using the same Core. Existing Agent Operations, handoff, sandbox and run-command work remains shared supporting infrastructure; broad tools, agents, cloud and desktop integrations do not block V1. See [roadmap](../implementation/roadmap.md).

## Technology direction

Linux first; Go Local Core; SQLite selected; FTS5 initial full-text search. The Go SQLite driver remains subject to target-machine benchmarks. Rootless Podman and Bubblewrap were evaluated for sandbox use; the accepted backend and its enforcement limits are recorded in the relevant ADRs. The local model/runtime, model size, quantization, context strategy, embeddings and reranking remain open pending target-hardware evaluation.

## Success

A person can concentrate on their project for an entire working session without feeling like they are administering Switchboard.

The Knowledge Engine makes project knowledge dependable, traceable and current. The Local AI Librarian makes that knowledge accessible and easier to maintain using local inference. The user should not need to manage databases, indexes, model processes, queues, or generic agent plumbing to get useful results.
