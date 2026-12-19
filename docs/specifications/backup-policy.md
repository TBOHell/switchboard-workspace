# Backup policy and recovery classes

**Status:** Proposed policy framework; default retention and destination remain open.

The cross-product data-class ownership and deletion rules are in the [Data lifecycle and retention matrix](data-lifecycle-matrix.md). This document specializes backup/recovery behavior.

## 1. Recovery classes
- **Class A — Authoritative user work:** project records, original managed assets, Git repository data as configured. Highest protection; backup policy required before destructive operations.
- **Class B — Non-rebuildable operational knowledge:** proposals, Research Packages, reviews, decisions, approvals, conversation sources retained by policy, handoffs and audit records. Backup required according to declared retention.
- **Class C — Rebuildable derivatives:** FTS indexes, previews, extracted text and embeddings. Rebuild from source when possible; backup optional based on rebuild cost.
- **Class D — Ephemeral runtime:** caches, temporary sandbox layers and scratch. Not backed up unless explicitly promoted to staging.

## 2. Policy fields
For each project/data class declare backup enabled, source scope, destination, encryption requirement, cadence/trigger, retention count/time, verification schedule, restore point objective, restore time objective, exclusions and owner.

[ADR-0048](../../decisions/accepted/ADR-0048-external-recovery-media.md) selects an encrypted external SSD for disaster recovery with separate key custody. No specific drive is assumed. Removable drives, network storage and cloud targets require explicit configuration and appropriate encryption/network policy.

## 3. Precondition for destructive actions
Before deleting/replacing authoritative material, check whether the required recovery class has a current verified backup or a separately approved exception. Display exact coverage and last verified time. A Git remote does not satisfy backup coverage for non-Git material.

## 4. Restore modes
- Inspect only.
- Restore to isolated recovery area.
- Restore selected records/assets.
- Replace current authoritative data (highest approval gate).

Restore never overwrites current data by default. Conflict resolution is explicit.

## 5. Acceptance
Backup manifests disclose coverage/exclusions; restore-point/restore-time measurements are recorded; encrypted backups do not expose keys to agents; restore tests include mixed Git/non-Git projects and non-rebuildable knowledge.
