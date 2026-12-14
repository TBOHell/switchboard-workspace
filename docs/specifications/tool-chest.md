# Tool Chest specification

**Status:** Modular integration direction adopted; contract version must be approved before first tool.

## Purpose
Catalog and integrate native applications, embedded editors, processors, utilities and agent tools without assuming every tool supports every operation.

## Levels
- Launch: start native app with file/URI.
- Connected: exchange supported commands/events/session state.
- Embedded: present editor/viewer in Switchboard.

## Capability vocabulary
Open, Create, Read, Edit, Export, Convert, Analyze, Monitor, Compare, Validate and other explicitly tested capabilities. Declare only capabilities backed by tests.

## Tool contract
Identity, publisher, version and provenance; supported formats/version; capability list/evidence; integration level; execution environment; dependencies; filesystem grants; network destinations/purpose via Gateway; events; resource requirements; permission enforcement state; update compatibility and rollback.

## Boundary with Knowledge Engine
Knowledge Engine owns source/version provenance, processor scheduling, extraction runs, output validation, indexing and recall. Tool Chest owns discovery/installation/configuration of executable processor packages and native applications. Sandbox Manager enforces the execution boundary. A processor may be built into the Core or supplied by Tool Chest; either way it uses the same processor contract. Tool installation never grants source access.

## Lifecycle
Discover/Install -> Inspect -> Approve -> Configure -> Available -> Update/Disable/Remove.

Installing a tool never grants project/file/credential/network access. Permission changes require separate approval. Updates that change capabilities, dependencies, filesystem/network requirements or execution model require a permission diff and reapproval.

## Initial candidates
Krita Launch integration, text/Markdown editor, and executable PDF text extraction processor. PDF extraction semantics/provenance are defined by the Knowledge Engine M3 processor contract; Tool Chest may manage the executable package. Marketplace is not initial scope.

## Security
Tools run with minimum permissions. Switchboard processors are sandboxed. Native apps are tested individually. Uncontrolled or partially controlled behavior is visible. Updates cannot silently expand grants.

## Acceptance
Contract validation rejects missing identity/version/permissions; install does not grant access; ungranted operations fail where enforcement is claimed; update expansion requires approval; disable/remove safely revokes grants and handles active sessions.
