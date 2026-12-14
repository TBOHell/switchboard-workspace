# Project records and decision history

**Status:** Proposed record contract preserving structured project work.

## 1. Purpose
Project records provide the durable human-readable operating context around a project. They complement repositories, assets and Knowledge Engine records; they do not replace source files or Git history. Switchboard must preserve the established pattern of project instructions, a compact start/current-state card, decisions, open questions, routes and handoffs.

## 2. Record classes
- **Instructions:** governing project rules and operating procedures. May include AGENTS.md or equivalent entry files. Each declares scope and authority.
- **Start/current-state card:** concise snapshot of purpose, current state, active work, key decisions, open questions and links to authoritative sources. Includes a Built From stamp.
- **Decision record:** durable statement of a decision, rationale, alternatives, consequences, status, approver and supersession relationship.
- **Open question:** unresolved choice, owner, impact, options/evidence and milestone blocked.
- **Route:** task-type-specific read/work procedure listing required sources and expected output.
- **Handoff:** continuation snapshot containing work completed, exact source/repository state, evidence, risks and next action.
- **Checkpoint:** machine-readable operational snapshot for interrupted/recoverable sessions.

## 3. Authority and format
A project manifest declares authoritative paths and record formats. Human-readable Markdown is the initial preferred representation for instructions, cards, decisions, questions, routes and handoffs because it is inspectable in ordinary editors and Git. Machine-readable metadata may be frontmatter or sidecar only after a format is approved. Do not make a hidden SQLite copy the only durable form of a user-authored decision.

## 4. Start card and freshness
Start card is intentionally compact. It links to underlying records and identifies source revisions/commits in its Built From stamp. On entry, compare referenced source versions with current project state. Read a newer handoff only if it is later than the card's Built From snapshot or otherwise explicitly supersedes it. A handoff is a snapshot, not a higher-authority instruction or source of truth.

## 5. Decision history
Decisions have stable IDs and lifecycle: Proposed -> Accepted | Rejected | Deferred -> Superseded. A decision is never silently edited to reverse its meaning. Corrections create a new version or superseding decision with a link to the prior record. Accepted project decisions are distinct from architecture ADRs and from Knowledge Engine Verified claims.

## 6. Routes
Routes are named task workflows (implementation, decision, previous decision, resume, TODO, question, checkpoint, review). A route defines:
- Required role/capability.
- Minimum source records to load.
- Additional source discovery rules.
- Allowed operations and approvals.
- Required tests/evidence.
- Handoff/output template.
- Stop conditions.

Routes are data/instructions, not executable arbitrary shell scripts. Any executable helper is a separately permissioned Tool Chest tool.

## 7. Record writes
Agent-generated changes to instructions, cards, decisions, questions, routes and handoffs are staged. Acceptance uses expected-version checks and safe writes. Owner approval is required for changes to governing instructions, accepted decisions, permission rules and authority declarations.

## 8. Acceptance
Entry follows the manifest-defined instruction hierarchy; start card freshness is checked; only newer relevant handoffs are loaded; route-specific context is respected; decision history is preserved; staged record changes cannot overwrite newer versions.
