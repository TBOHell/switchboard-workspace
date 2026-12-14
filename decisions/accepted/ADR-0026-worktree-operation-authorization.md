# ADR-0026 — Configuration-bound task worktree operations

**Status:** Accepted  
**Date:** 2026-12-14

## Context

Managed write sessions need isolated Git workspaces without granting agents broad repository mutation authority. Worktree creation/removal changes repository metadata and filesystem state. A generic Git write permission would also blur the distinction between preparing a workspace, committing work, pushing, and integrating it.

## Decision

- Worktree creation and removal are distinct operations: `git.worktree.create` and `git.worktree.remove`.
- Each grant is scoped to one managed session, one project, one exact registered repository, one operation, and one exact worktree configuration digest.
- The configuration digest binds the canonical absolute worktree path, branch name, and full base commit ID.
- The repository identity is bound separately as the exact Git repository permission resource. Session and project are separately bound by the grant.
- Commit, push, merge, rebase and branch deletion remain distinct operations; worktree permission does not imply any of them.
- Worktree creation requires an explicit Core-owned repository registration and pre-approved workspace root. It must not modify the source worktree.
- Worktree removal requires a separate grant, refuses dirty/conflicted/active worktrees, never uses force, and does not delete the task branch.
- The task worktree descriptor is retained by trusted Core task state; agent-provided values alone are not authoritative.

## Consequences and limits

The initial implementation uses the replaceable permission authorizer and in-process Git operations. Grant persistence, task-worktree descriptor persistence, global repository locking across processes, audit storage and host sandbox enforcement remain separate work. Git hooks are disabled for worktree creation. Any repository with configured checkout smudge/process filters is rejected before worktree mutation; this conservative preflight avoids executing repository-configured filter programs and avoids leaving partial worktrees. Such repositories need a separately reviewed checkout workflow.
