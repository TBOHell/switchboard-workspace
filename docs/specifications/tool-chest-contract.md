# Tool Chest integration contract

**Status:** Proposed version 0.1 contract; owner approval required before first tool integration.

## 1. Tool identity
Stable tool ID, version, publisher/maintainer, package/source, signature/checksum where available, license, installation provenance, supported OS/runtime and update channel. Package provenance and update trust follow the [Tool Package Trust specification](tool-package-trust.md).

## 2. Capability declaration
Each capability is a specific operation with supported file/media types and versions, parameter schema, output schema, side effects, required permissions, resource profile, test evidence and limitations. Broad labels such as “edit CAD” are insufficient. Declare only tested behavior.

Capability vocabulary includes Open, Create, Read, Edit, Export, Convert, Analyze, Monitor, Compare, Validate, Render and Execute where supported. Capability availability is distinct from authorization to use it.

## 3. Integration levels
- **Launch:** invoke a native application with a file/URI and track process/session where possible.
- **Connected:** exchange supported commands/events/session state through a documented adapter.
- **Embedded:** host an editor/viewer inside Switchboard with defined lifecycle and data ownership.

Level does not imply capability breadth or sandbox enforcement.

**Operator.** Each tool also declares who operates it: `user` (the owner works in the application, as with Krita in the Workshop) or `agent` (an agent drives a separate per-session instance through its broker endpoint, ADR-0029). This is a field, not a further integration level. An agent-operated tool runs in its own sandbox, never inside the agent's, with a throwaway profile; its outputs leave only through Staging and Review; agents get only the narrow broker operations the tool declares (for a browser: navigate, read page, click, type, save), never the raw automation protocol. A tool may declare both operators with separate capability, permission and enforcement entries.

## 4. Execution environment
Declare native host, Flatpak, rootless container, Bubblewrap, embedded process or remote service. Record actual enforcement state per filesystem/network/process/resource dimension. Remote services are outside local process isolation.

## 5. Permissions
Tool contract lists minimum filesystem roots and read/write operations, network destinations/purpose/data classes, subprocess behavior, IPC needs, credential needs and resource limits. Installing a tool grants none of these. Updates cannot silently expand them.

## 6. Lifecycle
Discover -> Install -> Inspect -> Approve -> Configure -> Available -> Update | Disable | Remove.

- Install verifies package provenance and dependency plan.
- Inspect displays capabilities, permissions, enforcement gaps and conflicts.
- Approve accepts a specific version and permission set.
- Configure applies grants and defaults to deny.
- Update presents version/capability/permission diff and rollback path.
- Disable revokes future launches and broker grants; active sessions stop safely.
- Remove preserves project files and audit history; uninstalling a tool never deletes its outputs automatically.

## 7. Events and outputs
Tool operations return request/operation IDs, start/end state, artifacts, logs/diagnostics, resource use, permission decisions and error class. Outputs are staged. Tool cannot directly promote knowledge or apply to protected originals without a separate approved handler.

## 8. Initial integrations
Krita Launch integration, text/Markdown editor Launch/Connected, and PDF extraction processor package. PDF extraction semantics/provenance are defined by Knowledge Engine M3; Tool Chest may manage the executable package. Marketplace is not initial scope.

## 9. Acceptance
Contract validation; install no implicit grants; version update permission diff; rollback/disable; output staging; capability conformance; filesystem/network enforcement; active-session cleanup; and native app limitations visible.
