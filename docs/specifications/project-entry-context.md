# Project entry and context assembly protocol

**Status:** Proposed normative workflow preserving the existing Design Brain-style project process.


## Continuous contextual memory (ADR-0034)

Reuse Entry Packs, project records and handoffs for shared context assembly with authorized meaningful work across conversations, assets, decisions, agent/application events and methods. Select bounded relevant sources and exact version/locator; preserve rationale, alternatives, rejected/superseded material and provenance. Inferred preferences never become instructions or authority automatically. No separate memory silo or transcript reconstruction.

## Purpose
Entering a project must establish which project is active, what instructions govern it, what work is current, what the agent is allowed to do and which sources are necessary. Switchboard must not replace a structured project-aware workflow with generic agent chat or indiscriminate context loading.

## 1. Entry request
Entry identifies project ID, task or intent, role, adapter/runtime, requested capability level and whether this is a new task, continuation or review. Project identity is never guessed from a vague folder name.

## 2. Resolution order
1. Load system operating rules and current accepted policy.
2. Resolve project manifest and declared authority.
3. Read project entry instructions (for example AGENTS.md or equivalent).
4. Read project start/current-state card.
5. Compare the card's Built From/source stamp with current handoff/decision records.
6. Read only newer handoffs that supersede the card's snapshot.
7. Follow task-specific routes to identify required sources.
8. Load applicable accepted decisions and open questions.
9. Resolve repository/asset/knowledge freshness and permission context.
10. Produce a versioned Entry Pack and ask for clarification if project/task/authority is ambiguous.

The order of instruction sources and conflict precedence is explicit in the project manifest. A source's recency alone does not override higher authority. Record semantics and decision history are defined in [Project records](project-records.md).

## 3. Minimal context and routes
Start with the smallest authoritative context needed. Routes define what additional documents/files are required for a task type (implementation, decision, previous decision, resume, TODO, question, checkpoint, review). Do not read every project file on entry. Search/index results are discovery aids; before acting on consequential content, retrieve the exact source and verify version/locator.

## 4. Entry Pack
The immutable entry pack records project/task identity, role/adapter IDs and versions, capability level and resolved permissions, instruction files and source versions/digests, start card/current status version, handoffs and decisions loaded, route selected and required sources, repository states and fetch observations, relevant assets/knowledge results and freshness, sandbox profile/enforcement evidence, stop conditions/resource budgets/output contract, and unresolved ambiguities/omitted context categories.

The pack is a snapshot of what the agent was told, not a new source of truth.

## 5. Context changes during work
When a relevant source changes, mark dependent context stale. The agent must refresh or stop before relying on stale authority, especially for permissions, decisions, protected branches, source revisions and approvals. Routine unrelated project changes do not force a full context reload.

## 6. Handoff
Handoff includes objective, completed work, files/artifacts, repository start/end state, source versions, decisions considered, tests/evidence, permissions used, sandbox and adapter identity, unresolved questions, risks and one concrete next action. A structured handoff schema is provided as a draft; human-readable Markdown remains the preferred review surface.

## 7. Continuation
Continuation begins with a new entry pack. It reads the previous handoff/checkpoint and validates its referenced files, commits, decisions and source versions. A handoff is a snapshot, not authority. If the working tree or source state has changed, the agent reconciles rather than assuming prior instructions remain current.

## 8. Acceptance
Tests verify project ambiguity stops entry; higher-authority instructions win; stale handoff references are detected; route-specific context is loaded; unrelated files are not loaded; entry pack is reproducible; two adapters receive equivalent context; and continuation detects changed source state.


## Initial implementation boundary

The first Entry Pack builder is a pure domain function over a resolved, read-only ProjectSnapshot. It selects the declared instruction sequence, one task route and its required source IDs, task-applicable accepted decisions/open questions, current-state Built From stamps, task-related newer/superseding handoffs, and repository observations. It records stale source versions instead of silently refreshing them. Continuation names one handoff explicitly and starts a new session. The builder does not load file contents, persist records, choose a manifest format, resolve detailed permissions or create a sandbox.


## Initial record-provider boundary

The current file reader accepts explicit root registrations and explicit relative-path declarations. It returns raw bytes with a content SHA-256 version/digest and source locator metadata; it does not assign Git revision authority, parse the manifest or decide which records belong in a project. A staged candidate records the exact base version/digest and remains separate from the authoritative source. The Entry Pack builder consumes a resolved ProjectSnapshot and is not yet wired to this loader or a persistent registry.


## Record loading and staged candidates

The Entry Pack domain is separate from file loading. A future project provider may use `internal/projectrecords.LoadDeclared` to retrieve the exact sources named by the project context, then parse them into a ProjectSnapshot. The content hash describes the loaded bytes; Git commit/revision data remains separate. A staged candidate is not part of the Entry Pack's authoritative context until the appropriate review and apply process accepts it.


## Project context provider and authority version

The provider resolves an explicit list of source records into the ProjectSnapshot used by Entry Pack construction. It does not scan directories or discover paths. The SHA-256 digest always refers to the bytes loaded. The source provider may separately supply a Git/asset authority revision; that value is retained independently so Built From and stale-source checks can compare both.
