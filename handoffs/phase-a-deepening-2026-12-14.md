# Phase A deepening handoff — 2026-12-14

## Current state
Working branch: `spec/phase-a-foundation`  
Latest committed specification snapshot: `ca3d4dd858a94d8bf413371b318915a6ce7e27d0`.

Phase A only. No Switchboard product implementation has begun. `main` has not been merged or changed during this work.

## Work completed
Expanded architecture into contracts for Local Core runtime/home/API security; project records and Design Brain-style entry/context; Git operations and user/agent workflows; asset identity/revision/location; SQLite storage, driver evaluation and relational model; Knowledge Engine processors/retrieval; Researcher and Research Packages; managed agent lifecycle/delegation; permissions and approvals; staging/review; conversation lifecycle; Agent Director publication; backups; audit; Tool Chest/package trust; Gateway; Live Files; G1 feasibility; attack scenarios; requirements traceability and golden fixtures. Added a detailed M0-M7/G1-G3 task breakdown and permission selector proposal.

Recorded 17 accepted ADRs and 7 proposed ADRs. The proposed set covers JSON manifest, SQLite driver/durability, conversation retention, local-first backup, sandbox backend and remote-provider isolation boundary.

Added 18 draft JSON Schemas and 46 synthetic valid/invalid fixture files. Added a Python validator and GitHub Actions workflow. The latest schema-validation run passed.

## Validation evidence
GitHub Actions run `49346288455` completed successfully for commit `ca3d4dd858a94d8bf413371b318915a6ce7e27d0`. The job ran `python tests/validate_schemas.py` and reported: **“Validated 18 draft schemas, 22 valid fixtures and 24 invalid fixtures.”** It used JSON Schema Draft 2020-12 with format checking.

The additional fixtures verify that remote inference is not labelled locally sandboxed, failed Knowledge API responses include structured errors, mutating Knowledge API operations require idempotency keys, Researcher claims require source-version evidence, network permission rules require purpose/data classes, and approval records require expiry/use policy.

## Important corrections made
- Managed sessions create a new local sandbox boundary per session; continuation does not silently resume an old sandbox.
- Local runtimes/tools execute inside the local sandbox; remote model inference cannot be enclosed by a local container and is labelled as externally hosted/local-mediated.
- Git fetch uses controlled remote-tracking refspecs; unsafe refspecs must be rejected; no implicit prune/pull.
- Git entry status includes local-only/remote-only commit summaries and changed paths where history permits.
- Knowledge Engine owns processing semantics/provenance; Tool Chest supplies executable processor packages; Sandbox Manager enforces execution.
- Untrusted processors require minimum G1-verified isolation before execution.
- Project manifest JSON schema is a candidate only; serialization remains an owner decision.
- Agent Director-only external readers remain unmanaged and cannot be represented as locally sandboxed.
- Single Authority applies to the Local Core/Knowledge Store, while project authority remains declared per information type.
- Source identity and immutable source versions are separate records; Research Package claims point to exact source versions and locators.
- SQLite WAL is local-filesystem only, one-writer, with checkpoint/read-transaction behavior explicitly accounted for. FULL durability is proposed, not benchmarked.
- Driver shortlist: mattn for native-C performance; modernc for CGo-free; ncruces as secondary portability candidate. No driver is selected.

## First-pass consistency review
The first-pass review found no known contradiction in the reconciled authority, Git, asset, Knowledge Engine/Tool Chest, sandbox, agent, Researcher, Agent Director, Gateway and SQLite boundaries. The review is documented in `docs/testing/phase-a-consistency-review.md`. It is not a final owner approval or implementation audit.

## Remaining work
1. Review proposed ADRs; do not auto-accept them.
2. Finalize Knowledge API local transport/authentication and remaining result shapes.
3. Finalize agent event wire encoding, streaming/backpressure and cancellation behavior.
4. Finalize permission selector syntax and approval UX.
5. Obtain owner approval for conversation lifecycle and backup policy.
6. Complete tool signature/update policy and native-app capability matrix.
7. Expand G1 test execution plan for actual target hardware.
8. Review relational schema, migrations, content-store and ID/timestamp choices.
9. Complete cross-document consistency review and update the decision register/handoff.
10. Obtain explicit owner approval before Phase B.

## Next action
Continue Phase A by closing the remaining interface/data-lifecycle decisions and deepening implementation contracts. Do not implement product software or merge to `main`.
