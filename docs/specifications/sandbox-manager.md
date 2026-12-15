# Sandbox Manager specification

**Status:** Default local execution isolation requirement adopted. Backend selected after G1: bwrap with a systemd user scope ([ADR-0028](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md)). The launcher is built in `internal/sandbox` (filter loader, argument builder, `Launcher.Run` and `Launcher.Recover` for scopes left by a dead launcher); its duties were checked on the drill host by opt-in host tests with negative controls. Session wiring (`Launcher.Startup`, `Launcher.RunProfile`) applies the four profiles below and labels each run. Not yet wired to the Gateway.

## Purpose
Create, configure, monitor and destroy scoped execution environments for Switchboard-managed agents and sandboxed tools. A sandbox is an isolation policy/boundary, not synonymous with a container.

## Default
Every managed session receives a session-scoped local enforcement boundary, including read-only sessions. Local agent/model processes, tools and processors execute inside the selected local sandbox. For a remote provider, the remote inference process cannot be enclosed by the local OS sandbox; only its local connector, workspace, tools, credentials and network/data-egress boundary are locally controlled. Such sessions are labelled “remote execution — locally mediated, not locally sandboxed.” Agent Director-only external agents are outside local managed enforcement entirely.

## Isolation dimensions
- Filesystem: explicit paths and read/write mode.
- Process: namespace/process visibility and lifecycle for local processes.
- Network: disabled by default; approved destinations through Gateway where enforceable.
- Credentials: brokered, scoped, temporary; not mounted into general workspace.
- Resources: CPU, memory, storage, process count, execution time, concurrency for local processes.
- IPC: only required local interfaces; no broad host socket exposure.
- Lifecycle: session identity, start/stop, output capture, revocation, cleanup.

## Runtime candidates
- Rootless Podman: first container-runtime candidate.
- Bubblewrap: lightweight process/filesystem namespace candidate.
- Firecracker/VM backend: possible later high-isolation option.
- Other mechanisms only if enforcement is demonstrated and documented.

ADR-0028 selected Bubblewrap with a systemd user scope after G1 testing on the target host; the candidates above are kept for history.

## Baseline
No privileged container by default; no unrestricted home mount; no container-engine socket; no host credential directory; no direct SQLite; no unrestricted network; no implicit write access to originals/protected branches; scratch separate from authoritative storage; outputs leave via staging; cleanup only after capture and checks.

## Logical profiles
Read-only inspection, standard scoped task, approved research access, and high-risk/untrusted-input profile. Actual enforcement varies by backend and is reported per local component/dimension.

Settings approved by the owner on 2026-12-15 for the bwrap backend. Every profile keeps the base protections (seccomp filter with io_uring blocked, RLIMIT pins, cleared environment, no home or runtime directory, die-with-parent). Limits are memory / tasks / CPU quota / wall time.

| Profile | Work folder at `/work` | Network | Limits |
|---|---|---|---|
| Read-only inspection | project, read-only | none (loopback only) | 1 GiB / 64 / 100% / 15 min |
| Standard scoped task | task folder, read-write | none (loopback only) | 2 GiB / 256 / 200% / 60 min |
| Approved research | project, read-only | host network shared; Gateway mediation later | 2 GiB / 256 / 200% / 60 min |
| High-risk / untrusted input | throwaway copy only, deleted after collection | none (loopback only) | 1 GiB / 128 / 100% / 30 min |

The high-risk copy keeps permission bits only and refuses symlinks, special files, more than 100,000 files or more than 1 GiB; nothing is skipped silently.

Restart recovery runs on every Switchboard start, before any session: `Startup` runs `Recover`, reports each cleanup to an audit callback, then runs a canary sandbox. Only then does it return the readiness token that `RunProfile` requires.

Run labels: **Enforced** only when the launcher started the sandbox and the startup checks passed. **Partly enforced** for Flatpak apps, for the research profile until the Gateway mediates its network, or when the scope state could not be read after the run. **Not enforced** when the sandbox did not start or the checks did not pass. A label is never set from configuration alone.

## Failure behavior
If requested isolation is unavailable, refuse or require explicit owner-approved lower-assurance mode under policy. Never silently downgrade to unrestricted execution. Sandbox failure stops/contains task without committing partial output to authoritative locations.

## G1 evidence
For each runtime/native app, classify filesystem, process, network, resource, credential and IPC controls as enforced, partly enforced, declared-only or unavailable.

## Acceptance
Escape/path attempts fail; bypass attempts fail where controlled; credentials/sockets are not exposed; resource limits are enforced where claimed; exit revokes access; output is captured before cleanup; remote inference is never described as locally sandboxed.
