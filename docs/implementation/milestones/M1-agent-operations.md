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
- Fetch-on-entry policy fields; actual remote fetch only through authorized Gateway route and controlled remote-tracking refspec.
- Explicit behind/ahead/diverged/stale/unknown status with fetch timestamp.
- Summaries of local-only/remote-only commits, changed paths and likely integration hotspots where history permits.
- Local task branch/worktree creation and operation permission separation for commit/push/merge.
- Checkpoint/session records and context version stamps.

## Acceptance
- Project declares multiple repositories and non-Git asset roots with distinct authority.
- Entry pack identifies project, task, role, adapter, context versions and next step.
- Local Git state accurately reported offline.
- Fetch changes remote-tracking refs only; local branch/worktree remains untouched.
- Unsafe fetch refspecs are rejected.
- Ahead/behind/diverged status and remote-only commit summary match Git history at fetch timestamp; shallow history limitations are disclosed.
- Dirty work is preserved; task write sessions use separate worktrees.
- Local commit, push and protected integration are separately authorized.
- Two adapters can consume same abstract session pack fixture.
- Session-scoped API capability cannot read another project or invoke ungranted operations.
