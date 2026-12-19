# M5 — Workshop and Tool Chest

**Depends on:** M2, M4 and G1 evidence  
**Goal:** launch native applications and integrate tools through a permission-aware contract.


## Integrated V1 delivery

This is a component track in the [integrated V1 roadmap](../roadmap.md), not a serial milestone blocker. Minimum native application open/edit/save interoperability is included where required by V1. Broader tool packaging/operation/agent integrations do not block V1; only verified enforcement may be advertised.

## Scope
- Approve versioned Tool Chest integration contract and package trust/update policy before first tool.
- Implement Install/Inspect/Approve/Configure/Available/Update/Disable/Remove lifecycle.
- First candidates: Krita Launch integration and text editor Launch/Connected according to tested API.
- PDF extraction itself is a Knowledge Engine M3 station; Tool Chest may manage its executable processor package, but M3 must not wait for M5 to define provenance or processing semantics.
- Tool declares identity/version/publisher, package provenance, supported file types/versions, capabilities and conformance evidence, level Launch/Connected/Embedded, execution environment, dependencies, permissions, events, resources, update compatibility and enforcement state.
- Processor packages execute through Sandbox Manager with bounded filesystem/resources and no network by default.
- Native app integration uses strongest proven G1 isolation; uncontrolled dimensions are labelled.
- Workshop tracks sessions and warns if two editors hold one file.
- Marketplace remains out of M5 scope.

## Acceptance
- Tool contract rejects missing identity/version/capability evidence.
- Package digest/signature and dependency checks are recorded; unverified provenance is disclosed.
- Installation grants no implicit project/file/network/credential access.
- Ungranted access is refused and logged where enforcement is claimed.
- Native app isolation status is per capability and evidence-backed.
- Updates cannot silently expand permissions; rollback/disable is tested.
- Tool outputs enter Staging and Review.
