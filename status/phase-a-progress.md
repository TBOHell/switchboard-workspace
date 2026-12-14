# Phase A progress

**Working branch:** `spec/phase-a-foundation`  
**Current phase:** Specification deepening and consistency review.  
**Implementation status:** Not started; Phase B remains gated on explicit owner approval.

## Foundation authored
Product definition and requirements; logical architecture and component boundaries; project authority; deployment profiles; Repository Manager; Library/Asset Registry; Workshop/Live Files; Knowledge Engine; Researcher; Agent Operations; Sandbox Manager; Tool Chest; Network Gateway; Agent Director; Staging and Review; conversation lifecycle baseline; logical data model; security/threat model; testing strategy and acceptance matrix; roadmap and M0-M7/G1-G3 milestone outlines; glossary; decision register and open questions.

## Technical detail added
SQLite storage/transaction requirements, proposed implementation profile and Go driver evaluation; relational data-model mapping with separate Source identity/SourceVersion; asset identity/revision/location semantics; Repository Manager operation contract and user/agent workflow; project records and entry/context protocol; project manifest format comparison/recommendation; managed agent session state machine; agent delegation and coordination; Staging and Review operation contract; Researcher evidence evaluation with exact source-version locators; conversation data lifecycle proposal; Agent Director publication protocol; backup policy; observability event model; API error/idempotency contract; Knowledge API request/response envelopes and operation argument requirements; adapter capability manifest; project manifest semantics/schema candidate; Local Core runtime topology; Switchboard home layout; local API security; permission evaluation and approval schema; requirements traceability; milestone task breakdown; Knowledge Engine processor/retrieval contracts; Tool Chest integration/package trust; G1 feasibility matrix; Gateway request contract; live-file observation contract; attack-scenario catalogue; golden fixture catalogue; adapter conformance suite; native app isolation matrix; cross-product status model; 18 draft JSON Schemas and 36 synthetic valid/invalid fixture files; Python validator and GitHub Actions workflow; 17 accepted ADRs and 7 proposed ADRs; first-pass cross-document consistency review.

## Validation evidence
GitHub Actions run `49344620498` completed successfully for commit `daef0c3a147e0d431b2857bceb7470b2dbe13f79`: **18 draft schemas and 36 fixtures validated** using JSON Schema Draft 2020-12 with format checking. The research package schema now requires source-version-level evidence locators and accepts date-only publication dates. The subsequent commit `054570a90814376becd574c51f9570b2ac3c1713` changed architecture/checklist documentation only; schema content was unchanged.

## Remaining Phase A work
- Owner review of proposed ADRs, especially project manifest format, SQLite driver/durability, conversation lifecycle, backup, sandbox backend and remote-provider assurance wording.
- Finalize Knowledge API operation-specific result payloads, local transport and authorization.
- Define remaining agent event payload schemas, streaming/backpressure and cancellation details.
- Finalize permission selector syntax and approval UX.
- Finalize Agent Director publication and submission compatibility/versioning.
- Obtain owner approval for conversation retention/deletion proposal.
- Finalize relational schema, migrations and content-store boundaries.
- Define backup defaults and recovery objectives.
- Complete sandbox/Gateway threat scenarios and target-machine G1 evidence plan.
- Complete tool integration capability matrix and update/signature policy.
- Run cross-document consistency review to completion and resolve any new contradictions.
- Obtain explicit owner approval to begin Phase B.

## Phase B gate
No software implementation begins until the consolidated Phase A specification is complete, reviewed and explicitly approved by the owner.
