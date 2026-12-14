# Phase A progress

**Working branch:** `spec/phase-a-foundation`  
**Current status:** Consolidated specification draft in owner review.  
**Product implementation:** Not started. Phase B remains gated on explicit owner approval.

## What is now specified
- Product requirements, project authority, one Local Core with multiple interfaces, local-first Gateway boundary and deployment profiles.
- Project registry/manifest semantics, project records, Design Brain-style entry/context, routes, decisions, questions and handoffs.
- Repository Manager workflows preserving normal Git remotes, controlled fetch-on-entry, ahead/behind comparison, task worktrees and separate commit/push/integration authority.
- Library/Asset Registry identity/revision/location model, Referenced/Managed/Live policies, multi-file package manifests and stable-save boundaries.
- Knowledge Engine, Researcher workflow, source identity/version provenance, Knowledge API operations, typed result payloads, SQLite storage profile and relational model.
- Agent-agnostic roles/adapters, event protocol, session lifecycle, local/remote execution boundary, sandbox and delegation model.
- Tool Chest, package trust, Staging and Review, Agent Director projections/publication, Network Gateway and permission enforcement model.
- Conversation data lifecycle, data-retention matrix, backup/recovery, observability, threat model, attack cases and acceptance strategy.
- M0-M7 and G1-G3 milestone specifications/task breakdown, requirement traceability, golden fixtures and owner-review decision sheet.

## Current validation evidence
GitHub Actions run `49378627133` passed for the Phase A contract snapshot at commit `5e088499214a6d217b06b3a8a4c7a54c8b839bff`:
- 19 draft JSON Schemas validated against Draft 2020-12.
- 28 valid fixtures accepted.
- 30 invalid fixtures rejected.
- 130 Markdown files scanned.
- 133 local Markdown links resolved.
- All 61 product requirement IDs mapped to the traceability matrix.

The CI tests validate specification artifacts only. They do not prove runtime security, SQLite performance/durability on the target machine, or native-app isolation. The subsequent Phase A status/handoff update changes reporting documents only.

## Remaining owner decisions
- ADR-0018: JSON manifest and proposed Switchboard-home registry path.
- ADR-0020: WAL/FULL durability baseline.
- ADR-0021: conversation capture, deletion and retention behavior.
- ADR-0022: backup destination, cadence, retention, encryption and recovery objectives.
- ADR-0023: approval of the Podman-then-Bubblewrap evaluation order; backend selection remains evidence-dependent.
- ADR-0024: remote-provider assurance language.
- Review draft 0.1 Local API, permission selector, agent event and CLI contracts.

## Remaining evidence-dependent work
- Benchmark SQLite driver and tuning on the actual target Linux hardware/filesystem.
- Run G1 sandbox and network-bypass tests on the target OS/kernel.
- Test native application isolation per app/version.
- Finalize package-signature/trust-root policy and repository credential brokerage.
- Finalize relational DDL/migrations, audit retention, staging apply/recovery, Agent Director targets and application-specific multi-file save profiles.
- Select GUI toolkit in M7.

## Phase B gate
No product implementation, merge to main or changes to other repositories until the owner reviews the consolidated specification and explicitly authorizes Phase B.
