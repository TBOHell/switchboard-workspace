# M2 — Library and Asset Registry

**Depends on:** M0 and the minimum project/source-authority records needed for asset registration; not all M1 Agent Operations features.  
**Goal:** catalog assets by stable identity without requiring relocation.

## Scope
Canonical asset ID; revision/location records; project references; Referenced mode first; safe scanner and matching rules; ambiguity workflow; rebuildable registry; search by name/type/project/tag; Git asset references without duplicated Git history.

## Acceptance
- Asset package manifest records member paths/roles, required status, digests and consistency evidence.
- A required missing/unstable member prevents a package revision from being marked complete.
- Each identity matching rule has a drill.
- One canonical asset can belong to multiple projects.
- Move/copy/replace/revert are distinguished.
- Missing remains missing, not silently deleted.
- Ambiguous matches request review.
- Rebuild reproduces equivalent identity/association results.


## Governing direction — ADR-0031 (2026-12-17)

[Progressive Knowledge Enrichment](https://github.com/TBOHell/switchboard-workspace/blob/docs/knowledge-first-product-core-2026-12-17/decisions/accepted/ADR-0031-progressive-knowledge-enrichment.md) governs this document wherever older wording conflicts. Provide explicit mounted-storage intake and safe managed transfer; immediate registration and basic search; preserve Git authority and filesystem compatibility.
