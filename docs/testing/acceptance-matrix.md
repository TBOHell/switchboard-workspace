# Acceptance matrix by milestone

| Capability | Starts | Required evidence |
|---|---|---|
| Safe writes/golden tests | M0 | Interrupted write is old or new complete record |
| Operation journal/idempotency | M0 | Duplicate key returns same result; altered request conflicts |
| Backup/restore baseline | M0 | Restore mixed project record set and compare manifest |
| Project authority | M0/M1 | Mixed project resolves authority by information type |
| Offline operation | M0 onward | Core suite passes with network disconnected |
| Project entry/context | M1 | Entry pack reproducible with pinned source versions |
| Adapter contract | M1/M6 | Two adapters receive equivalent policy/context |
| Local Git inspection | M1 | Clean/dirty/ahead/behind/diverged/detached/offline states |
| Fetch-on-entry | M1/G3 | Fetch updates refs only; no worktree integration or local-branch ref update; behind status timestamped; remote-only commits and changed paths summarized where history permits |
| Git concurrency | M1/M6 | Separate worktrees; external operation lock detected |
| Asset identity | M2 | Copy/move/replace/revert/missing/ambiguous drills |
| Shared asset association | M2 | One canonical asset referenced by multiple projects |
| Asset capture | M2/M4 | Mid-read mutation rejected; stable revision idempotent; package membership and required-member consistency checked |
| Knowledge provenance | M3 | Recall identifies exact source/version/locator |
| Processor isolation | M3/G1 | Hostile parser input contained; no source writes/network |
| FTS5/rebuild | M3 | Repeatable source-linked search and rebuild results |
| SQLite durability/performance | M3 | Driver comparison, crash recovery, concurrency and restore |
| Knowledge state transitions | M3 | No self-promotion; Verified/Decided require evidence/authority |
| Research Package | M3/M6 | Schema, source locator, conflict and origin-deduplication tests |
| Live stable save | M4 | Rapid-save, temp-rename, multi-file and sleep/wake drills |
| Tool package trust | M5 | Digest/signature, dependency, permission-diff and rollback tests |
| Tool contract/permissions | M5 | Declared capabilities and enforcement match tests |
| Native app isolation | G1/M5 | Per-app filesystem/network behavior and compatibility matrix |
| Sandbox isolation | G1/M6 | Path/process/network/credential/resource tests |
| Gateway service | G2 | Destination policy, activity and credential mediation |
| Bypass prevention | G1/G3 | DNS/raw socket/alternate route/LAN/redirect/failure drills |
| Managed agent lifecycle | M6 | Legal transitions, stop, cleanup and handoff |
| Interrupted agent recovery | M6 | No blind restart; partial effects inspected |
| Researcher role | M3/M6 | Package evidence, data-egress record and review state |
| Agent Director | M6/G2/G3 | Allowlist, exclusion, version, freshness, publication approval and Gateway-only remote publication |
| Staging and Review | M5/M6 | Changed artifact invalidates approval; stale base blocks apply |
| Data lifecycle | Cycle 4 / M6 | Conversation impact preview, purge and backup expiry drills; single/multi-source claims; decision citation; interrupted deletion |
| Multi-agent delegation | M6 | Child cannot exceed parent grants; separate workspaces; cancellation/recovery |
| Profile consistency | Early M7 onward | Shared core behavior in Application/Workspace/Headless |
| Status comprehension | Early M7 onward | Users distinguish authority, freshness, state, permission and enforcement |
| Upgrade/migration | When persistence exists | Upgrade/restore preserves authority and provenance |

A missing test means Blocked or Not tested, not passed. Each result includes the exact spec/code commit and environment.

## M0 evidence snapshot

The following records implementation-level evidence from `impl/m0-foundations`; it does not waive target-machine or security gates.

| M0 capability | Current evidence | Remaining gate |
|---|---|---|
| Safe writes | Race-enabled tests and injected failures before/after rename; old-or-new complete record behavior verified | Target filesystem crash/power-loss and directory-sync drill |
| Operation journal | Idempotency, altered-digest conflict, eight-process duplicate-request test, incomplete-tail rejection and corrupt-record fail-closed tests | Sustained multi-process stress and explicit repair/recovery policy |
| Core lifecycle/IPC | Same-UID health round-trip, socket permissions, separate-process lock, protocol/oversize rejection, graceful shutdown and forced-exit stale-socket recovery | Target-host adversarial IPC and process-race review |
| Backup/restore | Versioned manifest, SHA-256 verification, multi-file nested restore, traversal/symlink/special-file rejection, failed-restore cleanup and no-overwrite behavior | Restore drill on target storage; database online backup not implemented |
| Project authority | Test-only mixed-authority fixture distinguishes Git, referenced asset, project record and derived index | Canonical Project Manifest format remains an owner decision |
| Offline operation | Full verifier passed locally inside an unprivileged Linux user+network namespace with Go module fetching disabled; hosted CI skipped because namespaces are unavailable | Repeat on the target machine; evidence covers the current verifier process tree only |


## Integrated V1 release gates

All gates below are **required evidence, not passed**. Retain exact code/model/runtime/configuration, corpus, environment, expected and actual results, limitations and owner usability feedback. Each cycle passes applicable safety gates before an installable preview.

| Gate | Cycle | Demonstration |
|---|---|---|
| Acquisition | 1 | Explicit managed intake from mounted/folder source, interrupted transfer recovery, no unapproved source deletion, immediate stable asset ID, find/open in GUI without physical folder sorting; Git references retain Git authority. |
| Grounded understanding | 2 | Local model classifies and proposes persistent concepts/relations, with exact authorized source/version/locator; canonical aliases deduplicate; search using multiple overlapping views and deterministic reuse without repeated inference; fabricated/unauthorized evidence rejected. |
| Stewardship | 3 | Supported edit/save produces stable revision; dependent knowledge stale then refreshed; bounded jobs cancel/restart/idempotently recover and record failures. |
| Cross-pollination | 3 | A previously unknown useful association across authorized projects is discovered, explained with evidence and deduplicated; use strengthens relevance only; rejection/correction reduces false associations without conflating authority. |
| Continuity | 4 | New session recovers meaningful project history, reasoning, rejected alternatives and accepted decisions from shared records; correction/deletion propagates under approved policy; another project's restricted context is not exposed. |
| Model replacement | 2 / 5 | Compatible replacement passes role/quality/resource/security regression; assets, concepts, relationships, provenance and project history unchanged; model-specific rebuildable derivatives may regenerate. Model missing/failure visibly degrades inference but existing authorized access/recovery work; no cloud fallback. |
| Ordinary real work | Each / 5 | Owner completes an actual Switchboard-development working session using projects, assets, Librarian and knowledge views; no routine storage/database/queue/model administration; progressive source/status/control disclosure available. |
| Safety, offline and recovery | 0 onward / 5 | Target Linux Latitude 7420 (i7 SKU unconfirmed, 16 GB RAM, 256 GB SSD, integrated graphics) with realistic app workloads: measured CPU-first quality/resource/foreground responsiveness; disconnected operation; capability-specific authorization/enforcement; restore, crash, migration, update/rollback and independent known-good recovery. No live experimental writes. |

V1 owner release approval requires all gates complete, not merely a prototype or isolated passing test. Real-world metric thresholds remain evidence-dependent.
