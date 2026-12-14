# Agent adapter contract

**Status:** Contract requirements adopted; wire format/versioning open.

## Purpose
Translate Switchboard's provider-independent session contract into provider/runtime mechanics. An adapter cannot grant itself authority or bypass core services.

## Required supported operations
As applicable: start session; send task/context; receive messages and structured events; cancel/stop; report identity/runtime/provider; declare capabilities and constraints; report lifecycle state; report resource use or unavailability; return artifacts and structured references; preserve message boundaries/speaker where conversation capture is available.

Unsupported capabilities are marked unavailable, not simulated.

## Registration fields
Stable adapter ID/version, provider/runtime identity, execution mode/location (local process, local model service, remote API), supported roles/capabilities, input/output formats, dependencies, network requirements, data handling/retention constraints, cancellation behavior, resource reporting and known enforcement limitations.

## Security
- Credentials are brokered and never embedded in prompts or broad sandbox mounts.
- Adapter receives only its resolved session pack.
- Adapter and tool outputs are untrusted until validated.
- Adapter cannot write directly to authoritative records or SQLite.
- File/network/repository/tool operations use authorized interfaces.
- Local adapters/models run inside the local sandbox boundary.
- Remote inference runs outside local OS isolation; the local connector and data-egress boundary are controlled and labelled accordingly.

## Wire protocol
The initial Linux transport candidate is described in the [Local Core API wire protocol](../interfaces/local-api-wire-protocol.md): Unix domain sockets, NDJSON frames, a Core endpoint for trusted clients and session-scoped broker endpoints for managed adapters. Adapter events use the Agent Event schema and durable acknowledgements. The adapter never receives the unrestricted Core socket.

## Conformance
Test identity/capability declaration, lifecycle, permission denials, sandbox integration when local, handoff/source attribution, timeout/partial output/cancellation, and equivalent policy across adapters.

## Remote providers
Remote execution is outside local sandbox enforcement. The local connector may be sandboxed and controlled, but the remote model/agent is not described as locally isolated. Data sent to the provider follows explicit destination/data policy and is recorded at the local boundary. Provider retention/training behavior is separate and cannot be guaranteed by Switchboard.


## Initial internal session envelope

The active branch contains provider-neutral Go domain types for session input, sequenced runtime events, staged-output references, terminal results and checkpoint references. They do not define JSON/NDJSON or Unix-socket transport, do not encode tool permission grants and do not launch adapters. Requested capability remains descriptive; the permission resolver must make an independent decision. Outputs reference staged submissions only; authority-specific apply remains outside the adapter.
