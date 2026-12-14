# ADR-0022: Local-first backup and restore policy

**Status:** Proposed — owner decisions required  
**Related:** Backup/recovery and SQLite storage specifications.

## Context
Git remotes are not complete backups for mixed projects. Switchboard must preserve authoritative project records, non-Git originals, non-rebuildable proposals/Research Packages, database state and required configuration. Derived indexes can usually be rebuilt.

## Proposal
Use a local-first backup target under user-controlled storage, with optional additional encrypted copies only when explicitly configured. Define coverage by project data class, not by one blanket folder. Use SQLite-aware online backup; include Git repository state and non-Git/untracked/ignored assets as configured; include non-rebuildable knowledge and conversation records under their retention policy. Verify manifests/checksums and perform restore drills into a separate recovery area before replacing live data.

## Owner choices required
Backup destination(s), schedule, retention, encryption/key ownership, whether removable/offsite copies are enabled, recovery point objective, recovery time objective, and how backup exclusions are shown.

## Consequences
Backup consumes storage and requires restore UX. A Git push is not a backup. No cloud backup is enabled by default.

## Decision request
Approve the local-first default and select required coverage/retention objectives before destructive operations or M0 backup implementation.
