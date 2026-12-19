# M6 — Agent runtime and conversations

**Depends on:** M1, M3, M5 and tested Sandbox Manager; G2/G3 before remote Agent Director publication or network-enabled managed cloud adapters  
**Goal:** expand agent-agnostic managed sessions and external-aware collaboration around the established Knowledge Engine and Local AI Librarian. This milestone is supporting capability, not a prerequisite for the first Librarian.


## Integrated V1 delivery

This is a component track in the [integrated V1 roadmap](../roadmap.md), not a serial milestone blocker. Cycle 4 implements minimum authorized conversation/message identity, reasoning, meaningful capture, correction/deletion lineage and project continuity using existing Entry Packs/handoffs/shared context. Broader agent teams, adapter and Director/Researcher expansion are later unless necessary for V1. Librarian permanent role is distinct from task agents.

## Scope
- Finalize provider-independent adapter protocol and capability manifest.
- Implement adapter host and validated session state machine.
- Every managed session receives a local session-scoped enforcement boundary. Local model/runtime and tools execute inside; remote inference executes outside local OS isolation and is labelled accurately.
- Initial roles Researcher/Developer/Designer/Analyst; roles remain provider-independent.
- Agent adapters selected by conformance and feasibility; Claude Code and one local model are candidates, not architecture requirements.
- Research Package production, validation and Knowledge Engine intake.
- Agent Director generation and local export; remote publication only through Gateway after G2/G3 and destination approval.
- Visible configurable conversation capture and owner-approved lifecycle.
- Stop conditions, budgets, cancellation, staging, cleanup and interrupted-session recovery.
- Multi-agent delegation with permission ceilings, separate workspaces, bounded budgets and structured handoffs.
- Provider conformance tests across at least two materially different adapters.

## Acceptance
- Two adapters run same role/task under equivalent policy and Entry Pack.
- Managed local components cannot bypass sandbox, permissions or Knowledge API.
- Remote inference is never labelled locally sandboxed; local connector/egress controls are evidenced.
- Researcher preserves sources and cannot self-promote knowledge.
- Agent Director includes only approved content and source versions.
- Local projection generation/export works offline; remote publication uses Gateway and explicit destination approval.
- External-aware agents are labelled unmanaged.
- Session handoff and exit cleanup are verified.
- Interrupted sessions do not auto-resume or repeat side effects.
- Child agents cannot exceed parent permissions or share a mutable worktree.
- Conversation lifecycle and deletion drills pass approved policy.
