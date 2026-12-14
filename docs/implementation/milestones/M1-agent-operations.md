# M1 — Agent Operations foundations

**Depends on:** M0; G1 feasibility runs in parallel after M0  
**Goal:** project entry/context, authority, permission declarations, handoffs and local repository inspection.

## Scope
- Project record layout and manifest candidate/schema.
- Instruction hierarchy, start card, decisions, open questions, routes and handoffs.
- Entry/task/context resolution, capability reporting and handoff validation.
- Role/adapter separation and initial adapter contract types.
- Independent permission dimensions and authorization records.
- Local API client identity and session-scoped capability prototype.
- Repository Manager local inspection: repository identity, remotes, branch, tracking, status and dirty tree.
- Fetch-on-entry policy fields; actual remote fetch only through authorized Gateway route.
- Checkpoint/session records and context version stamps.

## Acceptance
- Project declares multiple repositories and non-Git asset roots with distinct authority.
- Entry pack identifies project, task, role, adapter, context versions and next step.
- Local Git state accurately reported offline.
- Fetch policy represented; network operations do not bypass Gateway.
- Handoff validator rejects missing fields.
- Two adapters can consume same abstract session pack fixture.
- Session-scoped API capability cannot read another project or invoke ungranted operations.
