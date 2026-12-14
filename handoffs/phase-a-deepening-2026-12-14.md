# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Specification and schema baseline validated at commit `41de1b4b88c59287eac8abfef9dd6464309093ca`.  
The subsequent status/handoff commit updates only Phase A reporting and review documentation.

Phase A remains in owner review. No Switchboard product implementation has begun. Main has not been merged or changed during this work. Other repositories remain untouched.

## Work completed
Consolidated product/architecture documentation and detailed contracts for:
- Project authority, project registry/manifest semantics, records, entry/context and handoffs.
- Normal Git workflows, controlled fetch-on-entry, divergence summaries, task worktrees and separate write/push/integration permissions.
- Asset identity, revision, location, multi-file package membership and stable package capture.
- Knowledge Engine, SQLite persistence profile, relational table mapping, Knowledge API request/results and exact source-version provenance.
- Researcher role, Research Packages, agent-agnostic adapters, session/event lifecycle, delegation, local sandbox and external remote inference boundary.
- Permissions, typed selectors, approvals, Gateway requests, Tool Chest/package trust, Agent Director projections, Staging and Review.
- Conversation lifecycle, cross-data retention matrix, backup/recovery, audit/observability, security and testing.
- M0-M7/G1-G3 milestone plans, requirements traceability, acceptance matrix, golden fixtures and Phase A owner-review sheet.

## Validation evidence
GitHub Actions run `49378026339` passed on commit `41de1b4b88c59287eac8abfef9dd6464309093ca`.
The schema validation step reported: **19 draft schemas, 28 valid fixtures and 30 invalid fixtures validated.**
The documentation validation step reported: **130 Markdown files, 133 local links and 61 requirement IDs validated.**

These are documentation/schema/traceability checks. They do not establish that OS sandboxing, Gateway network enforcement, native-app isolation or SQLite performance/durability have passed runtime tests.

## Corrections made during this pass
- Fixed the Markdown link checker, which had previously reported zero links while claiming success. It now detects links, checks path existence and rejects paths escaping the repository.
- Moved permission target/dimension validation into each policy rule so mismatched selectors are actually rejected.
- Added typed record/provenance result payloads to the Knowledge API schema.
- Removed a non-contract freshness value from the partial-search fixture; partial results now require explicit warnings.
- Corrected asset-package fixture pairing so both valid and invalid package manifests are exercised.
- Added a multi-file package schema requiring consistency evidence and capture of every required member.
- Clarified that remote model inference is not locally sandboxed; the local connector and its egress boundary are separately controlled.

## Current owner review
See `docs/implementation/phase-a-owner-review.md`, `status/open-questions.md` and proposed ADRs 0018–0024. The main owner choices are project-manifest format/location, SQLite durability, conversation lifecycle, backup policy, sandbox evaluation order and remote-provider assurance wording.

## Additional relational-model correction
The proposed operation journal now scopes idempotency keys by actor, project and operation rather than requiring global uniqueness. Approval records include the actor/session/project, exact operation/target/parameters/base version/destination, expiry, use policy and consumed/revoked state needed to bind approvals to consequential actions.

## Evidence still required
SQLite driver/durability benchmark on target hardware; G1 sandbox/network bypass tests; native-application isolation matrix; package-signature/trust-root decision; final relational DDL/migration strategy; audit retention; staging apply/recovery; Agent Director destinations; and application-specific multi-file save profiles.

## Next action
Owner review of the decision sheet. Do not start Phase B, merge to main or edit any other repository before explicit authorization.
