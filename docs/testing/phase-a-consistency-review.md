# Phase A cross-document consistency review

**Status:** Consolidated first-pass review of the specification branch. This is not a final implementation audit or owner approval.

## Reconciled areas

| Concern | Reviewed relationship | Result |
|---|---|---|
| Local Core vs per-project authority | Home layout, project authority, manifest semantics, logical data model | One Local Core/Knowledge Store per home; each project declares authority per information type. Originals are not forced into one physical location. |
| Manifest vs multi-repository projects | Project registry, manifest schema, project records, Repository Manager | Manifest is a registry declaration in the Switchboard home; a project may reference several Git clones and non-Git roots. Runtime observations do not rewrite declarations. JSON/path remain owner proposals. |
| Git fetch and collaboration | Repository Manager, workflow, M1, G1/G3, CLI proposal | Normal Git remotes remain. Entry inspects local state, fetches only authorized remote-tracking refs, reports divergence/commit summaries and never integrates. |
| Git and asset revision identity | Repository Manager, Asset Registry, revision model | Git commit/path remains revision authority for tracked content; Asset Registry provides cross-reference rather than competing Git history. |
| Multi-file asset identity | Asset revision model, package manifest schema, Live observation, M2/M4 | One logical asset may contain immutable member manifests. Required missing/unstable members prevent a package revision being marked complete. |
| Knowledge Engine and Tool Chest | Knowledge Engine, processor contract, Tool Chest, Sandbox Manager | Engine owns provenance/scheduling/indexing; Tool Chest supplies executable packages; Sandbox Manager enforces execution. Installation does not grant permissions. |
| Source provenance | Source/SourceVersion model, Knowledge API, Research Package | Stable source identity is separated from immutable versions; evidence links to exact version and locator; source publication and retrieval times remain distinct. |
| Knowledge API | Request/response schemas, operation contract, local wire protocol | Operation-specific requests/results/errors are defined. SQLite is not exposed; scoped broker and idempotency are required. |
| Agent protocol | Adapter contract, capability manifest, event schema, wire protocol | Roles/adapters/sessions remain separate; ordered events, durable acknowledgement and bounded backpressure are specified. |
| Local vs remote execution | Sandbox Manager, Agent Operations, adapter protocol, ADR-0024 | Local processes can execute inside local sandbox; remote inference cannot. Remote sessions are labelled external/local-mediated, not locally sandboxed. |
| Permission semantics | Policy schema, typed selectors, evaluation and approval | Grants are independent; default deny; deny-wins restrictive intersection; human approval is separate from permission; enforcement is per capability. |
| Agent Director and Gateway | Projection manifest/publication, Network Gateway, G2/G3 | Projection build/export works offline. Remote publish/return must use Gateway after enforcement tests; remote readers remain unmanaged. |
| Researcher placement | Researcher, research workflow, Knowledge Engine, M3/M6 | Researcher is an Agent Operations role; Engine catalogs/retrieves; sourced Research Packages enter review and cannot self-promote. |
| Data lifecycle | Conversation lifecycle, retention matrix, backup/recovery, deletion drills | Originals, derived data, proposals, decisions, conversations, artifacts, audit and backups have distinct ownership/retention semantics. Destructive actions preview dependencies and backup copies. |
| SQLite persistence | SQLite profile, driver evaluation, relational mapping, M3 | Single coordinated writer, bounded readers, WAL/FULL candidate, local filesystem only; benchmark and recovery evidence remain outstanding. |
| Status vocabulary | Status model, requirements, milestone tests | Authority, freshness, knowledge state, permission, enforcement and submission state remain separate. |

## Automated evidence
GitHub Actions run `49378627133` passed on contract commit `5e088499214a6d217b06b3a8a4c7a54c8b839bff`:
- 19 draft JSON Schemas, 28 valid fixtures and 30 invalid fixtures.
- 130 Markdown files and 133 local links.
- All 61 product requirement IDs appear in the traceability matrix.

The checks validate specifications and fixtures only; they do not prove runtime isolation, network enforcement, SQLite behavior on target hardware or application compatibility.

## Remaining decisions/evidence
1. Project manifest serialization and registry path require owner approval.
2. SQLite driver and WAL/FULL tuning require target-machine benchmark and owner review.
3. Conversation lifecycle and backup policy require owner approval.
4. Sandbox backend requires G1 evidence; no backend is selected.
5. Remote-provider assurance language requires owner approval before managed cloud adapters.
6. Permission approval UX, selector inheritance edge cases and local transport draft require review.
7. Agent Director destinations, staging apply/recovery, package signature/trust-root, audit retention and exact CLI surface require further contract closure.
8. Native app isolation, multi-file save profiles, large-binary retention and GUI toolkit require target-specific evaluation.

## Conclusion
No known contradiction remains in the reviewed authority, Git, asset/package, Knowledge Engine/Tool Chest, agent, Researcher, Agent Director, Gateway, permission, lifecycle and SQLite boundaries. Phase A is a coherent draft ready for owner review, not an approved implementation specification and not authorization for Phase B.
