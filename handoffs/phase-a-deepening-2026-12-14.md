# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Snapshot basis before this handoff update: `480dad08247cc0b1884b64276fc26ce10687b8c3`.  
Prior technical commits:
- `dc82210419544cbe7c8d040ce22c65b6ccd71c13` — technical contracts and schemas.
- `d0c8361935272da6fe612116d8b370638dd85d36` — Knowledge Engine, Tool Chest and G1 detail.
- `8362f89da261d6c22bf9dc6e81d5e7e7db6fc354` — component-boundary and safety-gate corrections.
- `33fc92b27fd82dd27af5bf66688953dd8245409b` — project records, attack scenarios and initial schema fixtures.
- `6df4d52d33b9ae148f5d18546f2e4e423edb99d6` — Gateway, Live Files and multi-agent coordination.
- `480dad08247cc0b1884b64276fc26ce10687b8c3` — accepted principles and 28 schema fixture files.

Phase A only. No Switchboard product implementation has begun. `main` has not been merged or changed during this work.

## Work completed
Expanded high-level product architecture into contracts for Local Core runtime/home/API security; project records and Design Brain-style entry/context; Git operations; asset identity/revision/location; SQLite and relational model; Knowledge Engine processors/retrieval; Researcher and Research Packages; managed agent lifecycle/delegation; permissions and approvals; staging/review; conversation lifecycle; Agent Director publication; backups; audit; Tool Chest; Gateway; Live Files; G1 feasibility; attack scenarios; requirements traceability and golden fixtures.

Recorded accepted ADRs for Single Authority/Multiple Interfaces, Complete Local Operability and Local by Default/Network by Exception.

Added 14 draft JSON Schemas and 28 synthetic valid/invalid fixture files. Added a Python validator using JSON Schema Draft 2020-12 and a GitHub Actions workflow. Validation has not yet been observed running; next step is inspect the Actions result and correct any schema/fixture failures.

## Important corrections made
- Managed sessions create a new sandbox per session; continuation does not silently resume an old sandbox.
- Git fetch uses controlled remote-tracking refspecs; unsafe refspecs must be rejected; no implicit prune/pull.
- Knowledge Engine owns processing semantics/provenance; Tool Chest supplies executable processor packages; Sandbox Manager enforces execution.
- Untrusted processors require minimum G1-verified isolation before execution.
- Project manifest JSON schema is a candidate only; serialization remains an owner decision.
- Agent Director-only external readers remain unmanaged and cannot be represented as locally sandboxed.

## Verification performed
- Branch tree inspected after prior commits.
- Documentation index links checked at prior checkpoint: no broken references.
- All 14 schema files and fixture pairs are present in the branch tree; the JSON files still require validator execution.
- No target-machine runtime, sandbox, SQLite benchmark or native application integration tests can be claimed.

## Key remaining work
1. Run schema validation and correct any failures.
2. Complete Knowledge API operation payload schemas and local transport/authentication.
3. Complete agent event payload schemas and adapter streaming/backpressure behavior.
4. Finalize permission selector syntax and approval UX.
5. Decide project manifest serialization and canonical location.
6. Obtain owner approval for conversation lifecycle and backup policy.
7. Complete tool signature/update policy and native-app capability matrix.
8. Expand G1 test execution plan for actual target hardware.
9. Review relational schema, migrations, content-store and ID/timestamp choices.
10. Run full cross-document consistency review and update the decision register/handoff.
11. Obtain explicit owner approval before Phase B.

## Next action
Inspect the schema-validation workflow run triggered by this branch update, fix failures, then continue the Phase A cross-document audit. Do not implement product software or merge to `main`.
