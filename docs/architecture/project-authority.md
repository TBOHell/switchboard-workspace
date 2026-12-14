# Project authority and storage model

**Status:** Adopted direction; manifest schema is a Phase A specification item.

## Principle
Authority is declared per project and information type. A project may combine Git repositories, referenced folders, Switchboard-managed assets, project records, Knowledge Engine derivatives and external read-only projections.

## Authority classes
| Information | Possible authority | Required declaration |
|---|---|---|
| Git-tracked source | Declared repository/branch policy | Repository, remotes, integration branch, protected branches |
| Non-Git asset | Referenced or Managed Library location | Asset owner, storage policy, location and backup rule |
| Live asset revision | Original file plus Asset Registry record | Save detection and conflict policy |
| Project instructions/decisions | Declared project records, often plain files | Authoritative path and change policy |
| Knowledge index/preview | Rebuildable Knowledge Engine store | Source revision and rebuild method |
| Proposal/Research Package | Preserved project/knowledge record | Retention and backup policy |
| Agent Director | Generated approved projection | Source revisions, allowlist and publication approval |
| Conversation | Source record under lifecycle policy | Capture, retention, access, deletion and backup rules |

## Project manifest
A project requires a machine-readable declaration of project identity, instructions, records, repositories, asset roots/modes, knowledge rules, roles/permissions, network policies, backups and publication eligibility.

Exact manifest filename, serialization and schema remain open until a dedicated schema review. Do not silently hard-code YAML, TOML or JSON as final. Maintain a human-readable companion record.

## Git-native projects
- A local clone is a working copy; repository policy declares configured remote(s) and integration target.
- Entry inspects local state first.
- If authorized, entry fetches remote refs and reports ahead/behind/diverged.
- Fetch updates Git metadata/remote-tracking refs only; it does not merge, rebase, push, reset, switch branches or overwrite files.
- Push, merge, rebase, reset, checkout and deletion are separate operations with separate permissions.
- Agent tasks use separate branches/worktrees where possible.
- Git is revision authority for tracked content; Asset Registry must not duplicate Git history.

## Non-Git assets
Asset Registry assigns one canonical ID per logical asset. Multiple projects reference that ID. Asset identity, revision and location are distinct.

- Referenced: track an existing path without relocation.
- Managed: store original under explicitly approved Switchboard storage policy.
- Live: monitor stable saves and register revisions; may layer on Referenced or Managed.

## Derived knowledge and freshness
Each derivative identifies source ID and version/fingerprint. When source changes, dependent derivatives are marked stale/superseded and refreshed under queue/resource policy. Recall must disclose stale state rather than presenting outdated content as current.

## Backups and remotes
A Git remote is a version-control endpoint, not a complete backup of a mixed project. Backups cover declared records and non-Git originals, proposals, databases as appropriate, and restoration configuration. Never assume Git push backs up ignored, untracked, external or non-Git data.
