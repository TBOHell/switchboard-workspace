# M6 — Agent Runtime and Conversations

**Depends on:** M1, M3, M5 and tested Sandbox Manager; G3 before network-enabled managed cloud agents  
**Goal:** run agent-agnostic managed sessions and external-aware collaboration.

## Scope
Provider-independent adapter runtime; first adapters chosen by feasibility (Claude Code and one local model are candidates, not architecture requirements); default sandboxed managed sessions; initial roles Researcher/Developer/Designer/Analyst; Research Package workflow; Agent Director generation and curated versioned publication; external submission intake/review; visible configurable conversation capture; owner-approved lifecycle specification before deletion implementation; stop conditions, budgets, cancellation, staging, cleanup; multi-agent concurrency.

## Acceptance
- Two adapters run same role/task under equivalent policy.
- Managed agents cannot bypass sandbox, permissions or Knowledge API.
- Researcher preserves sources and cannot self-promote knowledge.
- Agent Director includes only approved content and source versions.
- External-aware agents are labelled unmanaged.
- Session handoff and exit cleanup are verified.
