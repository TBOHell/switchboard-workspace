# Acceptance matrix by milestone

| Capability | Starts | Required evidence |
|---|---|---|
| Safe writes/golden tests | M0 | Interrupted writes are old or new complete record |
| Backup/restore baseline | M0 | Restore project record set and compare |
| Project authority | M0/M1 | Mixed project resolves source authority by type |
| Offline operation | M0 onward | Core works with networking disconnected |
| Adapter contract | M1/M6 | Two adapters receive equivalent policy/context |
| Local Git inspection | M1 | Clean/dirty/ahead/behind/diverged/detached/offline states |
| Fetch-on-entry | M1/G3 | Fetch updates refs only; no worktree integration |
| Asset identity | M2 | Copy/move/replace/revert/missing/ambiguous drills |
| Shared asset association | M2 | One canonical asset referenced by multiple projects |
| Knowledge provenance | M3 | Recall identifies exact source/version/locator |
| FTS5/rebuild | M3 | Repeatable search and rebuild results |
| SQLite durability/performance | M3 | Driver comparison, recovery, concurrency and restore |
| Live stable save | M4 | Rapid-save/app-specific stability drills |
| Tool contract/permissions | M5 | Declared capabilities and enforcement match |
| Native app isolation | G1/M5 | Per-app filesystem/network behavior and compatibility |
| Sandbox isolation | G1/M6 | Path/process/network/credential/resource tests |
| Gateway service | G2 | Destination policy, activity and credential mediation |
| Bypass prevention | G1/G3 | DNS/raw socket/alternate route/LAN/failure drills |
| Managed agent lifecycle | M6 | Lifecycle, stop, cleanup and handoff |
| Researcher role | M3/M6 | Research Package source evidence and review state |
| Agent Director | M6 | Allowlist, exclusion, version, freshness, publication approval |
| Data lifecycle | M6 | Conversation/source deletion drills |
| Multi-agent concurrency | M6 | No shared-work corruption or policy bypass |
| Profile consistency | M7 | Shared core behavior in Application/Workspace/Headless |
| Upgrade/migration | When persistence exists | Upgrade/rollback preserves authority |

A missing test means blocked/not yet testable, not passed.
