# Conversation lifecycle and knowledge capture

**Status:** Capture direction adopted; final retention/deletion policy requires separate specification and owner approval before M6 implementation.


## Contextual continuity requirements (ADR-0034)

Retained conversations/messages/attachments have persistent identity. Interpret authorized meaningful interactions incrementally into linked concepts, reasoning, decisions, methods and experiences through shared Engine/Librarian. Preserve exploratory/rejected/approved/superseded distinctions; no indiscriminate surveillance. Correction/deletion triggers dependent invalidation, removal or re-derivation as appropriate, preserving independent evidence and explicit decision provenance gaps. Capture defaults, deletion semantics, retention periods and backup expiry remain open under ADR-0021/0022; do not expose capture without required policy.

## Capture
For Switchboard-managed sessions, capture is on by default, visible to user and configurable. Preserve message boundaries, speaker, timestamp, adapter/provider, session/task/project identity and order where available.

External conversations are explicitly submitted/imported; automatic capture is not assumed.

## Interpretation
Conversation is a source. Extracted claims link to exact messages. User statements, agent hypotheses, tool outputs and external quotes are distinguished. Agent interpretations are attributed and are not user decisions.

## Retention
Retention duration, export, backup, access and deletion policy remain open. Initial direction is visible configurable capture and deliberate user-controlled deletion; no silent age-based deletion.

## Deletion lifecycle baseline for review
- Remove conversation content while retaining a tombstone sufficient for provenance links.
- Claims sourced only from deleted conversation become invalid/hidden from ordinary recall, or remain only as explicitly unsupported if user chooses.
- Claims with independent sources remain; remove deleted source from provenance and update evidence counts.
- Agent interpretations based on it are removed unless explicitly retained as unsupported.
- User decisions citing it remain, with deleted-source marker and review flag if no other support exists.
- Derived indexes/embeddings are purged/rebuilt.
- Backups may retain deleted content until retention window expires; deletion UI discloses this.

This baseline is not final until a data-lifecycle spec is approved before implementation.

## Acceptance
Message-level attribution retained; capture state visible; import explicit; deletion impact previewed; backup consequences disclosed; derived knowledge follows approved lifecycle.
