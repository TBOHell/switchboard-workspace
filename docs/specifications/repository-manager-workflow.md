# Repository Manager user and agent workflows

**Status:** Proposed operational workflow preserving normal Git use.

## 1. Working-copy model
A Git clone is a normal working copy with its own branches, index, worktree and remote-tracking refs. Switchboard does not replace Git or reinterpret a clone as a disposable cache. The project manifest declares which clone is registered for a project and which remotes/branches are relevant.

The clone is the local working copy. The remote remains a collaboration/version-control endpoint. Neither relationship authorizes automatic integration.

## 2. Project entry
1. Inspect local repository state first.
2. Report branch, HEAD commit, dirty/staged/untracked/conflicted state, active Git operation and configured upstream.
3. If fetch-on-entry is enabled and permitted, fetch controlled remote-tracking refs through Gateway.
4. Compare local branch with its tracking ref at the fetched timestamp.
5. Report ahead/behind/diverged, merge base and last successful fetch time.
6. When history is available, summarize local-only and remote-only commits: subject, author, commit date and changed paths/statistics. Highlight overlapping changed paths and likely integration concerns without claiming a merge result.
7. If offline or fetch denied, retain last-known remote state but mark it stale/unknown.
8. Do not pull, merge, rebase, reset, checkout or modify user worktree as part of entry.

“Behind by N” means local branch is N commits behind the fetched tracking ref at the recorded fetch time. It does not guarantee the remote has not changed since then. Shallow/incomplete history may make counts or merge-base analysis incomplete; report that limitation.

## 3. Agent task start
- If task is read-only, provide bounded repository status and approved read access.
- If task writes code, create a task-specific branch/worktree from an explicit base commit, normally the current local HEAD unless the owner selects another base.
- If local branch is behind, surface that fact, show remote-only commit summary and explain that the task will be based on local HEAD unless owner selects another base.
- If worktree is dirty or another operation is active, preserve it and use a separate worktree or ask for resolution.
- Record base commit and initial status in Entry Pack.

## 4. During work
Agent edits only its assigned task worktree. Repository Manager tracks changes and operations. The agent may create local commits when granted. Local commit does not imply push permission. Push permission does not imply merge permission. A merge approval is bound to exact base, target, commit/diff and checks.

## 5. Completion
1. Inspect final diff and repository state.
2. Run required tests and record results.
3. Create handoff with base/head, changed paths, commit IDs, tests and remaining questions.
4. Submit changes for review.
5. If authorized, push the task branch; otherwise leave it local.
6. Integrate only through an approved merge/rebase/cherry-pick operation.
7. Fetch/reconcile afterward and report the resulting local/remote state.

## 6. User's direct Git use
The user may continue using ordinary Git tools outside Switchboard. Switchboard detects external changes on next inspection/reconciliation. It does not kill external Git processes or silently undo their work. If a human/agent changes the same repository concurrently, Repository Manager blocks conflicting operations and asks for reconciliation.

## 7. Acceptance
A local branch remains untouched by fetch-on-entry; behind state is correctly timestamped; local-only and remote-only commit summaries are accurate when history permits; shallow history limitations are disclosed; offline state is disclosed; dirty work is preserved; task worktree is isolated; local commit/push/merge permissions are independent; external Git operations are detected safely.


## Task worktree authorization

Starting a write task requires an exact configuration-bound `git.worktree.create` grant for the registered repository. The approval digest binds canonical worktree path, branch and resolved full base commit. Removing the workspace requires a separate `git.worktree.remove` grant with the same configuration digest. The Repository Manager refuses dirty/conflicted worktree removal, does not force removal, and never deletes the branch as part of worktree removal.
