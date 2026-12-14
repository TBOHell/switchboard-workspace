# Repository Manager operation contract

**Status:** Proposed API and state semantics for Phase A review.

## 1. Repository registration
A repository registration binds project ID, stable repository ID, canonical local path, Git common directory identity, remotes by name/URL, default fetch remote, default integration branch, branch protections, worktree policy, and credential/network policy. A repository may be associated with more than one project only through explicit shared registration.

Do not assume `origin`, `main`, a single remote or a clean working tree. Normalize paths and remote identities carefully; avoid logging embedded credentials in URLs. Reject or sanitize remote URLs containing embedded userinfo/tokens before persistence.

## 2. Entry inspection
Inspection is local and precedes network access. Capture Git version, HEAD and symbolic/detached state, branch/upstream, staged/unstaged/untracked/conflict state, active merge/rebase/cherry-pick/revert, remotes/fetch configuration, worktree/common-dir identity and last successful fetch. If inspection fails, do not fetch or mutate.

## 3. Fetch semantics
Fetch updates remote-tracking refs and associated Git metadata. It does not integrate commits or change the checked-out branch/worktree. Fetch policy is per repository and operation. Entry may fetch configured refs only when authorized and when network/Gateway is available.

Switchboard's default fetch must use a controlled refspec that writes only under the selected remote-tracking namespace. It must inspect configured fetch refspecs and reject any mapping into local branch or other protected namespaces. Do not rely blindly on user-defined wildcard refspecs. Do not prune remote-tracking refs on entry by default. Record FETCH_HEAD and remote-tracking updates as fetch metadata.

Never run implicit `pull`. A user-facing “update” action must name the actual operation (fetch, rebase, merge, etc.).

## 4. Status and divergence summary
Report separate dimensions:
- Local branch/worktree state: clean, dirty, conflicted, detached, operation-in-progress.
- Remote knowledge: current, ahead, behind, diverged, unknown, stale, unavailable.
- Relationship is computed against the configured upstream tracking ref at the last successful fetch time.
- If no upstream or remote ref exists, report Unknown/Not configured, not “up to date”.
- Ahead/behind counts are valid only for the recorded base and fetched ref.
- Uncommitted changes are not counted as commits ahead/behind.
- Where history permits, summarize local-only and remote-only commits, changed paths and diff statistics from the merge base.
- Report overlapping paths as potential integration hotspots, not guaranteed conflicts.
- Shallow/incomplete history, missing objects or unavailable merge base must be disclosed; do not fabricate counts or summaries.

## 5. Task workspaces
Prefer one branch/worktree per managed write session. Create task branch from a declared base commit. Record base commit and working-tree baseline. Never reuse a worktree concurrently for multiple writers. Read-only sessions may share filesystem reads only if no tool can mutate through that path.

Worktree creation is a write operation to repository metadata and filesystem; require repository permission. A worktree path must be inside an approved sandbox mount or explicit workspace grant.

## 6. Integration
Commit, push, merge, rebase, cherry-pick, reset, clean and branch deletion are distinct operations. Each operation declares exact repository, branch/ref, commit(s), paths, remote and expected preconditions. The result is staged for review where policy requires.

Protected-branch integration requires explicit owner approval. Approval binds to exact diff/base/target. If base/target changes, invalidate approval and rerun checks. Force push, hard reset and destructive clean are denied by default.

## 7. Concurrency and failure
Use per-repository operation locks for mutating Git operations, with read operations coordinated against operations that could invalidate their observations. Detect external Git processes and report lock/busy state; do not kill them. If operation times out, inspect repository state before retry. Never automatically roll back a partially completed Git operation without understanding its state.

## 8. Acceptance
Fixtures cover multiple remotes, non-origin upstream, non-main branch, detached HEAD, dirty/staged/untracked/conflicted state, no upstream, shallow clone, submodules, LFS pointers, active rebase/merge, external Git process, stale fetch, malicious fetch refspec and interrupted operation. Divergence summaries match Git's merge-base/log/diff results and disclose incomplete history.


## M1.6 task worktree authorization supplement

For managed write sessions, worktree create and remove are separate explicit operations. A grant binds to the exact registered repository and a digest over the canonical absolute worktree path, branch and full resolved base commit ID. The project and session are bound by the grant. Commit, push, merge, rebase and branch deletion are not implied.

The first Repository Manager implementation requires a Core-owned repository registration and an approved workspace root. The repository and workspace directories, plus the worktree parent, must be owned by the current user and not group/world-writable; symlink-resolved paths are rejected. Creation suppresses Git hooks and configured checkout smudge/process filters, and disables recursive submodule update. Any configured checkout smudge/process filter causes creation to fail before mutation; this conservative preflight avoids partial checkout state. Removal validates the exact registered worktree path/branch and base ancestry, refuses dirty/conflicted/active states and does not force or delete the branch.
