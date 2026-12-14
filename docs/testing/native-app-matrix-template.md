# Native application isolation and integration matrix

**Status:** Test template for G1/M5. Fill with observed results on the actual target machine; no current app is presumed isolated.

| App/build | Install source | Launch mode | Open/read | Save/write | Process isolation | Filesystem control | Network control | IPC control | Resource control | Usability impact | Classification | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Krita | TBD | TBD | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | TBD |
| FreeCAD | TBD | TBD | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | TBD |
| VS Code | TBD | TBD | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | TBD |
| Text editor | TBD | TBD | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | TBD |
| PDF viewer | TBD | TBD | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | Not tested | TBD |

## Test procedure
For each exact app version and installation source:
1. Record package type/version, executable path and launch method.
2. Test normal open/edit/save workflow with a synthetic project.
3. Test file access outside granted paths, including symlinks and recent-file lists.
4. Test network denial across DNS, IPv4/IPv6, proxy, subprocess and local/LAN routes.
5. Test access to D-Bus, desktop portals, Core IPC, keyring, SSH agent and host sockets.
6. Test process cleanup, crash behavior and resource limits.
7. Record any feature breakage caused by isolation.
8. Repeat after app/runtime updates that could change sandbox behavior.

## Classification
Classify each capability independently: Enforced, Partly Enforced, Declared-only, Unavailable or Not Tested. An app may be usable for native editing while remaining network-uncontrolled. Do not collapse the table to one “sandboxed” boolean.

## Evidence
Attach test environment, commands, expected/observed result, logs/packet evidence, app version and reviewer. “Not tested” is never equivalent to “safe”.
