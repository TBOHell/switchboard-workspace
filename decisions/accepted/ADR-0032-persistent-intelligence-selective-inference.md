# ADR-0032: Persistent Intelligence, Selective Inference

**Status:** Accepted owner direction, 2026-12-17. Supplements ADR-0030 and ADR-0031.

## Principle

Switchboard preserves intelligence in its accumulated knowledge structures, concepts, relationships and evidence. Conventional software performs operations wherever it can do so reliably. Model inference is used selectively to interpret information, discover meaning and resolve contextual questions.

The results of inference are preserved as reusable, traceable knowledge wherever appropriate. The intelligence accumulated by Switchboard remains independent of any particular AI model or inference runtime.

## Required capability, replaceable implementation

Model independence is not model optionality. A functioning local AI Librarian is required for full Switchboard operation. Temporary inference unavailability is a degraded state: existing authorized files, knowledge, deterministic search and recovery remain accessible, while inference-dependent work is visibly unavailable or deferred.

A compatible replacement model must be able to assume the Librarian role through a stable capability contract. No claim is made that every arbitrary model has adequate capabilities or quality. Validate replacements against grounded retrieval, classification, relationship proposals, security and resource tests. Preserve canonical assets, concepts, relationships, provenance, project history and decisions across model/runtime replacement. Model-specific derivatives such as embeddings may require regeneration; preserve prior evidence and attribution. No cloud fallback is required.

Use conventional software for reliable deterministic operations and selective inference for semantic work. Preserve reusable outputs with provenance. Detailed adapter contracts, escalation policies, scheduling and model acceptance thresholds remain open engineering work.

The approved Latitude 7420 CPU-first benchmark remains applicable. No requirement for continuous inference or permanent model residency is implied.
