# Agent adapter capability manifest — draft 0.1

**Status:** Proposed adapter registration schema.

## Identity
Stable adapter ID, adapter version, provider/runtime name and version, publisher/maintainer, execution location (local process, remote provider, external platform), installation provenance and compatibility range.

## Capability declarations
For each capability: identifier, supported roles/task types, input/output contract versions, required tools, required permissions, network requirements, filesystem requirements, resource requirements, cancellation semantics, event fidelity, known limitations and conformance evidence.

Capabilities are granular. Examples include text input, structured events, tool invocation, file workspace access, patch output, message capture, cancellation, resource reporting and resumable checkpoints. A provider's marketing feature is not evidence of support.

## Enforcement metadata
State which controls are provided by Switchboard (sandbox, path mounts, network mediation, process lifecycle) and which are outside local control (remote model/provider processing, provider retention, external tools). Remote execution is never labelled locally sandboxed.

## Compatibility
A new adapter version must pass the conformance suite. Breaking protocol or capability changes require a new major contract version or explicit compatibility adapter. Runtime upgrades may change capabilities; permissions do not expand automatically.

## Acceptance
Manifest validates; unknown capability is rejected or treated unavailable; claimed capability has conformance evidence; two adapters can run same role under equivalent policy; remote boundaries are disclosed.
