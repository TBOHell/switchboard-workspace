# Sandbox Manager specification

**Status:** Default isolation requirement adopted; backend pending G1.

## Purpose
Create, configure, monitor and destroy scoped execution environments for Switchboard-managed agents and sandboxed tools. A sandbox is an isolation policy/boundary, not synonymous with a container.

## Default
Every managed agent session runs in an isolated environment, including read-only sessions. Isolation tier is selected according to task risk and proven host capability. Agent Director-only external agents are outside local sandbox enforcement.

## Isolation dimensions
- Filesystem: explicit paths and read/write mode.
- Process: namespace/process visibility and lifecycle.
- Network: disabled by default; approved destinations through Gateway where enforceable.
- Credentials: brokered, scoped, temporary; not mounted into general workspace.
- Resources: CPU, memory, storage, process count, execution time, concurrency.
- IPC: only required local interfaces; no broad host socket exposure.
- Lifecycle: session identity, start/stop, output capture, revocation, cleanup.

## Runtime candidates
- Rootless Podman: first container-runtime candidate.
- Bubblewrap: lightweight process/filesystem namespace candidate.
- Firecracker/VM backend: possible later high-isolation option.
- Other mechanisms only if enforcement is demonstrated and documented.

Final backend selection follows G1 testing on target hardware and OS.

## Baseline
No privileged container by default; no unrestricted home mount; no container-engine socket; no host credential directory; no direct SQLite; no unrestricted network; no implicit write access to originals/protected branches; scratch separate from authoritative storage; outputs leave via staging; cleanup only after capture and checks.

## Logical profiles
Read-only inspection, standard scoped task, approved research access, and high-risk/untrusted-input profile. Actual enforcement varies by backend and is reported.

## Failure behavior
If requested isolation is unavailable, refuse or require explicit owner-approved lower-assurance mode under policy. Never silently downgrade to unrestricted execution. Sandbox failure stops/contains task without committing partial output to authoritative locations.

## G1 evidence
For each runtime/native app, classify filesystem, process, network, resource, credential and IPC controls as enforced, partly enforced, declared-only or unavailable.

## Acceptance
Escape/path attempts fail; bypass attempts fail where controlled; credentials/sockets are not exposed; resource limits are enforced where claimed; exit revokes access; output is captured before cleanup.
