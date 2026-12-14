# Repository Manager specification

**Status:** Adopted direction; command/API surface remains to be specified.

## Purpose
Manage Git-native project repositories using normal Git semantics while coordinating local work, remotes, branches/worktrees, agent tasks and authorized integration.

## Responsibilities
- Discover/register Git repositories associated with projects.
- Inspect repository identity, remotes, branches, upstream tracking, HEAD, working-tree cleanliness and operation state.
- Apply project-specific fetch-on-entry policy.
- Fetch remote refs when authorized and report ahead/behind/diverged status with timestamp.
- Create/manage isolated task branches/worktrees where permitted.
- Execute authorized local Git operations.
- Stage push/merge/rebase requests for review according to policy.
- Record actor, operation, target, result and evidence.

## Fetch-on-entry
1. Resolve project and repository policy.
2. Inspect local repository and working-tree state.
3. Check network permission and Gateway availability.
4. If authorized, fetch only controlled remote-tracking refspecs.
5. Recompute and report relationship to upstream with fetch time.
6. Provide a repository status snapshot to the agent.

Fetch may update Git metadata and remote-tracking references. It must not modify the working tree, local branch refs, merge, rebase, push, reset, discard changes or switch the user's branch. Unsafe custom fetch refspecs are rejected; remote-tracking pruning is not automatic.

If remote is unavailable, local work remains available and remote status is marked stale/unavailable with last successful fetch time. “Behind” is relative to the last successful fetch and is not a real-time guarantee.

## Operation policy
| Operation | Default |
|---|---|
| Inspect local state | Allowed by project/session policy |
| Fetch configured remote | Automatic on entry when project and network policy allow |
| Create task branch/worktree | Requires repository policy permission |
| Commit to task branch | Separate repository write permission |
| Push branch | Separate permission and approval where required |
| Merge/rebase integration branch | Explicitly authorized; protected branch gate applies |
| Force push/reset/history rewrite | Denied by default; owner-only exception |
| Delete branch/worktree | Check uncommitted work and apply cleanup policy |

## Multi-agent safety
Do not allow two managed agents to write to the same worktree concurrently. Prefer one task branch/worktree per session. Shared read-only access may be allowed. Check stale base commits and conflicts before integration.

## Credentials
Credentials are brokered by an approved host-side mechanism/Gateway. Never put reusable credentials in agent prompts or general sandbox mounts.

## Workflow detail
See [Repository Manager user and agent workflows](repository-manager-workflow.md) for concrete entry, task start, completion and direct human Git use.

## Acceptance
Correctly report clean/dirty/current/ahead/behind/diverged/detached/missing-upstream/offline states. Fetch must not change working files or local branch refs. Push/merge/rebase/reset require separate authorization. Concurrent tasks have isolated workspaces.


## Initial task-worktree implementation

Task worktree create and remove are distinct authorization operations. Each requires a grant bound to the exact registered repository and a configuration digest of the canonical absolute worktree path, branch name and full base commit ID. The Core owns the repository registration and approved workspace root. A worktree's commit/push/integration/branch-deletion permissions remain independent.

The initial local implementation creates a branch-backed worktree from the resolved full base commit, leaves the source worktree unchanged, disables Git hooks and configured smudge/process checkout filters, and refuses a conflicting/active source repository operation. Required checkout filters may cause creation to fail closed. Removal requires a separate exact grant, validates the linked worktree and base ancestry, refuses dirty/conflicted/active worktrees, never passes `--force`, and leaves the branch ref intact.

The current task-worktree descriptor must be retained by trusted Core task state. Durable task metadata, cross-process repository operation locking, persistent approvals and actual sandbox mount enforcement are not implemented by this initial package.
