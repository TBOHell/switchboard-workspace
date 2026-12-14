# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Latest substantive specification snapshot validated by CI: `5e088499214a6d217b06b3a8a4c7a54c8b839bff`.  
A following reporting-only commit updates this handoff, progress and consistency-review documents; the contract/schema set is unchanged.

Phase A remains in owner review. No Switchboard product implementation has begun. Main has not been merged or changed during this work. Other repositories remain untouched.

## Work completed
Consolidated product/architecture documentation and detailed contracts for:
- Project authority, project registry/manifest semantics, records, entry/context and handoffs.
- Normal Git workflows, controlled fetch-on-entry, divergence summaries, task worktrees and separate write/push/integration permissions.
- Asset identity, revision, location, multi-file package membership and stable package capture.
- Knowledge Engine, SQLite persistence profile, relational table mapping, Knowledge API request/results and exact source-version provenance.
- Researcher role, Research Packages, agent-agnostic adapters, session/event lifecycle, delegation, local sandbox and external remote inference boundary.
- Permissions, typed selectors, approvals, Gateway requests, Tool Chest/package trust, Agent Director projections, Staging and Review.
- Conversation data lifecycle, cross-data retention matrix, backup/recovery, audit/observability, threat model and testing.
- M0-M7/G1-G3 milestone plans, requirements traceability, acceptance matrix, golden fixtures and Phase A owner-review sheet.

## Validation evidence
GitHub Actions run `49378627133` passed on commit `5e088499214a6d217b06b3a8a4c7a54c8b839bff`:
- 19 draft JSON Schemas validated.
- 28 valid fixtures accepted and 30 invalid fixtures rejected.
- 130 Markdown files scanned and 133 local links resolved.
- All 61 product requirement IDs were mapped.

These checks validate documentation, schemas, fixtures and requirement traceability. They do not establish OS sandbox enforcement, Gateway network enforcement, SQLite performance/durability on target hardware or native-app isolation.

## Corrections made during this pass
- Fixed the Markdown link checker, which had previously reported zero links while claiming success. It now detects actual links, checks path existence and rejects paths escaping the repository.
- Moved permission target/dimension validation into each policy rule so mismatched selectors are rejected.
- Added typed record/provenance result payloads to the Knowledge API schema.
- Removed an invalid freshness value from the partial-search fixture; partial results require explicit warnings.
- Corrected asset-package fixture pairing so valid and invalid package manifests are both exercised.
- Added a multi-file package schema requiring consistency evidence and capture of every required member.
- Clarified that remote model inference is not locally sandboxed; the local connector and its egress boundary are separately controlled.
- Scoped idempotency uniqueness to actor, project and operation; expanded approval records to bind actor/session/project, exact operation/target/parameters/base/destination, expiry and consumption/revocation state.

## Current owner review
See `docs/implementation/phase-a-owner-review.md`, `status/open-questions.md` and proposed ADRs 0018–0024. Main owner choices are project-manifest format/location, SQLite durability, conversation lifecycle, backup policy, sandbox evaluation order and remote-provider assurance wording.

## Evidence still required
SQLite driver/durability benchmark on target hardware; G1 sandbox/network bypass tests; native-application isolation matrix; package-signature/trust-root decision; final relational DDL/migration strategy; audit retention; staging apply/recovery; Agent Director destinations; and application-specific multi-file save profiles.

## Next action
Review the owner decision sheet. Do not start Phase B, merge to main or edit any other repository before explicit authorization.
