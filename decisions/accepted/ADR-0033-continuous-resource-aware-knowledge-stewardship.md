# ADR-0033: Continuous, Resource-Aware Knowledge Stewardship

**Status:** Accepted owner direction, 2026-12-17. Foundational product principle, supplementing ADR-0030–0032.

## Principle

The Local AI Librarian and Knowledge Engine continuously maintain, enrich and connect Switchboard's accumulated knowledge through background processing and ordinary interactions with the environment.

Knowledge work is progressive, prioritized, interruptible and responsive to available computational resources. Foreground user activity takes precedence over nonessential background processing.

The system actively discovers meaningful connections while minimizing administrative demands on the user. Knowledge enrichment is an ongoing responsibility, not a one-time ingestion process.

## Foundational responsibilities

Maintenance and autonomous exploration are both required capabilities, not optional extensions. Maintenance keeps knowledge current, dependable and traceable. Exploration discovers candidate connections, cross-project applications, gaps and conflicting or incomplete classifications using existing scaffolding and selective local inference. Maintenance takes operational priority over discretionary exploration under resource contention; this does not diminish exploration's product importance.

Capture authorized meaningful events from imports, revisions, user interactions, projects, applications and agents. Schedule progressive acquisition, understanding, maintenance, consolidation, discovery and learning. Usage is evidence of relevance, not factual verification. Respect project access, retention, provenance and review boundaries. Exploration outputs are proposed, evidence-linked and deduplicated; no self-promotion to Verified or Decided.

## Resource and interaction requirements

Use bounded, prioritized, interruptible, recoverable work; yield to foreground activity. Prioritize interactive requests and active-project needs over general enrichment and idle exploration. Adapt to CPU, available memory, battery, thermal and storage pressure as measurable. Continuous responsibility does not require continuous inference or permanent model residency. Use conventional software first. Provide visible activity, pause/cancellation and project prioritization without requiring routine queue administration.

The approved Dell Latitude 7420 (11th-gen i7, exact SKU unconfirmed; 16 GB RAM; 256 GB SSD; integrated graphics) remains the CPU-first benchmark. Specific scheduling algorithms, resource thresholds and exploration quality metrics require evidence and remain open.

## Delivery implications

Bring basic maintenance and bounded exploration into integrated Engine/Librarian delivery cycles. Do not defer exploration wholesale to a later optional milestone. Test interruption, recovery, resource contention, authorization, duplicate suppression and meaningful connection quality. Preserve basic registration and deterministic retrieval during pending enrichment or degraded inference. Final milestone sequencing follows the seven-point review. This decision is not implementation evidence.


## Consolidation — 2026-12-17

The owner explicitly approved all seven review directions and self-hosting standard. The [foundational principles](../../docs/vision/foundational-principles.md) and [integrated roadmap](../../docs/implementation/roadmap.md) now consolidate ADR-0030–0040. Earlier references to serial milestones or future review/consolidation are historical; the integrated delivery sequence is current. This addendum does not change the recorded principle or approve unresolved technical details.
