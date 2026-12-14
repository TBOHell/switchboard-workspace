# G1 — Sandbox and Network Feasibility

**Starts:** Immediately after M0, parallel with M1/M2.  
**Goal:** establish what can actually be isolated on target Linux hardware; do not assume container settings equal enforcement.

## Scope
Record hardware, distro/kernel/session/runtime versions and non-root capabilities. Evaluate rootless Podman first and Bubblewrap as lightweight alternative. Test user/mount/PID/network namespaces, filesystem grants, resource controls, DNS/raw sockets, IPv4/IPv6, loopback/LAN, alternate routes, subprocesses, credential handling and cleanup. Test native apps individually (Krita, FreeCAD, VS Code and actual installed variants). Verify Gateway termination leaves local work running. Produce enforcement matrix: enforced, partly enforced, declared-only, unavailable.

## Acceptance
- Evidence captured on target machine.
- Each test states attempted control and observed result.
- No component labelled controlled without bypass evidence.
- Failure to isolate keeps network disabled or requires explicit lower-assurance owner policy.
- Findings guide M5/M6 and runtime selection.
