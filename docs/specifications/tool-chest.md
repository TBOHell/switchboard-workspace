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

## Lifecycle
Discover/Install -> Inspect -> Approve -> Configure -> Available -> Update/Disable/Remove.

Installing a tool never grants project/file/credential/network access. Permission changes require separate approval.

## Initial candidates
Krita, text/Markdown editor, PDF text extraction processor. These are integration candidates, not replacements for specialist applications. Marketplace is out of initial M5 scope.

## Security
Tools run with minimum permissions. Switchboard tools are sandboxed. Native apps are tested individually. Uncontrolled or partially controlled behavior is visible. Updates cannot silently expand grants.

## Acceptance
Contract validation rejects missing identity/version/permissions; install does not grant access; ungranted operations fail where enforcement is claimed; update expansion requires approval; disable/remove safely revokes grants and handles active sessions.
