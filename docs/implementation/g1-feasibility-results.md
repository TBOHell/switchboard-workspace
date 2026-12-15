# G1 feasibility results — Steam Deck target host

**Status:** Evidence recorded for owner review. No backend is selected. ADR-0023 stays Proposed. Final selection needs a new accepted ADR.
**Host:** Steam Deck, SteamOS 3.9.8, kernel 7.2.15-valve1, KDE Plasma Wayland Desktop Mode, ordinary user (uid 1000). See [inventory evidence](../../evidence/g1/g1-inventory-steamdeck-2026-12-14.txt).
**Runtimes:** rootless Podman 6.0.2 (crun, pasta), Bubblewrap 0.12.0, Flatpak 1.18.4, systemd 261 (user manager, cgroup v2 delegation of cpu, memory and pids).
**Raw evidence:** [g1-drills-steamdeck-2026-12-14.txt](../../evidence/g1/g1-drills-steamdeck-2026-12-14.txt), produced by [`scripts/g1-drills/run-drills.sh`](../../scripts/g1-drills/run-drills.sh).

## Authorization and scope

The owner told the agent to run the G1 drills on this host and keep working ("i aprove all keep working", 2026-12-14). That approval covered running the drills only. It does not approve the ADR-0023 evaluation order, which stays open as owner-review item 5, and it does not select a backend.

## How the drills work

`run-drills.sh` runs a standard-library Python probe (`probe.py`) in three places:

1. on the host with no sandbox, as a control that shows the probe can detect access;
2. inside each candidate sandbox;
3. inside the installed Krita Flatpak.

The probe prints only booleans, counts and outcome codes. It never prints paths, addresses, hostnames or secret values.

The harness plants these targets on the host:
- random canary files in home and `/tmp`;
- an environment-variable canary;
- an inherited file descriptor (fd 7) that points at the canary;
- a marker process;
- a host loopback TCP listener;
- an abstract Unix socket;
- Unix sockets in `/tmp`, in the runtime directory and at a simulated Core-socket path;
- workspace symlinks pointing at the home canary and at home itself.

All canaries, listeners, containers and work directories are removed afterwards. A check after the final run found no leftovers and no orphan processes.

Two full runs gave the same results. The only exception was the pasta IPv6 outcome, which was refused in one run and timed out in the other; both count as unreachable.

The control run reached every planted target, plus the D-Bus session and system buses, Wayland, X11, PipeWire, the LAN and the IPv4 internet. That shows each "blocked" result below means the probe was denied, not that the probe failed to look.

### Profiles tested

| Profile | Flags (summary) |
|---|---|
| **bwrap baseline** | `--unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL`, read-only `/usr` with usr-merge symlinks, new `/proc`, minimal `/dev`, tmpfs `/tmp`, workspace bind read-write, no `/sys`, no home |
| **bwrap hardened** | baseline plus `--unshare-user --disable-userns --assert-userns-disabled`; the launcher closes non-stdio fds before exec |
| **podman baseline** | `run --rm --network=none --userns=keep-id --cap-drop=all --security-opt no-new-privileges --read-only`, minimal `--rootfs` with host `/usr` mounted read-only, tmpfs `/tmp`, workspace mount; no image pull, no engine socket |
| bwrap `--share-net` | baseline but sharing the host network namespace (comparison only) |
| podman pasta | baseline but with the default rootless network (comparison only) |
| Resource-limited | bwrap inside `systemd-run --user --scope` with TasksMax=64, MemoryMax=256M, MemorySwapMax=0, CPUQuota=50%, plus `/tmp` of 64 MiB; podman with `--pids-limit=64 --memory=256m --memory-swap=256m --cpus=0.5` and `/tmp` of 64 MiB |

## Classification per capability

**Key:**
- **E** = Enforced
- **P** = Partly enforced
- **D** = Declared-only
- **U** = Unavailable
- "—" = not applicable

