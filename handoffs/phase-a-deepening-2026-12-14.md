# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Snapshot basis before this handoff update: `ede9abfbe95f13f317c7e6222f762feb0aef2007`.  
Earlier commits in this work sequence:
- `dc82210419544cbe7c8d040ce22c65b6ccd71c13` — technical contracts and schemas.
- `d0c8361935272da6fe612116d8b370638dd85d36` — Knowledge Engine, Tool Chest and G1 detail.
- `8362f89da261d6c22bf9dc6e81d5e7e7db6fc354` — component-boundary and safety-gate corrections.
- `33fc92b27fd82dd27af5bf66688953dd8245409b` — project records, attack scenarios and initial schema fixtures.
- `6df4d52d33b9ae148f5d18546f2e4e423edb99d6` — Gateway, Live Files and multi-agent coordination.
- `480dad08247cc0b1884b64276fc26ce10687b8c3` — accepted principles and schema fixture sets.
- `88cd20903e13575aee3d6bc7081742c36eb3b171` — schema validation workflow.
- `ede9abfbe95f13f317c7e6222f762feb0aef2007` — Knowledge API/permission/processor schema drafts.

Phase A only. No Switchboard product implementation has begun. `main` has not been merged or changed during this work.

## Work completed
Expanded architecture into contracts for Local Core runtime/home/API security; project records and Design Brain-style entry/context; Git operations; asset identity/revision/location; SQLite and relational model; Knowledge Engine processors/retrieval; Researcher and Research Packages; managed agent lifecycle/delegation; permissions and approvals; staging/review; conversation lifecycle; Agent Director publication; backups; audit; Tool Chest; Gateway; Live Files; G1 feasibility; attack scenarios; requirements traceability and golden fixtures.

Recorded accepted ADRs for Single Authority/Multiple Interfaces, Complete Local Operability and Local by Default/Network by Exception.

Added 18 draft JSON Schemas and 36 synthetic valid/invalid fixture files. Added a Python validator and GitHub Actions workflow.

## Validation evidence
GitHub Actions run `49341678002` completed successfully for commit `ede9abfbe95f13f317c7e6222f762feb0aef2007`. The job ran `python tests/validate_schemas.py` and reported: **“Validated 18 draft schemas and 36 fixtures.”** It used JSON Schema Draft 2020-12 with format checking.

The Knowledge API request schema, response schema and SQLite implementation profile have been refined after that run; the next branch push should trigger a fresh validation run.

## Important corrections made
- Managed sessions create a new sandbox per session; continuation does not silently resume an old sandbox.
- Git fetch uses controlled remote-tracking refspecs; unsafe refspecs must be rejected; no implicit prune/pull.
- Knowledge Engine owns processing semantics/provenance; Tool Chest supplies executable processor packages; Sandbox Manager enforces execution.
- Untrusted processors require minimum G1-verified isolation before execution.
- Project manifest JSON schema is a candidate only; serialization remains an owner decision.
- Agent Director-only external readers remain unmanaged and cannot be represented as locally sandboxed.

## Remaining work
1. Re-run schema validation after latest refinements.
2. Complete Knowledge API result payload schemas and local transport/authentication.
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
Commit the latest SQLite/API refinements, confirm the schema-validation workflow passes again, then continue the Phase A cross-document audit. Do not implement product software or merge to `main`.
