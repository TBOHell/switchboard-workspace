# M6 — Agent runtime and conversations

**Depends on:** M1, M3, M5 and tested Sandbox Manager; G3 before network-enabled managed cloud agents  
**Goal:** run agent-agnostic managed sessions and external-aware collaboration.

## Scope
- Finalize provider-independent adapter protocol and capability manifest.
- Implement adapter host and validated session state machine.
- Default sandboxed managed sessions with session-scoped Core API broker.
- Initial roles Researcher/Developer/Designer/Analyst; roles remain provider-independent.
- Agent adapters selected by conformance and feasibility; Claude Code and one local model are candidates, not architecture requirements.
- Research Package production, validation and Knowledge Engine intake.
- Agent Director generation, curated versioned publication and return submission.
- Visible configurable conversation capture and owner-approved lifecycle.
- Stop conditions, budgets, cancellation, staging, cleanup and interrupted-session recovery.
- Multi-agent delegation with permission ceilings, separate workspaces, bounded budgets and structured handoffs.
- Provider conformance tests across at least two materially different adapters.

## Acceptance
- Two adapters run same role/task under equivalent policy and Entry Pack.
- Managed agents cannot bypass sandbox, permissions or Knowledge API.
- Researcher preserves sources and cannot self-promote knowledge.
- Agent Director includes only approved content and source versions.
- External-aware agents are labelled unmanaged.
- Session handoff and exit cleanup are verified.
- Interrupted sessions do not auto-resume or repeat side effects.
- Child agents cannot exceed parent permissions or share a mutable worktree.
- Conversation lifecycle and deletion drills pass approved policy.
