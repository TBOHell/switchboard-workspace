# Switchboard CLI command surface — proposed 0.1

**Status:** Proposed user-facing command map; exact flags and output formatting remain open. CLI and desktop clients call the same Local Core operations.

## 1. Entry and session
- **sb enter <project-id>:** resolve project instructions, current-state card, newer handoff and task routes; inspect local repositories; perform fetch-on-entry only under policy.
- **sb enter <project-id> --task <description>:** create a managed session request with project/task context.
- **sb status:** show Core health, current project/session and blocked operations.
- **sb session list|inspect|cancel|handoff:** inspect or control sessions. A continuation starts a new session from a handoff; it does not resurrect an old sandbox.
- **sb handoff:** write a staged handoff for the current session, then capture/exit according to policy.

- **sb target add <project> <target> <folder>** / **sb target list:** register a plain folder as an agent target through Core, or list targets and their state (built 2026-12-16).
- **sb run <project> <target> --profile <name> -- <command> [args...]:** run one command in the sandbox against a registered target. Typing it is the owner's approval for that run only. Output streams live; a summary shows the run ID, sandbox enforcement level, any disk-limit stop and where changes are kept for review (never applied). Exit code: the command's own, 128+signal if a signal ended it, 1 if Core refused or the run failed to start, 2 for usage errors, 130 if interrupted (Core stops the run and keeps its record). The program must be a full path (built 2026-12-16).
- **sb review <run-id>:** list a run's kept changes (added, modified, deleted, with sizes), say whether the target's originals changed since the run started, and print a short digest of exactly these changes with the matching apply command. A run already applied shows the recorded outcome instead. Exit 1 if Core refuses (built 2026-12-16).
- **sb apply <run-id> <digest>:** typing it is the owner's approval of exactly the changes `sb review` showed under that digest. Core refuses if the changes or the originals changed since, or if the target is a Git working copy (not supported yet). Prints how many changes were written and where the evidence is (step log and copies of replaced files). Repeating it shows the recorded result and writes nothing. Exit 0 when applied, 1 otherwise, 2 for usage errors (built 2026-12-16).

## 2. Project
- **sb project list|inspect|validate:** list projects, inspect authority and validate manifest/records.
- **sb project create:** create registry identity and candidate manifest; owner confirms source authority and path references.
- **sb project reconcile:** refresh runtime observations without rewriting declarations.

## 3. Repository Manager
- **sb repo list|inspect|status:** inspect repositories and local working-copy state.
- **sb repo fetch <repo-id>:** fetch only allowed remote-tracking refs; never integrates.
- **sb repo compare <repo-id>:** compare local branch with last-fetched upstream, including local-only/remote-only commit summaries and changed paths where history permits.
- **sb repo worktree create <repo-id> --task <task-id>:** create an isolated task worktree from an explicit base.
- **sb repo commit:** create a local commit when granted.
- **sb repo push:** push an exact branch/remote after separate authorization.
- **sb repo submit:** stage a branch/patch for review.
- **sb repo integrate:** request an approved merge/rebase/cherry-pick; never a synonym for fetch.

The legacy shorthand **sb enter** and **sb handoff** remain first-class entry points.

## 4. Library and Knowledge Engine
- **sb asset scan|inspect|reconcile|open:** inspect catalogued assets and locations.
- **sb knowledge search|recall|inspect|propose|verify|decide:** use Knowledge API; Verify/Decide are separately authorized.
- **sb research start|submit|inspect:** run Researcher role and handle Research Packages.

## 5. Tool Chest and Gateway
- **sb tool list|inspect|install|approve|update|disable|remove:** lifecycle operations. Install never grants permissions automatically.
- **sb permission inspect|request|revoke:** view effective permissions and request/revoke scoped grants.
- **sb gateway status|activity|test:** inspect local Gateway state and policy; no broad network enable command.
- **sb backup plan|create|inspect|verify|restore:** backup operations; restore previews before applying.

## 6. Safety semantics
- Read-only inspection does not imply write permission.
- Fetch, pull/integration, push, reset, delete and publication are separate operations.
- Destructive/protected actions display exact targets and diffs and require bound approval.
- Commands return stable operation IDs and structured statuses; they do not infer success from process exit alone.
- CLI syntax remains a presentation layer; authorization and state transitions live in Core.

## 7. Acceptance
Every command maps to one documented Core operation; aliases do not broaden permission; offline commands work without Gateway; fetch never integrates; integrate never pushes without separate permission; outputs disclose stale/unknown state and enforcement limitations.
