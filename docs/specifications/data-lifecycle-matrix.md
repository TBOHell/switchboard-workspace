# Data lifecycle and retention matrix

**Status:** Proposed cross-cutting policy. Owner approval required for retention periods and deletion behavior before destructive implementation.


## Contextual continuity requirements (ADR-0034)

Retained conversations/messages/attachments have persistent identity. Interpret authorized meaningful interactions incrementally into linked concepts, reasoning, decisions, methods and experiences through shared Engine/Librarian. Preserve exploratory/rejected/approved/superseded distinctions; no indiscriminate surveillance. Correction/deletion triggers dependent invalidation, removal or re-derivation as appropriate, preserving independent evidence and explicit decision provenance gaps. Capture defaults, deletion semantics, retention periods and backup expiry remain open under ADR-0021/0022; do not expose capture without required policy.

## Principles
- Original work is never owned or silently replaced by the Knowledge Engine.
- Derived data is linked to exact source versions and is rebuildable where possible.
- Non-rebuildable records are backed up before retention/deletion operations.
- Deletion is a governed state transition with preview, approval where required, audit and recovery behavior.
- Backups and caches are not invisible exceptions; their retention/deletion behavior is disclosed.
- A missing source is not automatically deleted. Missing, inaccessible, offline, deleted and unknown are separate states.

## Lifecycle matrix

| Data class | Authority/owner | Rebuildable? | Change behavior | Deletion/retention behavior |
|---|---|---:|---|---|
| Original project files | Declared Git repo or user/Library location | No | Git commit or explicit asset revision | Never delete/move automatically; user action and backup policy apply |
| Git objects/refs | Git repository | No (remote may not contain all local work) | Normal Git commit/ref operations | Repository Manager follows Git operation/approval policy; no hidden cleanup |
| Asset Registry identity | Local Core | No | Stable ID; append revisions/locations | Tombstone or explicit retirement; preserve provenance/associations as policy requires |
| Asset revisions/locations | Declared source plus Registry | Metadata yes; original content no | New revision/location record | Historical metadata retained; original snapshots subject to owner retention policy |
| Source identity/version records | Knowledge Engine | Metadata no; source content may be external | New immutable source version; mark old derivatives stale | Keep identity/version metadata while referenced; mark source deleted/unavailable, do not erase citations silently |
| Extracted text/previews/thumbnails | Knowledge Engine | Usually yes | Rebuild when source/processor changes | Purge/rebuild under cache policy; source version and processor version retained |
| FTS/semantic indexes | Knowledge Engine | Yes | Reindex derived content | Rebuildable; may be purged without losing authoritative records |
| Extracted knowledge | Knowledge Engine | Usually yes if source remains | New extraction run supersedes prior derivative | Preserve extraction provenance; hide stale/unavailable results until refreshed |
| Proposed claims/interpretations/relationships | Knowledge Store | No | Append/revise with history | Preserve and back up; delete only under explicit lifecycle policy |
| Verified claims | Knowledge Store | No | New verification event/superseding state | Preserve verification method/evidence; source deletion flags support as unavailable/needs review |
| Decided records | Project authority/owner | No | Append new decision or superseding decision | Never silently delete; preserve decision history and mark missing citations |
| Research Packages | Project/Knowledge Store | No | Immutable submitted package; amendments create new version | Preserve under project retention; package evidence remains even if external source later unavailable |
| Conversations/messages | Conversation store under project policy | No | Append messages/events | Visible capture controls; deletion impact preview; derived records and backups handled by approved lifecycle |
| Agent session metadata | Local Core | No for audit; some state can be summarized | State/event append | Retain according to project/audit class; redact content/secrets |
| Agent/tool artifacts | Staging then accepted destination | No | Immutable artifact versions | Rejected/temporary artifacts expire by policy; accepted outputs become project assets/records |
| Tool/processor packages | Tool Chest registry | Reinstallable, not necessarily reproducible | Versioned install/update | Disable/revoke first; removal preserves outputs/provenance and audit |
| Credentials/secrets | Host secure store/Gateway broker | No | Rotate/revoke | Never store in ordinary project DB or agent context; backup/restore handled by external secret manager |
| Audit events | Local Core audit store | No | Append-only | Retention/rotation policy; tamper evidence and privacy controls; no secret payloads |
| Scratch/temp/cache | Session/tool sandbox | Usually | Ephemeral writes | Clean after artifact capture; retain on failure only for recovery and disclose |
| Backup sets/manifests | User-selected backup target | No | Immutable backup generations | Retain/expire by explicit schedule; deletion/expiry recorded and shown |

## Deletion workflow
1. Identify the exact data object and its authority.
2. Show direct and transitive dependencies: assets, source versions, claims, interpretations, decisions, conversations, submissions, indexes and backups.
3. Distinguish delete, retire, unlink, invalidate, purge-derived-data and mark-unavailable operations.
4. State which copies remain in backups and their expiry time.
5. Require the appropriate approval; high-impact/provenance-affecting deletion is owner-gated.
6. Execute reversible/tombstone phase first where possible.
7. Purge dependent caches/indexes and update provenance.
8. Verify remaining references and record audit evidence.
9. Preserve a recovery path until configured retention expires.

## Conversation deletion specifics
Use the conversation lifecycle specification: show dependent claims/interpretations/decisions; remove or invalidate single-source derived knowledge; preserve multi-source claims with reduced evidence; keep decisions but mark deleted citations and flag review; purge indexes/embeddings; disclose backup aging. This remains an owner decision in proposed ADR-0021.

## Backup interaction
Backup manifests declare coverage, exclusions and retention. Expiring a backup is a separate destructive operation with its own audit record. Restoring never overwrites live authoritative material without preview and approval.

## Open owner decisions
Retention periods by data class; backup coverage/destination/expiry; audit retention; conversation capture/deletion; accepted/rejected staging artifact retention; asset revision/binary snapshot retention; source tombstone lifetime; whether user-initiated hard purge is supported and under what approval.

## Acceptance
A deletion preview lists all dependent data and backup copies; a test deletion does not leave hidden active claims; decisions retain provenance gaps visibly; derived indexes can be rebuilt; backups expire only according to explicit policy; no original file is deleted by index/cache cleanup.
