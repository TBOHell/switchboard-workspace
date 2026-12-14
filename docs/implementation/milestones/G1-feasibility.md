# G1 — Sandbox and Network Feasibility

**Starts:** Immediately after M0, parallel with M1/M2.  
**Goal:** establish what can actually be isolated on target Linux hardware; do not assume container settings equal enforcement.

## 1. Environment record
Capture device model/CPU/RAM/storage, distribution/version, kernel, user namespaces, cgroups, systemd user features, filesystem types, desktop session, Flatpak/packaging variants, Podman/Bubblewrap versions and privileges available without root.

## 2. Candidate runtimes
Evaluate rootless Podman first and Bubblewrap as lightweight alternative. Do not grant privileged mode, host PID/network, broad home mounts, engine socket or host credential paths. A VM backend is a future option if threat/risk requires stronger isolation.

## 3. Test dimensions
| Dimension | Tests | Evidence required |
|---|---|---|
| Filesystem | path traversal, symlink escape, bind mounts, read-only mounts, host home, proc/sys/dev, temp paths | observed accessible paths and write attempts |
| Process | PID visibility, process signaling, namespace escape, inherited FDs, child processes | process tree and denied access |
| Network | no interface, DNS, IPv4/IPv6, raw sockets, loopback, LAN, proxy env, Unix sockets, alternate routes | packet/capture and connectivity evidence |
| Credentials | env vars, SSH agent, keyrings, browser profiles, credential files, secret broker | proof secrets absent; broker scoping |
| IPC | Core socket discovery, inherited socket/FD, D-Bus, container engine sockets | accessible endpoints and authorization results |
| Resources | CPU/memory/pids/disk/time limits, fork bomb, large file, parser CPU | measured enforcement and failure behavior |
| Lifecycle | cancellation, forced kill, orphan process, cleanup failure, host restart | process cleanup and recoverable state |
| Native apps | Krita, FreeCAD, VS Code and installed variants | functionality versus isolation matrix |

## 4. Network bypass drills
Test DNS over UDP/TCP and encrypted DNS where practical; direct IPv4/IPv6; raw sockets; loopback and LAN; HTTP/SOCKS proxies; environment-configured proxies; subprocess network access; Unix socket access to host proxy; alternate network namespaces; and behavior when Gateway exits. A denied DNS lookup alone is not proof of network isolation.

## 5. Native application tests
Test each actual installed build and launch method. Record filesystem and network behavior separately. A native app may be usable but not network-controlled. Never infer isolation from Flatpak branding or application packaging alone.

## 6. Enforcement classification
- **Enforced:** test demonstrates boundary blocks prohibited action for stated environment/version.
- **Partly enforced:** specific operations/paths controlled; explicit bypass/limitation remains.
- **Declared-only:** policy says deny but no reliable technical enforcement evidence.
- **Unavailable:** no supported control.

Classify per capability/dimension, not one overall badge. Preserve test artifacts and exact environment.

## 7. Decision output
G1 produces a runtime comparison, supported sandbox profiles, per-native-app matrix, known bypasses, performance cost, user setup requirements and recommendation. If baseline isolation cannot be achieved, managed sessions remain disabled or use an explicit owner-approved lower-assurance mode with accurate warning.

## 8. Acceptance
Evidence captured on target machine; each control tested; all bypass results disclosed; Gateway termination leaves Local Core running; no component labelled controlled without bypass evidence.
