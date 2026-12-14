# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Latest commit at handoff creation: pending this handoff commit.  
Previous commits in this work sequence:
- `dc82210419544cbe7c8d040ce22c65b6ccd71c13` — technical contracts and schemas.
- `d0c8361935272da6fe612116d8b370638dd85d36` — Knowledge Engine, Tool Chest and G1 detail.
- `8362f89da261d6c22bf9dc6e81d5e7e7db6fc354` — component-boundary and safety-gate corrections.

Phase A only. No software implementation has begun. `main` has not been merged or changed during this work.

## Work completed
Expanded high-level product architecture into reviewable contracts for:
- Local Core runtime topology, Switchboard home layout and local API security.
- Project records, decision history, project entry/context and handoffs.
- Git fetch/status/task worktree/integration semantics.
- Asset identity, revision, location and multi-file asset behavior.
- SQLite storage, transaction/concurrency requirements and relational data model.
- Knowledge Engine processor and retrieval contracts.
- Researcher evidence evaluation and Research Package intake.
- Agent session lifecycle, cancellation, interruption and recovery.
- Permission evaluation and approval binding.
- Staging/Review submission and apply lifecycle.
- Conversation capture/deletion/backup lifecycle proposal.
- Agent Director projection publication and external submission.
- Backup classes and recovery policy.
- Observability event model.
- Tool Chest integration contract and boundary with Knowledge Engine.
- G1 sandbox/network/native-app test matrix.
- Threat scenarios, golden fixture catalogue and requirement traceability.
- Draft JSON Schemas for project manifest, permission policy, Research Package, agent events/capabilities, Agent Director manifest, submission, API errors, backup manifest, handoff and decision record.

## Files changed during this work sequence
### Architecture and interfaces
- `docs/architecture/overview.md`
- `docs/architecture/component-boundaries.md`
- `docs/architecture/runtime-topology.md`
- `docs/interfaces/project-manifest-semantics.md`
- `docs/interfaces/knowledge-api-contract.md`
- `docs/interfaces/api-error-model.md`
- `docs/interfaces/agent-protocol.md`
- `docs/interfaces/agent-capability-manifest.md`
- `docs/interfaces/permission-evaluation.md`

### Specifications
- `docs/specifications/sqlite-storage.md`
- `docs/specifications/relational-data-model.md`
- `docs/specifications/asset-revision-model.md`
- `docs/specifications/repository-manager-contract.md`
- `docs/specifications/project-records.md`
- `docs/specifications/project-entry-context.md`
- `docs/specifications/agent-operations.md`
- `docs/specifications/agent-session-state-machine.md`
- `docs/specifications/local-api-security.md`
- `docs/specifications/switchboard-home-layout.md`
- `docs/specifications/processor-contract.md`
- `docs/specifications/knowledge-retrieval.md`
- `docs/specifications/research-workflow.md`
- `docs/specifications/staging-review-contract.md`
- `docs/specifications/conversation-data-lifecycle.md`
- `docs/specifications/agent-director-publication.md`
- `docs/specifications/backup-policy.md`
- `docs/specifications/observability-event-model.md`
- `docs/specifications/tool-chest.md`
- `docs/specifications/tool-chest-contract.md`
- `docs/specifications/knowledge-engine.md`

### Planning and assurance
- `docs/implementation/roadmap.md`
- `docs/implementation/milestone-task-breakdown.md`
- `docs/implementation/phase-a-closure-checklist.md`
- `docs/implementation/milestones/M0-foundations.md`
- `docs/implementation/milestones/M1-agent-operations.md`
- `docs/implementation/milestones/M3-knowledge-engine.md`
- `docs/implementation/milestones/M5-workshop-tool-chest.md`
- `docs/implementation/milestones/M6-agent-runtime.md`
- `docs/implementation/milestones/G1-feasibility.md`
- `docs/security/attack-scenarios.md`
- `docs/testing/strategy.md`
- `docs/testing/acceptance-matrix.md`
- `docs/testing/requirements-traceability.md`
- `docs/testing/golden-fixture-catalog.md`

### Schemas and status
- `schemas/project-manifest.schema.json`
- `schemas/permission-policy.schema.json`
- `schemas/research-package.schema.json`
- `schemas/agent-event.schema.json`
- `schemas/agent-capability-manifest.schema.json`
- `schemas/agent-director-manifest.schema.json`
- `schemas/submission.schema.json`
- `schemas/api-error.schema.json`
- `schemas/backup-manifest.schema.json`
- `schemas/handoff.schema.json`
- `schemas/decision-record.schema.json`
- `schemas/README.md`
- `docs/README.md`
- `status/open-questions.md`
- `status/decision-register.md`
- `status/phase-a-progress.md`

## Verification performed
- GitHub branch tree inspected after commits.
- Documentation index links checked: no broken file/directory references at that checkpoint.
- Nine JSON schemas present at that checkpoint parsed as valid JSON. The handoff and decision schemas were added after that validation and still need parsing checks.
- No JSON Schema validator or fixture suite has yet been run; schema validity is not equivalent to semantic validation.
- No target-machine runtime, sandbox, SQLite benchmark or integration tests can be claimed; these remain Phase B/G1 evidence.

## Important corrections made
- Managed sessions create a new sandbox per session; continuation does not silently resume an old sandbox.
- Git fetch uses controlled remote-tracking refspecs; unsafe refspecs must be rejected; no implicit prune/pull.
- Knowledge Engine owns processing semantics/provenance; Tool Chest supplies executable processor packages; Sandbox Manager enforces execution.
- Untrusted processors require minimum G1-verified isolation before execution.
- Project manifest JSON schema is a candidate only; serialization remains an owner decision.

## Remaining work
1. Validate all 11 JSON schemas and add valid/invalid fixture examples.
2. Complete Knowledge API operation payload schemas and local transport/authentication.
3. Complete agent event payload schemas and adapter streaming/backpressure behavior.
4. Finalize permission selector syntax and approval UI semantics.
5. Decide project manifest serialization and canonical location.
6. Obtain owner approval for conversation lifecycle and backup policy.
7. Complete tool signature/update policy and native-app capability matrix.
8. Expand threat model and G1 test execution plan for actual target hardware.
9. Review relational schema, migrations, content-store and ID/timestamp choices.
10. Run full cross-document consistency review; resolve every contradiction and update this handoff.
11. Obtain explicit owner approval before Phase B.

## Next action
Continue Phase A by validating schemas, expanding operation-level contracts, and auditing every accepted ADR against product requirements and milestone acceptance criteria. Do not implement software or merge to `main`.
