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
- Repository Manager local inspection: repository identity, branch, upstream, remote names, status, changed paths and active Git operation.
- Fetch-on-entry policy fields; actual remote fetch only through authorized Gateway route and controlled remote-tracking refspec.
- Explicit behind/ahead/diverged/stale/unknown status with fetch timestamp.
- Summaries of local-only/remote-only commits, changed paths and likely integration hotspots where history permits.
- Local task branch/worktree creation and operation permission separation for commit/push/merge.
- Checkpoint/session records and context version stamps.

## Implementation slices
1. **M1.1 — Read-only Repository Inspector:** local Git identity, branch/HEAD, dirty/staged/unstaged/untracked/conflict state, changed paths, active operation and cached upstream relation. No fetch, ref mutation, worktree mutation or network.
2. **M1.2 — Project context records:** project instructions, start card, decisions, open questions, routes and handoff records. Canonical manifest serialization waits for ADR-0018.
3. **M1.3 — Entry Pack and context resolver:** resolve project/task/role/adapter, authority, current status, selected instructions, decisions, handoff and next step with version stamps.
4. **M1.4 — Permission resolver:** independent read/write/tool/network/Git operation capabilities, deny-by-default resolution and auditable authorization result.
5. **M1.5 — Agent adapter contract types:** provider-neutral session request, events, checkpoints, result and handoff types; no provider-specific authority.
6. **M1.6 — Task worktrees and repository operations:** task-specific worktree/branch creation and operation separation. Fetch remains disabled until the Gateway authorization path exists.
7. **M1.7 — Handoff validation:** required context, base/head, changed paths, test evidence, open questions and receiving-agent acknowledgement.

## Acceptance
- Project declares multiple repositories and non-Git asset roots with distinct authority.
- Entry pack identifies project, task, role, adapter, context versions and next step.
- Local Git state accurately reported offline and inspection does not mutate the index or working tree.
- Cached upstream comparison is clearly marked cached; it is never presented as a fresh remote check.
- Fetch changes remote-tracking refs only; local branch/worktree remains untouched.
- Unsafe fetch refspecs are rejected.
- Ahead/behind/diverged status and remote-only commit summary match Git history at fetch timestamp; shallow history limitations are disclosed.
- Dirty work is preserved; task write sessions use separate worktrees.
- Local commit, push and protected integration are separately authorized.
- Two adapters can consume same abstract session pack fixture.
- Session-scoped API capability cannot read another project or invoke ungranted operations.

## Current status
M1.1 is active. Its first implementation is a local-only Git Inspector. It deliberately does not implement fetch-on-entry; fetch remains Gateway-dependent and disabled until the authorization boundary is implemented.
