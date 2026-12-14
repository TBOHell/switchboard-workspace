# Phase A closure checklist

Phase A is complete only when all required artifacts exist, agree with one another, and have passed review. Document existence alone is not approval.

## Required artifacts
- [ ] Product definition and requirements.
- [ ] Logical architecture, component boundaries and deployment profiles.
- [ ] Project authority and storage contract.
- [ ] Complete subsystem specifications.
- [ ] Project manifest schema.
- [ ] Knowledge API contract.
- [ ] Agent adapter/session protocol.
- [ ] Permission/approval schema.
- [ ] Research Package schema.
- [ ] Agent Director projection manifest.
- [ ] Data lifecycle/retention/deletion specification.
- [ ] Logical data model and migration principles.
- [ ] Security threat model and permissions model.
- [ ] Test strategy and milestone acceptance matrix.
- [ ] M0-M7 and G1-G3 specifications with dependencies and “Done when” criteria.
- [ ] Accepted ADRs and open question register.
- [ ] Cross-document consistency review.
- [ ] Owner approval to begin Phase B.

## Review gates
1. No contradictory authority, Git, asset, agent, sandbox or network descriptions.
2. Every API has request/response, error, authorization and versioning rules.
3. Every persistent record has source/authority, retention and migration rules.
4. Every security claim maps to an enforcement test.
5. Every milestone has scope, exclusions, dependencies, tasks and test evidence.
6. Open decisions identify the milestone they block and safe default.

## Phase B authorization
Phase B begins only after explicit owner approval. A completed Phase A package is a specification, not permission to implement by itself.
