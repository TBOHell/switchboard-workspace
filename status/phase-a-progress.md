# Phase A progress

**Working branch:** `spec/phase-a-foundation`  
**Current phase:** Specification deepening and consistency review.  
**Implementation status:** Not started; Phase B remains gated on explicit owner approval.

## Foundation authored
Product definition and requirements; logical architecture and component boundaries; project authority; deployment profiles; Repository Manager; Library/Asset Registry; Workshop/Live Files; Knowledge Engine; Researcher; Agent Operations; Sandbox Manager; Tool Chest; Network Gateway; Agent Director; Staging and Review; conversation lifecycle baseline; logical data model; security/threat model; testing strategy and acceptance matrix; roadmap and M0-M7/G1-G3 milestone outlines; glossary; decision register and open questions.

## Technical detail added
SQLite storage/transaction requirements; relational data-model mapping; asset identity/revision/location semantics; Repository Manager operation contract; project records and entry/context protocol; managed agent session state machine; agent delegation and coordination; Staging and Review operation contract; Researcher evidence workflow; conversation data lifecycle proposal; Agent Director publication protocol; backup policy framework; observability event model; API error/idempotency contract; adapter capability manifest; project manifest semantic contract and JSON schema candidate; Local Core runtime topology; Switchboard home layout; local API security; permission evaluation; requirements traceability; milestone task breakdown; Knowledge Engine processor/retrieval contracts; Tool Chest integration contract; expanded G1 feasibility matrix; Gateway request contract; live-file observation contract; attack-scenario catalogue; golden fixture catalogue; draft JSON Schemas for project manifest, permission policy, Research Package, agent events/capabilities, Agent Director projection, submission, API errors, backup manifest, handoff, decision record, Gateway request, delegation and audit event.

## Remaining Phase A work
- Review draft schemas and decide whether JSON is the canonical project-manifest serialization.
- Define complete Knowledge API request/response payload schemas and transport.
- Define remaining agent event payload schemas, streaming/backpressure and cancellation details.
- Finalize permission selector syntax and approval UX.
- Finalize Research Package, staging and Agent Director compatibility/versioning.
- Obtain owner approval for conversation retention/deletion proposal.
- Finalize relational schema, migrations and content-store boundaries.
- Define backup defaults and recovery objectives.
- Complete sandbox/Gateway threat scenarios and target-machine G1 evidence plan.
- Complete tool integration capability matrix and update/signature policy.
- Add valid/invalid schema fixtures and automated validation/compatibility checks.
- Run cross-document consistency review and resolve all contradictions.
- Obtain explicit owner approval to begin Phase B.

## Phase B gate
No software implementation begins until the consolidated Phase A specification is complete, reviewed and explicitly approved by the owner.
