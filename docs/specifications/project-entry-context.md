# Project entry and context assembly protocol

**Status:** Proposed normative workflow preserving the existing Design Brain-style project process.

## Purpose
Entering a project must establish which project is active, what instructions govern it, what work is current, what the agent is allowed to do and which sources are necessary. Switchboard must not replace a structured project-aware workflow with generic agent chat or indiscriminate context loading.

## 1. Entry request
Entry identifies:
- Project ID (never guessed from a vague folder name).
- Task or intent (may be clarified before execution).
- Role (Researcher, Developer, Designer, Analyst, etc.).
- Adapter/runtime.
- Requested capability level.
- Whether this is a new task, continuation or review.
- Human/agent actor identity.

## 2. Resolution order
1. Load system operating rules and current accepted policy.
2. Resolve project manifest and declared authority.
3. Read project entry instructions (for example AGENTS.md or equivalent).
4. Read project start/current-state card.
5. Compare the card's built-from/source stamp with current handoff/decision records.
6. Read only newer handoffs that supersede the card's snapshot.
7. Follow task-specific routes to identify required sources.
8. Load applicable accepted decisions and open questions.
9. Resolve repository/asset/knowledge freshness and permission context.
10. Produce a versioned Entry Pack and ask for clarification if project/task/authority is ambiguous.

The order of instruction sources and conflict precedence is explicit in the project manifest. A source's recency alone does not override higher authority.

## 3. Minimal context and routes
Start with the smallest authoritative context needed. Routes define what additional documents/files are required for a task type (implementation, decision, previous decision, resume, TODO, question, checkpoint, review). Do not read every project file on entry. Search/index results are discovery aids; before acting on consequential content, retrieve the exact source and verify version/locator.

## 4. Entry Pack
The immutable entry pack records:
- Project and task identity.
- Role and adapter IDs/versions.
- Capability level and resolved permissions.
- Instruction files and source versions/digests.
- Start card/current status version.
- Handoffs and decisions loaded.
- Route selected and required sources.
- Repository states and fetch observations.
- Relevant assets/knowledge results and freshness.
- Sandbox profile/enforcement evidence.
- Stop conditions, resource budgets and output contract.
- Unresolved ambiguities and omitted context categories.

The pack is a snapshot of what the agent was told, not a new source of truth.

## 5. Context changes during work
When a relevant source changes, mark dependent context stale. The agent must refresh or stop before relying on stale authority, especially for permissions, decisions, protected branches, source revisions and approvals. Routine unrelated project changes do not force a full context reload.

## 6. Handoff
Handoff includes objective, completed work, files/artifacts, repository start/end state, source versions, decisions considered, tests/evidence, permissions used, sandbox and adapter identity, unresolved questions, risks and one concrete next action. It updates the appropriate project record through Staging/Review when required.

## 7. Continuation
Continuation begins with a new entry pack. It reads the previous handoff/checkpoint and validates its referenced files, commits, decisions and source versions. A handoff is a snapshot, not authority. If the working tree or source state has changed, the agent reconciles rather than assuming prior instructions remain current.

## 8. Acceptance
Tests verify project ambiguity stops entry; higher-authority instructions win; stale handoff references are detected; route-specific context is loaded; unrelated files are not loaded; entry pack is reproducible; two adapters receive equivalent context; and continuation detects changed source state.
