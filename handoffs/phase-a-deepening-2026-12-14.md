# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Snapshot basis before this handoff update: `f8749639b9c2bce9f76f5d899dae446f9feb2eca`.

Phase A only. No Switchboard product implementation has begun. `main` has not been merged or changed during this work.

## Work completed
Expanded architecture into contracts for Local Core runtime/home/API security; project records and Design Brain-style entry/context; Git operations; asset identity/revision/location; SQLite and relational model; Knowledge Engine processors/retrieval; Researcher and Research Packages; managed agent lifecycle/delegation; permissions and approvals; staging/review; conversation lifecycle; Agent Director publication; backups; audit; Tool Chest; Gateway; Live Files; G1 feasibility; attack scenarios; requirements traceability and golden fixtures.

Recorded accepted ADRs for Single Authority/Multiple Interfaces, Complete Local Operability and Local by Default/Network by Exception, in addition to the earlier accepted decisions.

Added 18 draft JSON Schemas and 36 synthetic valid/invalid fixture files. Added a Python validator and GitHub Actions workflow. Added SQLite implementation profile, tool package trust policy, adapter conformance suite, native application isolation matrix and cross-product status vocabulary.

## Validation evidence
GitHub Actions run `49342125578` completed successfully for commit `ede9abfbe95f13f317c7e6222f762feb0aef2007`. The job ran `python tests/validate_schemas.py` and reported: **“Validated 18 draft schemas and 36 fixtures.”** It used JSON Schema Draft 2020-12 with format checking.

Knowledge API request/response schemas and their fixture were refined after that run; the next branch push should trigger a fresh validation run.

## Important corrections made
- Managed sessions create a new sandbox per session; continuation does not silently resume an old sandbox.
- Git fetch uses controlled remote-tracking refspecs; unsafe refspecs must be rejected; no implicit prune/pull.
- Knowledge Engine owns processing semantics/provenance; Tool Chest supplies executable processor packages; Sandbox Manager enforces execution.
- Untrusted processors require minimum G1-verified isolation before execution.
- Project manifest JSON schema is a candidate only; serialization remains an owner decision.
- Agent Director-only external readers remain unmanaged and cannot be represented as locally sandboxed.
- Single Authority applies to the Local Core/Knowledge Store, while project authority remains declared per information type.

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
Commit the latest schema/profile/test updates, confirm the validation workflow passes again, then continue the Phase A cross-document audit. Do not implement product software or merge to `main`.
