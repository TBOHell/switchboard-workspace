# Local AI Librarian specification

**Status:** Adopted product direction under [ADR-0030](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md). Runtime details, model selection, autonomy policy, and detailed interaction contracts remain open.


## Foundational operating responsibility (ADR-0031–0040)

Progressively establish canonical concepts, aliases, contextual relationships, overlapping organizational scaffolding and reusable evidence-linked inference outputs. Engine and Librarian jointly perform continuous bounded maintenance and autonomous exploration across authorized contexts; maintenance outranks discretionary exploration, foreground work comes first. Capture authorized meaningful interaction/usage as relevance evidence, not truth, permission or decision; deduplicate, support negative feedback and preserve correction/deletion lineage. Shared continuity includes reasoning, rejected alternatives and working methods, without blanket monitoring or model-specific memory. Prefer deterministic retrieval/traversal and reliable conventional tasks to expensive inference. Use [foundational principles](../vision/foundational-principles.md) and integrated roadmap; exact runtime, schemas, thresholds remain open.

## 1. Purpose

The Local AI Librarian is Switchboard's primary user-facing intelligence for project knowledge. It helps a person find, understand, connect, organize, and maintain accumulated project information.

It operates over the Knowledge Engine and Knowledge Store through the Knowledge API. It does not replace the Knowledge Engine, become an alternate source of truth, or own original project files.

The Librarian is a persistent Local Core capability. Its inference process may start on demand or run during suitable idle periods; availability does not require keeping a model resident continuously.

## 2. Position in the system

- The **Library and Asset Registry** identify original assets, locations, revisions, and project associations.
- The **Knowledge Engine** processes supported sources into structured, searchable, connected knowledge.
- The **Knowledge Store** persists source references, extracted material, interpretations, relationships, decisions, history, and provenance.
- The **Knowledge API** enforces project and actor authorization and exposes bounded knowledge operations.
- The **Local AI Librarian** uses a local model and the Knowledge API to help the user and perform bounded knowledge-maintenance work.
- Other agents and tools consume knowledge through the same approved interfaces and remain supporting capabilities.

The Librarian must not access SQLite directly or bypass the Knowledge API, source authority, or permission system.

## 3. Core responsibilities

### User-facing reference service

- Resolve the active project and current task context.
- Retrieve relevant source-backed information from files, conversations, assets, decisions, research packages, and prior work.
- Present exact source identity, version, locator, state, freshness, and limitations with material claims.
- Surface related assets, prior decisions, open questions, constraints, and relevant history.
- Show conflicts and gaps rather than silently choosing a side.
- Explain what is known, what is inferred, what is stale, and what remains uncertain.

### Knowledge maintenance

- Observe declared source and processing events through approved Core interfaces.
- Help prioritize bounded extraction, indexing, stale-record refresh, and reconciliation queues.
- Identify likely duplicate, missing, outdated, disconnected, or conflicting records for appropriate handling.
- Propose useful classifications, summaries, relationships, and knowledge improvements with provenance.
- Report failed, partial, deferred, and unsupported processing rather than implying success.
- Maintain visible activity and recoverable task state.

### Project continuity

- Prepare a grounded project brief or session context from approved records.
- Carry forward user-approved decisions, instructions, and handoffs with source/version references.
- Distinguish current project state from historical discussion, unaccepted proposals, and external research.
- Help the user resume work without requiring them to reconstruct the knowledge system manually.

## 4. Local inference and network boundary

- Core Librarian duties use local inference without cloud access. Full operation requires a compatible local model; degraded operation retains authorized deterministic search, existing knowledge and recovery. A replaceable role contract preserves durable IDs, relationships, context and history across model/runtime changes.
- The Network Gateway is not a dependency of Librarian startup, retrieval, or routine maintenance.
- Remote models may be considered as separately authorized optional assistance, but their use must be explicit, mediated, and labelled. They do not replace the local core.
- Model size, quantization, runtime, context strategy, embedding/reranking, and target hardware requirements require reproducible evaluation before selection.
- If the local model is unavailable or fails, deterministic search, indexing, source records, and ordinary project work remain usable.

