# Phase A progress

**Working branch:** `spec/phase-a-foundation`  
**Current phase:** Specification deepening and consistency review.  
**Implementation status:** Not started; Phase B remains gated on explicit owner approval.

## Foundation authored
Product definition and requirements; logical architecture and component boundaries; project authority; deployment profiles; Repository Manager; Library/Asset Registry; Workshop/Live Files; Knowledge Engine; Researcher; Agent Operations; Sandbox Manager; Tool Chest; Network Gateway; Agent Director; Staging and Review; conversation lifecycle baseline; logical data model; security/threat model; testing strategy and acceptance matrix; roadmap and M0-M7/G1-G3 milestone outlines; glossary; decision register and open questions.

## Technical detail added
SQLite storage/transaction requirements and proposed implementation profile; Go SQLite driver evaluation based on current package documentation and official SQLite behavior; relational data-model mapping; asset identity/revision/location semantics; Repository Manager operation contract and user/agent workflow; project records and entry/context protocol; project manifest format comparison/recommendation; managed agent session state machine; agent delegation and coordination; Staging and Review operation contract; Researcher evidence evaluation; conversation data lifecycle proposal; Agent Director publication protocol; backup policy; observability event model; API error/idempotency contract; Knowledge API request/response envelopes and operation argument requirements; adapter capability manifest; project manifest semantics/schema candidate; Local Core runtime topology; Switchboard home layout; local API security; permission evaluation and approval schema; requirements traceability; milestone task breakdown; Knowledge Engine processor/retrieval contracts; Tool Chest integration/package trust; G1 feasibility matrix; Gateway request contract; live-file observation contract; attack-scenario catalogue; golden fixture catalogue; adapter conformance suite; native app isolation matrix; cross-product status model; 18 draft JSON Schemas and 36 synthetic valid/invalid fixture files; Python validator and GitHub Actions workflow; 17 accepted ADRs; first-pass cross-document consistency review.

## Validation evidence
GitHub Actions run `49342666495` completed successfully for commit `39803ca617e36f44667c2fa59820a9c075c69c07`: **18 draft schemas and 36 fixtures validated** using JSON Schema Draft 2020-12 with format checking. The subsequent commit `25a51701f5091dd09fc3bfb0b58be091a49b6621` changed documentation only; schema content was unchanged.

## Remaining Phase A work
- Decide whether JSON is the canonical project-manifest serialization and finalize filename/location.
- Finalize Knowledge API operation-specific result payloads, local transport and authorization.
- Define remaining agent event payload schemas, streaming/backpressure and cancellation details.
- Finalize permission selector syntax and approval UX.
- Finalize Research Package, staging and Agent Director compatibility/versioning.
- Obtain owner approval for conversation retention/deletion proposal.
- Finalize relational schema, migrations and content-store boundaries.
- Define backup defaults and recovery objectives.
- Complete sandbox/Gateway threat scenarios and target-machine G1 evidence plan.
- Complete tool integration capability matrix and update/signature policy.
- Run cross-document consistency review to completion and resolve any new contradictions.
- Obtain explicit owner approval to begin Phase B.

## Phase B gate
No software implementation begins until the consolidated Phase A specification is complete, reviewed and explicitly approved by the owner.
