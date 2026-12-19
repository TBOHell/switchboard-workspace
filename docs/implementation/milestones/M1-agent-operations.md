# M1 — Agent Operations foundations

**Depends on:** M0; G1 feasibility runs in parallel after M0  
**Goal:** project entry/context, authority, permission declarations, handoffs and local repository inspection.


## Integrated V1 delivery

This is a component track in the [integrated V1 roadmap](../roadmap.md), not a serial milestone blocker. Preserve and verify existing M1 work; prioritize only shared project/authority/context, permission, lifecycle, safe execution and security required by integrated slices or already-approved obligations. Broader agent orchestration is not the V1 critical path. Historical evidence below remains intact.

## Scope
- Project record layout and manifest candidate/schema.
- Instruction hierarchy, start card, decisions, open questions, routes and handoffs.
- Entry/task/context resolution, capability reporting and handoff validation.
- Role/adapter separation and initial adapter contract types.
- Independent permission dimensions and authorization records.
- Local API client identity and session-scoped capability prototype.
- Repository Manager local inspection, fetch policy and task workspaces.
- Checkpoint/session records and context version stamps.

## Implementation slices
1. **M1.1 — Read-only Repository Inspector (implemented and CI-verified):** local Git identity, branch/HEAD, remote names, dirty/staged/unstaged/untracked/conflict state, changed paths, active Git operation and cached upstream relationship. No fetch, remote URL disclosure, ref mutation, worktree mutation or network.
2. **M1.2 — Project record loading and staging (initial implementation):** explicit-path, no-follow loading of declared small records; content-version/digest checks; immutable candidate staging with no authority apply. No directory scanning and no canonical manifest choice.
3. **M1.3 — Entry Pack and context resolver (domain prototype added):** project/task/role/adapter identity, route, instruction sequence, source versions, applicable decisions/questions, relevant handoffs, repository observations and explicit next step. Wire this to the M1.2 provider and validate source freshness.
4. **M1.4 — Permission resolver (initial implementation):** default-deny, exact session/project/resource/operation grants. Roles, adapters and requested capability levels confer no authority. A replaceable grant-store interface, process-local store and guarded execution seam are implemented; durable persistence, authenticated approvals and subsystem enforcement remain open.
5. **M1.5 — Agent adapter contract types (internal envelope implemented and hardened):** provider-neutral session identity, sequenced runtime events with terminal-state enforcement, bounded staged-output references, terminal results and Entry-Pack-bound checkpoint references. No transport, tool permission or process-launch behavior is selected.
6. **M1.6 — Task worktrees and repository operations (initial slice implemented and CI-verified):** separate, configuration-digest-bound worktree create/remove operations; task branch creation from an explicit base; clean-only removal without force or branch deletion. Durable registry, cross-process lock and sandbox mount enforcement remain open. Fetch remains disabled until the Gateway authorization path exists. Integrated CI passed in [run 49419674941](https://github.com/TBOHell/switchboard-workspace/actions/runs/49419674941).
7. **M1.7 — Handoff lifecycle and review (initial domain prototype implemented and CI-verified):** immutable digest-bound handoff publication, intended-recipient receipt, separate staged-artifact review and safe continuation through a new requested session. Durable persistence, reviewer authentication and authority-specific apply remain open. Integrated tests passed in [run 49421668851](https://github.com/TBOHell/switchboard-workspace/actions/runs/49421668851).

## Acceptance
- Project declares multiple repositories and non-Git asset roots with distinct authority.
- Entry Pack identifies project, task, role, adapter, source/context versions, route and next step.
- Local Git state is accurately reported offline; inspection does not mutate the index or working tree.
- Cached upstream comparison is labelled cached, never a fresh remote check.
- Any later fetch updates controlled remote-tracking refs only; local branches/worktrees remain untouched.
- Unsafe fetch refspecs are rejected.
- Ahead/behind/diverged status and commit summaries match local history at fetch timestamp; shallow-history limitations are disclosed.
- Dirty work is preserved; task write sessions use separate worktrees.
- Local commit, push and protected integration are separately authorized.
- Two different adapters can consume the same abstract session pack fixture.
- Session-scoped capability cannot read another project or invoke an ungranted operation.
- Handoff continuation creates a new session; interrupted sessions do not resume.

## Current status
M1.7 now has an initial provider-neutral lifecycle prototype: publication, recipient receipt/decline, new-session continuation and digest-bound staged artifact review. The store is in-memory only; durable persistence, identity authentication and apply handlers remain open. CI passed in [run 49421668851](https://github.com/TBOHell/switchboard-workspace/actions/runs/49421668851). Hosted offline isolation was skipped because the runner cannot create an unprivileged network namespace.
M1.1 passed GitHub Actions run [49391369542](https://github.com/TBOHell/switchboard-workspace/actions/runs/49391369542). M1.2 record loading/staging and M1.3 context-domain tests pass in the integrated Go suite. The manifest format, durable grant/task-worktree registries, adapter execution, Gateway fetch and staged apply remain unimplemented. M1.6 now includes initial configuration-bound task worktree create/remove operations; end-to-end sandbox mount enforcement remains open. M1.4 has a pure resolver, process-local grant-store prototype and guarded execution seam; durable approval storage, approver authentication and full subsystem enforcement remain open. M1.5 has hardened typed internal envelopes; wire transport and runtime hosting remain open. Integrated verification passed in [run 49404449830](https://github.com/TBOHell/switchboard-workspace/actions/runs/49404449830) after the M1.4 implementation and integration fixes. Hosted offline isolation remains untested because the runner cannot create an unprivileged network namespace. M1.6 integrated verification passed in [run 49419674941](https://github.com/TBOHell/switchboard-workspace/actions/runs/49419674941); the hosted offline-isolation step was skipped.
