# Conversation data lifecycle specification

**Status:** Proposed owner-review specification. No destructive lifecycle implementation until owner approval.

The cross-product retention/deletion rules are summarized in the [Data lifecycle and retention matrix](data-lifecycle-matrix.md). This document specializes the conversation portion.


## Contextual continuity requirements (ADR-0034)

Retained conversations/messages/attachments have persistent identity. Interpret authorized meaningful interactions incrementally into linked concepts, reasoning, decisions, methods and experiences through shared Engine/Librarian. Preserve exploratory/rejected/approved/superseded distinctions; no indiscriminate surveillance. Correction/deletion triggers dependent invalidation, removal or re-derivation as appropriate, preserving independent evidence and explicit decision provenance gaps. Capture defaults, deletion semantics, retention periods and backup expiry remain open under ADR-0021/0022; do not expose capture without required policy.

## 1. Data classes
- Conversation envelope: project/session/adapter identity, timestamps, capture policy and retention class.
- Message record: speaker, sequence, time, content parts, tool-call/result boundaries and provider metadata.
- Attachments: separately identified source artifacts with hashes/locators and access controls.
- Derived records: extracted claims, summaries, embeddings and relationships linked to exact message/attachment sources.
- Tombstone: minimal deletion event and stable source identity needed to preserve audit/provenance integrity.
- Backups: snapshots that may contain content until expiry according to declared backup retention.

## 2. Capture
Managed Switchboard sessions default to visible capture where adapter support permits. Capture status and gaps are explicit. If provider/runtime cannot expose a message or tool boundary, record unsupported/unavailable rather than fabricating it. Imported conversations require explicit user submission and provenance metadata.

## 3. Access
Conversation access is governed independently from project file access. Agents receive only task-relevant conversation context. A user may exclude a conversation from future recall while retaining it for a declared operational purpose, subject to explicit policy.

## 4. Deletion states
Requested -> ImpactPreview -> Approved -> ContentPurgedFromActiveStore -> DerivedDataInvalidated -> BackupExpiryPending -> Completed. Cancellation before purge leaves content unchanged. Failure after purge is reported with exact incomplete stages.

## 5. Impact preview
Before deletion show:
- Message/attachment count and storage scope.
- Claims/relationships whose only source is this conversation.
- Claims with other supporting sources and resulting evidence count.
- Decisions that cite it.
- Handoffs/summaries/Agent Director projections that include derived material.
- Indexes/embeddings to rebuild.
- Backup copies and earliest expiry date.
- Any legal/operational retention constraint.

## 6. Deletion effects
- Purge active content and attachment payloads from managed stores.
- Invalidate derivatives and remove them from normal recall.
- Keep a minimal tombstone with source ID, deletion time/actor and lifecycle result; do not retain deleted text in tombstone.
- Claims with other sources remain with provenance updated.
- Claims only sourced by deleted material become invalid/unavailable; user may explicitly preserve a separately authored unsupported note, clearly marked as unsupported and not evidence.
- Decisions remain as historical decisions with citation-deleted marker; flag for review when policy requires.
- Agent-generated summaries/handoffs derived from deleted content are invalidated or reviewed according to lineage.
- Purge derived indexes, caches and embeddings; record completion evidence.
- Backups age out on documented schedule; user is told deletion is not complete across backup media until expiry or explicit backup rewrite.

## 7. Export and retention
Retention classes and periods are project/user configurable subject to product safety/legal requirements. Export is explicit and includes manifest/provenance. No silent age-based deletion. Backup retention and active-store deletion are distinct controls.

## 8. Acceptance
Impact preview is complete; active content purge is verifiable; no deleted text remains in ordinary indexes; lineage effects are correct; backup expiry is disclosed; interrupted deletion resumes safely without resurrecting content.