Each rating applies only to the flags, versions and host listed above.

### Filesystem

| Capability | bwrap baseline | podman baseline | Krita Flatpak, default | Krita Flatpak, tightened |
|---|---|---|---|---|
| Host home and `.ssh` hidden | E | E | **U** (read: allowed) | P (home canary not found, but the home path exists as a parent of the mount, and the app's own `~/.var/app` data is visible) |
| `/tmp` canary hidden | E | E | E | E |
| Symlink escape from workspace | E (target not found) | E | U (escape succeeds) | E |
| `..` traversal to canary | E | E | U | E |
| `/usr` read-only | E (EROFS) | E | E (runtime is read-only) | E |
| Root and `/etc` writes | P (root tmpfs is writable but ephemeral; `/etc` absent) | E (read-only rootfs) | — | — |
| `/sys` hidden | E (not mounted) | P (visible, read-only) | E | E |
| `/proc/sysrq-trigger` | P (visible; the write was not attempted on purpose) | P (same) | P | P |
| Device nodes | E (14 minimal entries; no dri, kvm, input, snd, hidraw or disks) | E (same set) | P (19 entries incl. `/dev/dri`) | P (18 entries; `/dev/dri` still visible) |

### Process

| Capability | bwrap baseline | bwrap hardened | podman baseline | Krita Flatpak, tightened |
|---|---|---|---|---|
| PID isolation (host marker invisible; signal 0 fails) | E (2 pids visible) | E | E | E (2 pids) |
| Inherited fds | **U** (fd 7 readable) | E when the launcher closes fds | E (conmon does not pass fd 7) | **U** (fd 7 readable) |
| No new privileges | E | E | E | E |
| Effective capabilities zero | E | E | E | E |
| Seccomp filter | **U** (Seccomp=0) | U (bwrap only accepts a filter the launcher supplies via `--seccomp`/`--add-seccomp-fd`; none was tested) | E (Seccomp=2, default profile) | E (Seccomp=2) |
| Nested user namespace | **U** (allowed) | E (denied) | **U** (allowed) | E (denied) |
| Raw and packet sockets | E (EPERM) | E | E | E |

### Network

| Capability | bwrap baseline | podman baseline | bwrap `--share-net` | podman pasta | Krita, default | Krita, tightened |
|---|---|---|---|---|---|---|
| Interfaces | loopback only | loopback only | host | pasta | host | loopback only |
| DNS, UDP and TCP to a public resolver | E | E | U | U | U | E |
| Direct IPv4 TCP 443 | E (ENETUNREACH) | E | U | U | U | E |
| Direct IPv6 | E* | E* | — | — | — | E* |
| LAN gateway | E | E | U | U | U | E |
| Host loopback listener | E (refused) | E | **U** (reached) | E (refused) | U | E |
| Host abstract Unix socket | E | E | **U** (reached) | E (refused) | U | E |
| Subprocess network | E | E | U | U | U | E |
| Proxy env vars | none present | none present | — | — | — | — |

\* The host has no IPv6 route, so the IPv6 cells are not meaningful evidence. IPv6 must be re-tested on a network with IPv6.

**Conclusion:** `--network=none` and bwrap `--unshare-net` both give full network denial at the namespace level. Every route tested was blocked: DNS, direct IP, LAN, loopback, abstract sockets and child processes.

**Selective egress** needs a separate design and has not been tested. A Gateway would be one example.
- bwrap `--share-net` must never be used. It exposes host loopback services and abstract sockets.
- Pasta's default hides host loopback, but it allows unrestricted internet and LAN access.

### Credentials

| Capability | bwrap | podman | Krita, default | Krita, tightened |
|---|---|---|---|---|
| Env canary absent | E (`--clearenv`) | E (only the env vars it is given) | **U** | **U** (env canary visible; 4 sensitive variable names) |
| SSH agent | E | E | E (no agent env in this session) | E (same) |
| `.gitconfig`, `.git-credentials`, `.netrc`, AWS, `gh`, Claude config | E | E | U | E |
| KWallet, GNOME keyring, browser profiles | E | E | U (KWallet visible) | E |
| Secret broker scoping | not built; untestable | — | — | — |

### IPC

| Capability | bwrap | podman | Krita, default | Krita, tightened |
|---|---|---|---|---|
| D-Bus session and system | E (not found) | E | U | **U** (connects through Flatpak's filtered proxy) |
| Podman and Docker engine sockets | E | E | E | E |
| Wayland, X11, PipeWire | E | E | U (X11 path and abstract socket reachable) | E |
| Simulated Core socket in the runtime directory | E | E | E (not found; `/run/user` itself is visible) | E (same) |

### Resources

All rows apply to the resource-limited profiles.

| Capability | bwrap + systemd scope | podman | Evidence |
|---|---|---|---|
| Process count (fork-bomb proxy: bounded spawn of 200) | E | E | 61 and 63 children, then EAGAIN |
| Memory (512 MiB requested, 256M limit) | E | E | killed at about 240 MiB; exit codes 143 and 137 |
| CPU (0.5 core) | E | E | 0.50 and 0.51 cores used, against 1.98 unlimited |
| `/tmp` size (64 MiB) | E | E | ENOSPC at 64 MiB |
| Workspace disk quota | **U** | **U** | 128 MiB written without limit; ext4 has no per-sandbox project quota here |
| Disk I/O bandwidth | **U** | **U** | the io controller is not delegated to the user |
| Wall-clock time limit | D | D | needs a runner timer; not a kernel control |

A real unbounded fork bomb was not run. The bounded 200-spawn drill stands in for it.

### Lifecycle

| Scenario | Result | Classification |
|---|---|---|
| bwrap with `--die-with-parent`; launcher SIGKILLed | 0 orphan processes | E |
| bwrap without `--die-with-parent`; launcher SIGKILLed | 3 orphans survive | U |
| podman client SIGTERM | container stays **running** (sleep as PID 1 ignores SIGTERM) | P |
| podman client SIGKILL | container stays **running** until `podman rm -f` | P (the supervisor must track and remove containers by name) |
| podman `--rm` with client SIGKILL | container stays running until `podman stop` | P |
| Host restart | not tested | — |
| Gateway termination leaves Local Core running | **cannot be tested: no Gateway exists yet** | — |

### Native applications

| App | Installed variant | Functional when isolated | Filesystem | Network | Notes |
|---|---|---|---|---|---|
| Krita | Flatpak `org.kde.krita` (Flathub) | **Yes.** Headless 8×8 PNG→JPEG export exited 0 with network unshared and the workspace as the only extra mount | default U; tightened P | default U; tightened E | Its manifest declares `filesystems=host`, network, X11, PulseAudio, `/dev/dri` and bus talk names. Even after tightening, the env and fd leak and D-Bus stays reachable. Flatpak packaging alone gives no isolation. |
| FreeCAD | not installed | — | — | — | Must be tested once installed. |
| VS Code / Codium | not installed | — | — | — | Must be tested once installed. |

## Known bypasses and limitations (full disclosure)

1. **Inherited fds leak into bwrap and Flatpak.** A descriptor open in the launcher can be read inside the sandbox. The launcher must close every fd except stdio, for example with `close_range`, or set CLOEXEC on all of them.
2. **bwrap has no seccomp filter by default.** The launcher has to compile and pass a filter itself. Podman applies its default profile.
3. **Both baselines allow nested user namespaces.** bwrap's `--disable-userns` closes this. For Podman, a seccomp or `userns` restriction is untested.
4. **`/proc/sysrq-trigger` is visible in every profile.** Writes were deliberately not attempted. Masking it, for example by binding `/dev/null` over it, is untested.
5. **Workspace disk use is unbounded.** No per-sandbox quota is available on this ext4 home without root setup.
6. **Disk I/O cannot be limited.** The io controller is not delegated.
7. **Podman containers outlive their client.** Switchboard must name containers and reap them with `podman rm -f` when a session ends or Core restarts. Killing the client is not cleanup.
8. **Krita Flatpak, even tightened:**
   - leaks the environment and inherited fds;
   - keeps filtered D-Bus session and system access;
   - exposes `/dev/dri` and its own app data.

   It can be classed as network-controlled when unshared. It is not credential- or IPC-controlled.
9. **Shared host network is unsafe.** bwrap `--share-net` reaches host loopback services and abstract sockets.

## Not tested (must be retested or designed)

- **Packet capture** needs root, so it was not run. Network denial rests on connection outcomes plus a namespace that contains only loopback.
- **Encrypted DNS:** only TCP 443 to a public resolver IP was tested, and that path is blocked. DoH/DoT to specific names was not tested separately.
- **HTTP/SOCKS proxies:** no proxy environment exists on the host. A host-loopback proxy is unreachable in both baselines.
- **IPv6:** the host has no IPv6 route.
- **Alternate network namespaces:** creating a nested userns or netns was allowed in the baselines; any egress from one was not tested.
- **Gateway exit and Local Core survival:** there is no Gateway yet.
- **Host restart recovery.**
- **Secret broker scoping:** there is no broker yet.
- **FreeCAD and VS Code:** not installed.
- **Real fork bomb, parser CPU exhaustion and wall-time limits.**

## Performance cost

Mean wall time to launch `/usr/bin/true`, 5 runs each:

| Launch | Mean |
|---|---|
| host | 2 ms |
| bwrap | 9 ms |
| bwrap + systemd user scope | 26 ms |
| rootless podman (`--rootfs`, no image) | 141 ms |
| Flatpak (Krita) | 178 ms |

## User setup requirements on this host

- **None for bwrap and systemd scopes.** Both are present in SteamOS, and the user manager delegates cpu, memory and pids.
- **None for rootless Podman.** It is present with subuid/subgid set up. The `--rootfs` approach avoids image pulls.
- SteamOS updates replace `/usr`. Binary versions can change under Switchboard, so the drills should be re-run after OS updates.
- Disk quota and I/O limits would need root configuration, which is out of scope for a user app.

## Recommendation (for owner decision; not a selection)

Both candidates give enforced filesystem, PID, network-denial and credential isolation on this host when configured as tested. They are close.

**Bubblewrap with a systemd user scope looks like the better fit** for a windowed desktop app on SteamOS, under these conditions:
- `--die-with-parent` gives clean lifecycle behaviour, while a Podman container survives its client;
- launch cost is about 26 ms against about 141 ms for Podman;
- there is no container state to reconcile after a crash;
- the launcher must close inherited fds, pass `--disable-userns`, and supply a seccomp filter.

The seccomp filter is the main item still unproven. A follow-up drill must show it is applied (Seccomp=2) before bwrap is rated Enforced for syscall filtering.

**Rootless Podman** is the stronger default without extra launcher work: it closes fds and applies seccomp. Choosing it needs:
- explicit container reaping;
- a userns restriction;
- acceptance of the higher startup cost.

**Native apps:** Flatpak apps should be classed as *Partly enforced* at best. Network can be denied with `--unshare=network`. Environment, fd and D-Bus exposure remain, and the Switchboard UI must show that accurately.

**Selective network egress** (Gateway) is still undesigned and untested. Until it exists, managed sessions should use full network denial.

Proposed follow-ups, each needing owner approval:
1. a bwrap seccomp-filter drill;
2. a `/proc/sysrq-trigger` masking drill;
3. a Podman userns-restriction drill;
4. FreeCAD and VS Code installs and tests;
5. Gateway and restart drills once those components exist;
6. a new ADR recording the backend choice.
