# ADR-0024: Define the sandbox boundary for remote agent providers

**Status:** Proposed clarification — owner review required  
**Related:** ADR-0007, ADR-0008, Agent Adapter contract, Sandbox Manager, Network Gateway.

## Context
Switchboard must be agent-agnostic and support local and remote providers. A local OS sandbox can constrain the adapter process, filesystem access, tools, subprocesses and network routes. It cannot place a remote model's inference process inside a local Podman/Bubblewrap container.

Calling a remote provider a “sandboxed agent” without this distinction would overstate the guarantee.

## Proposal
A managed session always receives a local, session-scoped enforcement boundary for every local component under Switchboard control: adapter connector, workspace mounts, tools/processes, credentials and network requests. For a local model/runtime, the model process itself executes inside that boundary. For a remote provider, inference executes outside the local sandbox; the local connector and all data egress remain controlled by local permissions/Gateway, and the provider is labelled **remote execution — locally mediated, not locally sandboxed**.

Remote execution receives only the minimum approved context. The provider's own retention/training/security behavior is evaluated separately and cannot be guaranteed by the local Sandbox Manager.

## Consequences
- Sandbox status is reported per component and enforcement dimension, not one boolean for the entire session.
- Local tool execution and filesystem access remain sandboxed even when inference is remote.
- Network loss stops remote inference but does not disable Local Core or local agents.
- A remote provider is never described as locally isolated.
- This clarification does not weaken the default isolation requirement for local managed agents.

## Decision request
Approve this precise boundary language before enabling managed remote-provider adapters.
