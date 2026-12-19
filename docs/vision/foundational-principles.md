# Switchboard — foundational principles

**Owner approved 2026-12-17:** all seven architecture review directions, supporting principles and the V1 self-hosting standard. This is the current consolidated entry point; the accepted ADRs retain the exact decisions and rationale. Implementation and test status are separate.

## Primary principle — Progressive Knowledge Enrichment

Every registered asset has a stable identity independent of its physical location. The Local AI Librarian progressively enriches assets through interpretation, classification, concept discovery and contextual relationships. The Knowledge Engine preserves these relationships in a reusable, searchable, multi-nodal structure. Actual project work provides additional evidence that strengthens, challenges or extends existing associations.

Previously established knowledge remains accessible without repeated inference.

**Its physical location does not determine where it belongs intellectually.**

Switchboard is a **multi-nodal, cross-pollinating knowledge environment**. Both assets and concepts have persistent identities. Managed physical storage and the intellectual organization layer are independent. Users organize their work through overlapping, user-defined views of projects, assets, tags, concepts, relationships, evidence, time and other relevant dimensions; these are not physical copies. The exact layer taxonomy and schemas remain open. Tags and the Knowledge Engine are distinct but connected.

## Non-negotiable engineering and product standards

- **We should not use expensive inference for operations that conventional software can perform more reliably.** Prefer deterministic registration, hashing, lookup, filtering, traversal, scheduling, validation and retrieval of established knowledge; use local inference for interpretation, meaningful association, concept discovery and contextual questions. Preserve reusable results and provenance.
- **Model independence is not model optionality.** Full Switchboard operation requires a functioning compatible local Librarian; model replacement must preserve accumulated knowledge. Existing authorized knowledge, deterministic navigation/search and recovery remain available in visibly degraded mode; no cloud fallback.
- **Continuous stewardship and autonomous exploration are both foundational.** Maintenance has operational priority under contention; exploration yields to foreground work. Continuous responsibility does not imply continuous inference or permanent model residency.
- **Switchboard should remember meaningful work, not indiscriminately monitor the person doing it.** Context continuity is system-wide, source-linked, permissioned, correctable and retention-aware.
- **Complexity should be accessible, not compulsory.** Progressive disclosure makes ordinary project work simple while retaining provenance, consent, failures, authority and diagnostics.
- **Build the smallest complete working capability, not the largest incomplete subsystem.** Engine, Librarian and minimal graphical interface develop together, using shared durable Local Core foundations; never trade safety for schedule.
- **Switchboard must become more valuable through the work performed within it.** Actual use supplies evidence of relevance, not automatic factual verification or authority.
- **Switchboard must never be required to repair Switchboard.** Develop Switchboard as its own first real project on the Latitude 7420; maintain an independently recoverable known-good installation, separate experimental builds/data, and normal Git/editor/terminal recovery paths.

## Approved decision index

- [ADR-0030 — knowledge first product core](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md)
- [ADR-0031 — progressive knowledge enrichment](../../decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md)
- [ADR-0032 — persistent intelligence selective inference](../../decisions/accepted/ADR-0032-persistent-intelligence-selective-inference.md)
- [ADR-0033 — continuous resource aware knowledge stewardship](../../decisions/accepted/ADR-0033-continuous-resource-aware-knowledge-stewardship.md)
- [ADR-0034 — continuous contextual memory](../../decisions/accepted/ADR-0034-continuous-contextual-memory.md)
- [ADR-0035 — accessible complexity](../../decisions/accepted/ADR-0035-accessible-complexity.md)
- [ADR-0036 — usability through continuous practical development](../../decisions/accepted/ADR-0036-usability-through-continuous-practical-development.md)
- [ADR-0037 — one core multiple interfaces](../../decisions/accepted/ADR-0037-one-core-multiple-interfaces.md)
- [ADR-0038 — unified foundations progressive capability](../../decisions/accepted/ADR-0038-unified-foundations-progressive-capability.md)
- [ADR-0039 — knowledge centered product integrity](../../decisions/accepted/ADR-0039-knowledge-centered-product-integrity.md)
- [ADR-0040 — self hosting through practical use](../../decisions/accepted/ADR-0040-self-hosting-through-practical-use.md)

ADR-0031 is the overarching principle; ADR-0032–0040 operationalize it. ADR-0030's earlier serial delivery wording is superseded by the integrated [roadmap](../implementation/roadmap.md). No new technical schema, model, toolkit, numerical benchmark or permission policy is approved by this index.

## Existing foundational constraints remain binding

Single Authority, Multiple Interfaces (ADR-0015); Complete Local Operability (ADR-0016); Local by Default, Network by Exception (ADR-0017); Local Core/Gateway separation (ADR-0002); Git-native project authority (ADR-0003); default-deny scoped sessions, staging/review and tested enforcement. Preserve Design Brain's structured, project-aware agent workflow and handoffs. One shared Core, not duplicate databases across interfaces or models. No remote-work feature or mandatory external services.

**Usability test:** Can someone concentrate on their project for an entire working session without feeling like they're administering Switchboard?

**V1 release gate:** Switchboard V1 must support the ongoing development of Switchboard itself without requiring the user to maintain a separate manual knowledge management workflow.

See [V1 integrated delivery plan](../implementation/roadmap.md), [execution handoff](../../handoffs/2026-12-17-integrated-local-librarian.md), and [acceptance matrix](../testing/acceptance-matrix.md).
