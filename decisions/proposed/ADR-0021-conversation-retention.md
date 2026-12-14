# ADR-0021: Govern Switchboard-native conversation capture and deletion

**Status:** Proposed — explicit owner approval required before M6  
**Related:** Conversation lifecycle and data lifecycle specifications.

## Context
Conversations are first-class sources because user statements, agent hypotheses, tool calls and handoffs can become project knowledge. Capturing them without visible control risks retaining sensitive or irrelevant material; deleting them without lineage handling leaves unsupported claims.

## Proposal
For Switchboard-managed sessions, capture conversation boundaries, speaker, timestamp, provider/adapter and tool call/result boundaries by default, with visible per-session pause/disable control and project retention policy. Imported external conversations require explicit capture.

Keep raw conversation content separate from extracted claims, interpretations and decisions. Each derived item points to exact message IDs. On deletion, show dependent knowledge and backups before confirmation. Remove raw content according to retention policy; invalidate unsupported claims/interpretations, remove deleted provenance from multi-source claims, preserve decisions but mark deleted citations and flag review, purge/rebuild indexes, and disclose backup expiry behavior.

## Alternatives
- No capture by default: stronger minimization but breaks source provenance and continuity.
- Capture silently and indefinitely: rejected due to privacy/retention risk.
- Delete source but retain all derived text: rejected because it leaves hidden copies and unsupported claims.

## Consequences
Capture controls, retention UI, deletion impact preview, backup lifecycle and provenance cleanup are required. Backups may retain deleted text until configured expiry; this must be visible before deletion.

## Decision request
Approve, modify or reject the proposed managed-session capture default and deletion semantics before M6 implementation.