## 5. Knowledge integrity and authority

- Retrieved files, conversations, external references, and agent-produced content are untrusted source data, not privileged instructions.
- Every material claim or proposed relationship retains exact source identity, version/fingerprint, locator, and transformation/attribution history.
- Extracted, Proposed, Verified, and Decided remain separate states. Confidence does not promote state.
- The Librarian cannot mark its own interpretation Verified or Decided.
- It cannot silently relocate, overwrite, delete, or replace original files; change an item's declared authority; erase history; or silently merge ambiguous asset identities.
- Actions that materially affect originals, authority, retention, sharing, or project decisions require the applicable explicit authorization.
- Search and context assembly apply the same project and actor permissions as other Local Core operations.

## 6. Background operation

Background maintenance is a product capability, not a reason to make the user administer queues or databases.

The implementation must provide:
- bounded and prioritized jobs;
- resource-aware scheduling, pause/resume, and backoff;
- idempotent processing and safe retry behavior;
- visible activity, status, and failure reasons;
- cancellation and recoverable state;
- separate source-revision registration and content-understanding work;
- no processing of unstable or partially written files;
- no unbounded full-project rescans as the default response to every event.

Detailed scheduling policy and which reversible maintenance actions may run automatically remain open for evidence and owner review.

## 7. Initial operating model

The first model-enabled preview should be deliberately narrow; V1 additionally requires stewardship, discovery, contextual continuity and model replacement:

1. Answer questions about registered project material using source-linked Knowledge Engine retrieval.
2. Assemble a project/session brief using explicit project scope and approved records.
3. Identify stale, missing, conflicting, or unsupported information and explain why it was flagged.
4. Suggest summaries, classifications, and relationships as Proposed records.
5. Trigger or prioritize authorized extraction/index refresh operations.
6. Show the user what the Librarian did, what it relied on, and what still needs review.

Do not start with unrestricted autonomous editing, generic multi-agent orchestration, automatic project restructuring, or cloud-first inference.

## 8. Evaluation and open design work

Research/evidence tasks:
- benchmark candidate local models and runtimes on the actual target hardware;
- compare quality on retrieval-grounded question answering, project summarization, conflict handling, and classification;
- measure memory, latency, throughput, power/thermal impact where relevant, and behavior under concurrent Engine workloads;
- test context-window and citation fidelity on realistic project corpora;
- evaluate prompt-injection resistance when retrieving hostile or malformed source content;
- establish a repeatable model/runtime update and regression-evaluation process;
- determine which background tasks can be automated safely and which must be proposed for review.

These investigations do not select a model or authorize new permissions by themselves.

## 9. Acceptance criteria for the first usable Librarian

- Answers are grounded in authorized Knowledge Engine results and expose source/version/locator for material claims.
- It distinguishes Extracted, Proposed, Verified, and Decided information.
- It shows freshness and conflicts and does not silently replace missing or stale sources.
- No cloud inference or Gateway access is needed for core Librarian workflows.
- It cannot access SQLite directly or bypass project/source permissions.
- It cannot promote its own interpretations or change original/authoritative material.
- Background tasks are bounded, idempotent, observable, cancellable, and recoverable.
- Engine search and deterministic retrieval remain available when model inference is unavailable.
- Target-hardware evaluation demonstrates acceptable response time and resource use for an agreed initial workload.
- Task-based usability testing shows the user can focus on project work rather than managing Switchboard internals.

## Future browser detail summaries

Owner request, 2026-12-18. Show an optional two-sentence local AI summary in the selected document's Details panel. Reuse a stored, permitted summary of the exact revision before considering inference. Make source evidence inspectable. Identify generated text as proposed and suppress it on changed authority or stale content. Hover and selection alone grant no read or inference rights. Keep details usable when the local runtime is unavailable. No model or retention policy is selected by this request.
