# Phase A closure checklist

Phase A is complete only when all required artifacts exist, agree with one another, and have passed review. Document existence is not approval.

## Required artifacts
- [ ] Product definition and requirements with traceability.
- [ ] Logical architecture, process topology, component boundaries and deployment profiles.
- [ ] Project authority, home layout and project manifest schema (JSON/path still requires owner approval).
- [ ] Project records, start-card freshness, routes, decisions and handoff contracts.
- [ ] Complete subsystem specifications and cross-component workflows.
- [ ] Repository Manager operation contract and Git safety tests.
- [ ] Library/Asset Registry identity, revision, location, multi-file package and deletion contract.
- [ ] Knowledge Engine processor, retrieval, SQLite and relational data contracts.
- [ ] Project entry/context, local API wire protocol and agent session lifecycle contracts.
- [ ] Agent adapter protocol, capability manifest, wire transport and conformance fixtures.
- [ ] Permission policy schema, precedence, approval binding and enforcement semantics.
- [ ] Research Package schema with exact source-version evidence locators and Researcher workflow.
- [ ] Agent Director projection manifest, publication and submission protocol.
- [ ] Staging artifact lifecycle, validators, apply handlers and recovery contract.
- [ ] Conversation capture, retention, export, deletion and backup lifecycle approved by owner.
- [ ] Data lifecycle/retention matrix and deletion drills.
- [ ] Backup manifest, policy, recovery classes and restore procedure.
- [ ] Observability event schema, audit privacy and retention policy.
- [ ] Security threat model, attack scenarios, sandbox/Gateway bypass matrix and target-machine G1 plan.
- [ ] Test strategy, acceptance matrix, requirement traceability and synthetic fixture catalogue.
- [ ] Automated schema validation and valid/invalid fixture results.
- [ ] Automated Markdown link and requirement traceability checks.
- [ ] M0-M7 and G1-G3 specifications with dependencies, task breakdown and “Done when” criteria.
- [ ] All accepted ADRs reconciled; all proposed ADRs explicitly accepted, rejected or left open with owner.
- [ ] Cross-document consistency review.
- [ ] Explicit owner approval to begin Phase B.

See the [Phase A owner review sheet](phase-a-owner-review.md) for the specific remaining decisions and evidence gates.

## Review gates
1. No contradictory authority, Git, asset, agent, sandbox or network descriptions.
2. Every API has request/response, error, authorization and versioning rules.
3. Every persistent record has source/authority, retention and migration rules.
4. Every security claim maps to a specific enforcement test.
5. Every milestone has scope, exclusions, dependencies, tasks and test evidence.
6. Open decisions identify the milestone they block and safe default.
7. Draft JSON schemas pass Draft 2020-12 validation and valid/invalid fixtures with format checking.
8. Automated Markdown link and requirement traceability checks pass.
9. Recovery procedures cover interrupted operations and do not silently overwrite authoritative material.
10. Human-operation tests verify that status, approvals, freshness and enforcement are understandable.
11. Remote provider inference is never described as locally sandboxed; local connector/egress controls are stated separately.

## Phase B authorization
Phase B begins only after explicit owner approval. A completed Phase A package is a specification, not permission to implement by itself.
