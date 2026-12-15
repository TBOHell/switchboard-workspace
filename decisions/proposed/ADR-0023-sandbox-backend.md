# ADR-0023: Evaluate rootless Podman and Bubblewrap for managed sandbox execution

**Status:** Superseded by [ADR-0028](../accepted/ADR-0028-bubblewrap-sandbox-backend.md) on 2026-12-14. Kept for history; not current.  
**Related:** ADR-0008; Sandbox Manager; G1 feasibility plan.

## Context
Every Switchboard-managed agent session must execute in an isolated environment by default, including read-only sessions. Containers are a candidate mechanism, but a container label or namespace configuration alone does not prove filesystem, process, network, credential or resource isolation.

## Proposal
Evaluate rootless Podman first as the container-based candidate and Bubblewrap as a lightweight process-sandbox alternative. Keep the Sandbox Manager backend-neutral. Compare both on target Linux hardware for filesystem grants, process/PID isolation, network denial, IPC/credential exposure, resource limits, cleanup, application compatibility and operational overhead.

Do not grant privileged mode, host PID/network, broad home mounts, engine sockets or inherited credential sockets. A VM may be considered later if G1 shows required threat boundaries cannot be achieved with these candidates.

## Consequences
The product architecture does not depend on Podman specifically. Backend selection is an evidence-based G1 decision. If no candidate meets required isolation, managed sessions remain disabled or require a separately approved lower-assurance mode with explicit status.

## Decision request
Approve the candidate evaluation order, not a final runtime choice. Final backend selection requires G1 evidence and a new accepted ADR.
