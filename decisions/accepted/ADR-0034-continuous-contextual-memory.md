# ADR-0034: Continuous Contextual Memory

**Status:** Accepted owner direction, 2026-12-17. Foundational product principle. Supplements ADR-0030–0033. All Part 4 recommendations are accepted architectural direction; implementation schemas and algorithms remain open.

## Foundational principle

Switchboard treats conversations, decisions, reasoning, experiences and working methods as interconnected sources of knowledge.

The Local AI Librarian progressively extracts, organizes and connects meaningful information from these interactions, while the Knowledge Engine preserves its context, provenance, evolution and relationships.

Knowledge and working continuity persist independently of individual conversations, agents and AI models. Previous reasoning and experience remain discoverable and applicable to future work.

The user should not be responsible for manually reconstructing context that Switchboard has already encountered.

## Supporting permanent principles

1. **Conversations as first-class knowledge assets.** Every retained conversation has persistent identity. Preserve original messages and attachments under retention policy, with independently searchable derived knowledge linked to exact source messages.
2. **Multi-dimensional conversation understanding.** Preserve original material, participants and roles, project/task/asset context, concepts, reasoning, decisions, exploratory ideas, temporal evolution and experiential lessons as overlapping dimensions of the common knowledge structure, not an isolated memory silo.
3. **Integrated episodic, semantic and procedural memory.** Preserve what happened, what is understood and how work is performed. Inferred working methods never automatically confer authority, instructions or permissions.
4. **Continuity independent of conversations.** Assemble relevant authorized context for new sessions from conversations, files, agent activity, handoffs, decisions and current project status. Reuse Entry Packs and handoff foundations; do not require reopening old chats or loading entire transcripts.
5. **Preserve reasoning alongside decisions.** Retain alternatives, trade-offs, evidence, constraints, approval dates, related decisions and reconsideration conditions where available. Discover when changed circumstances justify reconsideration; do not silently override approved decisions.
6. **Progressive conversation enrichment.** Automatically process authorized interactions incrementally and in the background. Identify concepts, alternatives, decisions, supersession, asset references, outcomes and lessons. Prioritize consequential events; no requirement for inference on every message. Follow resource-aware stewardship.
7. **Cross-conversation and cross-project knowledge discovery.** Connect relevant ideas, assets and problems across authorized contexts. Preserve evidence and proposed status for inferred relationships; use the Engine and Librarian together.
8. **Evidence, authority and correction.** Preserve provenance and original source references. Distinguish exploratory, rejected, approved and superseded ideas. Track freshness and access boundaries. Inferred preferences require appropriate confirmation before becoming authoritative. Corrections and deletion must trigger review and appropriate invalidation, removal or re-derivation of dependent knowledge, respecting independent evidence and retention obligations. Prevent self-reinforcing summary errors.
9. **System-wide continuity.** Authorized meaningful interactions with users, agents, projects and application integrations contribute to shared knowledge; continuity is not confined to Librarian chat.
10. **Meaningful work, not indiscriminate surveillance.** Switchboard should remember meaningful work, not indiscriminately monitor the person doing it. No blanket keystroke recording or indiscriminate application capture. Respect explicit permissions, project scope, retention and user control.

## Delivery and acceptance

Implement conversation identity, source-linked extraction and project continuity in early integrated Engine/Librarian cycles. Test new-session recovery, decision/rejection distinction, supersession, provenance, scope isolation, correction/deletion propagation, and resource-bounded incremental processing. Preserve model independence and local operability. Detailed event contracts, retention semantics, extraction schemas, context budgets and acceptance thresholds remain engineering work. This decision does not establish implementation completion.
