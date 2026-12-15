# G1 feasibility results — Steam Deck target host

**Status:** Evidence recorded. The backend is selected in [ADR-0028](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md), accepted 2026-12-14, which supersedes ADR-0023. Sections written before that date are kept as written.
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
| **bwrap hardened + filter** (follow-up) | hardened plus `--seccomp` with the filter from `scripts/g1-drills/seccomp_filter.py` and `--ro-bind /dev/null /proc/sysrq-trigger`; also run inside a systemd user scope |
| **bwrap hardened + allow list** (second follow-up) | hardened plus `--seccomp` with the allow-list BPF from `scripts/g1-drills/seccomp_allowlist.py`, plus the sysrq mask |
| **podman + allow list** (second follow-up) | baseline plus `--security-opt seccomp=` the allow-list JSON from the same script, plus the sysrq mask |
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
| `/proc/sysrq-trigger` | E (visible, but opening it for write fails with EACCES because of host file permissions; no write was attempted) | E (same; with the follow-up mask it is `/dev/null`) | E (same EACCES; `/dev/null` with a mask mount) | E (visible; opening for write fails with EACCES in default and tightened modes, eighth follow-up; Flatpak has no mask option) |
| Device nodes | E (14 minimal entries; no dri, kvm, input, snd, hidraw or disks) | E (same set) | P (19 entries incl. `/dev/dri`) | P (18 entries; `/dev/dri` still visible) |

### Process

| Capability | bwrap baseline | bwrap hardened | podman baseline | Krita Flatpak, tightened |
|---|---|---|---|---|
| PID isolation (host marker invisible; signal 0 fails) | E (2 pids visible) | E | E | E (2 pids) |
| Inherited fds | **U** (fd 7 readable) | E when the launcher closes fds | E (conmon does not pass fd 7) | **U** (fd 7 readable) |
| No new privileges | E | E | E | E |
| Effective capabilities zero | E | E | E | E |
| Seccomp filter | **U** (Seccomp=0) | U without a filter; **E with the deny-list or allow-list filter** (Seccomp=2; every targeted call blocked, see the follow-up sections) | P with the default profile (blocks bpf, perf, add_key, userfaultfd, io_uring but allows keyctl, ptrace, process_vm_readv, personality, x32 ABI); **E with the custom allow-list profile** | E (Seccomp=2) |
| Nested user namespace | **U** (allowed) | E (denied; also denied by the filter) | **U** by default (`--sysctl user.max_user_namespaces=0` is rejected by Podman); **E with the custom allow-list profile** (unshare and clone with NEWUSER denied) | E (denied) |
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
2. **bwrap has no seccomp filter by default.** The launcher has to compile and pass a filter itself. The follow-up drills proved two candidate filters work (Seccomp=2, targeted calls blocked, common tooling unaffected): the first deny list, and an allow list derived from Podman's default profile. Remaining limits:
   - the first deny list allows `io_uring_setup`, and Node.js 26 really does open a ring inside the sandbox under it (third follow-up); the `--deny-io-uring` variant and the allow list both block it, and Node falls back cleanly;
   - both filters force `clone3` to ENOSYS, which breaks any program that has no `clone` fallback;
   - the allow list inherits Podman's choices for the ~290 calls it allows; it has not been reviewed call by call;
   - real workloads (Node.js, npm, Go vet/build/test, git, ripgrep) passed under both filters in the third follow-up, but no agent CLI or database was tried.

   Podman's default profile is weaker on this host: it allows keyctl, ptrace, process_vm_readv, personality, nested userns and the x32 ABI. It does block io_uring.
3. **Both baselines allow nested user namespaces.** bwrap's `--disable-userns` closes this, and the follow-up filter blocks it a second time. For Podman, `--sysctl user.max_user_namespaces=0` is rejected by Podman itself (exit 125, "sysctl is not allowed"). The second follow-up drill showed a custom seccomp JSON profile does close it: Podman started normally and unshare and clone with NEWUSER were denied.
4. **`/proc/sysrq-trigger` is visible in every unmasked profile.** Opening it for write fails with EACCES everywhere, including the unsandboxed control, so the host's file permissions are what protect it. No write was ever attempted. A `/dev/null` bind over it works in both bwrap and Podman and is cheap defence in depth. The Krita Flatpak was re-tested in the eighth follow-up: same EACCES, no mask, and `flatpak run` offers no way to add one.
5. **Workspace disk use is unbounded.** No per-sandbox quota is available on this ext4 home without root setup.
6. **Disk I/O cannot be limited.** The io controller is not delegated.
7. **Podman containers outlive their client.** Switchboard must name containers and reap them with `podman rm -f` when a session ends or Core restarts. Killing the client is not cleanup.
8. **Krita Flatpak, even tightened:**
   - leaks the environment and inherited fds;
   - keeps filtered D-Bus session and system access;
   - exposes `/dev/dri` and its own app data.

   It can be classed as network-controlled when unshared. It is not credential- or IPC-controlled.

   The eighth follow-up added three gaps that break ADR-0028 duties: the sandboxed process leaves the launcher's systemd scope for Flatpak's own app scope, so the scope's limits do not apply; Flatpak's seccomp filter allows io_uring; and there is no new session. Mitigations measured there: close fds and use `env -i` plus `--clear-env` on the launcher side, stack an io_uring-deny filter before `flatpak run`, cap the app scope with `set-property` after launch, and pass `--die-with-parent`.
9. **Shared host network is unsafe.** bwrap `--share-net` reaches host loopback services and abstract sockets.

## Not tested (must be retested or designed)

- **Packet capture** needs root, so it was not run. Network denial rests on connection outcomes plus a namespace that contains only loopback.
- **Encrypted DNS:** only TCP 443 to a public resolver IP was tested, and that path is blocked. DoH/DoT to specific names was not tested separately.
- **HTTP/SOCKS proxies:** no proxy environment exists on the host. A host-loopback proxy is unreachable in both baselines.
- **IPv6:** the host has no IPv6 route.
- **Alternate network namespaces:** creating a nested userns or netns was allowed in the baselines; any egress from one was not tested.
- **Seccomp filters on agent CLIs and databases:** the third follow-up ran Node.js (including its io_uring path), npm offline, Go vet/build/test, git and ripgrep under every filter. No agent CLI, database or networked package install was tried, and nothing ran longer than about 25 seconds.
- **A call-by-call review of the allow list:** now drafted in [the review](g1-seccomp-allowlist-review.md) and drilled in the fourth follow-up. The owner signed off on its flagged items on 2026-12-14.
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

## Owner decisions (2026-12-14, in conversation)

- **Backend:** Bubblewrap with a systemd user scope.
- **io_uring:** blocked.
- **Filter:** the allow list is the starting filter, reviewed call by call. The owner signs off on the flagged items.

These choices are recorded in [ADR-0028](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md), which the owner **accepted** on 2026-12-14 together with every sign-off item in the allow-list review. ADR-0023 is superseded. The recommendation below is kept as written before the decision.

## Recommendation (for owner decision; not a selection)

Both candidates give enforced filesystem, PID, network-denial and credential isolation on this host when configured as tested. They are close.

**Bubblewrap with a systemd user scope looks like the better fit** for a windowed desktop app on SteamOS, under these conditions:
- `--die-with-parent` gives clean lifecycle behaviour, while a Podman container survives its client;
- launch cost is about 26 ms against about 141 ms for Podman;
- there is no container state to reconcile after a crash;
- the launcher must close inherited fds, pass `--disable-userns`, supply the seccomp filter, and mask `/proc/sysrq-trigger`.

The follow-up drills (below) proved a filter is applied and effective on this host, so the seccomp gap that made Podman look stronger is closed. An allow-list version also works and blocks io_uring. Which filter to ship, and whether io_uring is denied, are owner decisions.

**Rootless Podman** needs less launcher work: it closes fds and applies a default seccomp profile, though that profile proved weaker than the follow-up filter. Choosing it needs:
- explicit container reaping;
- a custom seccomp JSON profile for the userns restriction, which `--sysctl` cannot provide (the drill's allow-list profile works);
- acceptance of the higher startup cost.

**Native apps:** Flatpak apps should be classed as *Partly enforced* at best. Network can be denied with `--unshare=network`. Environment, fd and D-Bus exposure remain, and the Switchboard UI must show that accurately.

**Selective network egress** (Gateway) is still undesigned and untested. Until it exists, managed sessions should use full network denial.

Proposed follow-ups, each needing owner approval:
1. ~~a bwrap seccomp-filter drill~~ — done, see below;
2. ~~a `/proc/sysrq-trigger` masking drill~~ — done, see below;
3. ~~a Podman userns-restriction drill~~ — done: `--sysctl` is rejected, a custom seccomp JSON profile works;
4. ~~an allow-list version of the filter, and io_uring drills~~ — done, see below; io_uring is blocked (owner decision), and the allow-list review is drafted and drilled (fourth follow-up), and signed off by the owner;
5. ~~real workloads under the filters~~ — done, see the third follow-up below; agent CLIs and databases remain;
6. FreeCAD and VS Code installs and tests;
7. Gateway and restart drills once those components exist;
8. ~~a new ADR recording the backend choice~~ — ADR-0028, accepted 2026-12-14;
9. agent CLI and database runs under the trimmed filter — SQLite done in the fifth follow-up; agent CLIs remain;
10. ~~launcher regression drills for each ADR-0028 launcher duty~~ — done: RLIMIT pins in the fifth follow-up, every other duty in the sixth, each with a negative control. These need porting into the Go launcher's test suite when it exists.

## Follow-up drills: seccomp filter, sysrq mask, nested userns

Run on the same host on 2026-12-14 under the owner's drill approval. Script: `scripts/g1-drills/run-followups.sh`. Evidence: `evidence/g1/g1-followup-seccomp-steamdeck-2026-12-14.txt`. The probe mode is `probe.py syscalls`. Calls that could change the host run in forked children, and `/proc/sysrq-trigger` is only opened, never written.

The filter is built by `scripts/g1-drills/seccomp_filter.py` with the host's libseccomp through Python ctypes, because the host has no compiler. It is 44 rules and 512 bytes of BPF. It returns EPERM for 40 calls (namespaces and mounts, ptrace and cross-process memory, kernel keyrings, bpf, perf, userfaultfd, module and kexec calls, file handles, personality and others), ENOSYS for `clone3` so libc falls back to `clone`, EPERM for `clone` with `CLONE_NEWUSER`, and EPERM for the `TIOCSTI` ioctl. Calls from a foreign ABI such as x32 kill the process.

| Probe | host control | bwrap hardened, no filter | bwrap hardened + filter | podman default profile |
|---|---|---|---|---|
| Seccomp mode | 0 | 0 | **2** | 2 |
| unshare / clone with NEWUSER | allowed | denied | denied | allowed |
| clone3 | EINVAL (reached kernel) | EINVAL | **ENOSYS** | EINVAL |
| keyctl / add_key | allowed | allowed | **EPERM** | allowed / denied |
| ptrace(TRACEME) / process_vm_readv | allowed | allowed | **EPERM** | allowed |
| bpf / perf_event_open | reached kernel | reached kernel | **EPERM** | EPERM |
| userfaultfd | allowed | allowed | **EPERM** | denied |
| name_to_handle_at | reached kernel | reached kernel | **EPERM** | reached kernel |
| personality | allowed | allowed | **EPERM** | allowed |
| x32 ABI syscall | allowed | allowed | **killed (SIGSYS)** | allowed |
| TIOCSTI on own pty | EIO (kernel disables it) | EIO | **EPERM** | EIO |
| mount tmpfs | denied | denied | denied | denied |
| `/proc/sysrq-trigger` open for write | EACCES | EACCES | **masked (`/dev/null`)** | EACCES; masked with a mount |
| subprocess / threads | work | work | work | work |

The filter profile gave the same results inside a systemd user scope. Under it, `git init` and commit, Python multiprocessing, a shell pipeline, tar with gzip, and `timeout` sending a signal all worked.

Podman rejected `--sysctl user.max_user_namespaces=0` with exit 125 before starting the container.

## Second follow-up drills: io_uring and allow-list seccomp

Run on the same host on 2026-12-14 under the owner's drill approval. Script: `scripts/g1-drills/run-followups2.sh`. Evidence: `evidence/g1/g1-followup2-io-uring-allowlist-steamdeck-2026-12-14.txt`. The stderr log was empty.

**io_uring.** The host has `kernel.io_uring_disabled=0`, so any process can create a ring. The probe calls `io_uring_setup` with one entry and closes the fd at once. io_uring operations are not checked by seccomp per operation, so a ring is a way around a filter's argument checks.
- `seccomp_filter.py --deny-io-uring` adds EPERM for `io_uring_setup`, `io_uring_enter` and `io_uring_register` (47 rules, 536 bytes).

**Allow list.** `scripts/g1-drills/seccomp_allowlist.py` reads the host's Podman default profile and resolves it for x86_64 with no capabilities, which matches both sandboxes. It then:
- removes and returns EPERM for 24 calls Podman allows (namespaces and mounts, ptrace, cross-process memory, keyrings, personality, userfaultfd, syslog, file handles, fanotify);
- allows `clone` only when `CLONE_NEWUSER` is clear and leaves `clone3` at ENOSYS;
- keeps io_uring out (Podman's profile never lists it);
- returns ENOSYS for anything else.

The result is 293 plain allows plus two argument-checked `socket` rules. It is written as BPF (2760 bytes) for bwrap and as an OCI JSON profile for Podman. The JSON lists only the native architecture.

| Probe | host control | bwrap + deny list | bwrap + deny list + io_uring deny | bwrap + allow list | podman default | podman + allow list |
|---|---|---|---|---|---|---|
| io_uring_setup | allowed | **allowed** | EPERM | ENOSYS | ENOSYS | ENOSYS |
| unshare / clone with NEWUSER | allowed | denied | denied | denied | **allowed** | denied |
| clone3 | EINVAL | ENOSYS | ENOSYS | ENOSYS | EINVAL | ENOSYS |
| keyctl / ptrace / process_vm_readv | allowed | EPERM | EPERM | EPERM | **allowed** | EPERM |
| bpf / perf_event_open | reached kernel | EPERM | EPERM | ENOSYS | EPERM | ENOSYS |
| personality | allowed | EPERM | EPERM | EPERM | **allowed** | EPERM |
| x32 ABI syscall | allowed | killed | killed | killed | **allowed** | killed (SIGSYS) |
| `/proc/sysrq-trigger` | EACCES | masked | masked | masked | masked | masked |
| subprocess / threads | work | work | work | work | work | work |
| seven functional checks | — | (first drill: 5 of 5) | 7 of 7 ok | 7 of 7 ok | 7 of 7 ok | 7 of 7 ok |

The functional checks are: git init and commit, Python multiprocessing, a shell pipeline, tar with gzip, `timeout` sending a signal, Python asyncio, and a Unix socketpair.

Podman started and ran normally with the custom profile, so the runtime's own setup is not blocked by it. With the custom profile Podman matches the bwrap allow-list results on every probe. This closes the userns gap that `--sysctl` could not.

## Third follow-up drill: real workloads under each filter

Run on the same host on 2026-12-14 under the owner's drill approval. Scripts: `scripts/g1-drills/run-followups3.sh`, which runs `workloads.sh` and `node_workload.js` inside each sandbox. Evidence: `evidence/g1/g1-followup3-workloads-steamdeck-2026-12-14.txt`. The stderr log of the recorded run was empty.

Node.js 26.14, npm 11.21, Go 1.27.5, git 2.55 and ripgrep 15.2 ran with no network access beyond loopback. Node and Go were bound read-only at `/opt/node` and `/opt/go`. Go used `GOPROXY=off` and npm ran offline. The repository was passed in as a git bundle.

Each profile ran:
- **Node.js:** a burst of 300 parallel file writes, reads, stats and unlinks; an 8 MiB stream copy; `fs.watch`; `child_process` exec and spawn; `worker_threads`; a loopback HTTP server and client; crypto `scrypt`. It also checked whether libuv held an io_uring fd, both by default and with `UV_USE_IO_URING=1`.
- **npm:** `--version`, `init`, `pack`, `run`.
- **git and ripgrep:** clone from the bundle, `fsck`, `log`, `grep`, `rg`.
- **Go, on this repository:** `go vet`, `go build`, and `go test` (also with `-p 4 -cpu 1,4`).

| Workload | bwrap, no filter | bwrap + deny list | bwrap + deny list + io_uring deny | bwrap + allow list | podman default | podman + allow list |
|---|---|---|---|---|---|---|
| Node checks (8) | 8 ok | 8 ok | 8 ok | 8 ok | 8 ok | 8 ok |
| Node holds an io_uring fd | **yes** | **yes** | no (EPERM, fell back) | no (ENOSYS, fell back) | no | no |
| npm (4) | 4 ok | 4 ok | 4 ok | 4 ok | 4 ok | 4 ok |
| git + rg (5) | 5 ok | 5 ok | 5 ok | 5 ok | 5 ok | 5 ok |
| Go version, vet, build, test, parallel test (5) | 5 ok; 12 of 12 packages pass | same | same | same | same | same |
| wall time | ~23 s | ~23 s | ~23 s | ~23 s | ~24 s | ~24 s |

Findings:
- **Node.js uses io_uring by default on this host**, even without `UV_USE_IO_URING=1`. Under the first deny list it opens a ring inside the sandbox, so bypass 2 is real for ordinary agent tooling, not only for exotic programs. When io_uring is denied, whether with EPERM or ENOSYS, libuv falls back to its thread pool and every check still passes. No timing difference was visible at this scale.
- **Go's `os/exec` and runtime work with `clone3` forced to ENOSYS** and with `clone` argument-checked; `go test` builds and executes test binaries from `/tmp`.
- **Podman's default `--tmpfs /tmp` is unusable here.** With `--rootfs` and `--userns=keep-id`, the tmpfs is mounted mode 755 and owned by the container root, so the non-root user cannot write to it. The first attempt failed this way under both Podman profiles, before any seccomp effect. The recorded run uses `--tmpfs /tmp:rw,mode=1777,exec,nosuid,nodev`, and a Podman launcher must set the mode explicitly. `exec` was added because `go test` runs binaries from `/tmp`; the default `noexec` was not tested separately.

This is host enforcement evidence plus functional evidence. No unit tests were involved.

## Fourth follow-up drill: reviewed allow list

Run on the same host on 2026-12-14 under the owner's drill approval. Script: `scripts/g1-drills/run-followups4.sh`, bwrap only. Evidence: `evidence/g1/g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt`. The stderr log was empty. Podman's default profile on the host was read only as source data; Podman was not run.

The trimmed filter (`seccomp_allowlist.py --trim`, 4656 bytes of BPF) applies the candidates from the [call-by-call review](g1-seccomp-allowlist-review.md):
- it removes 9 calls, which then get ENOSYS;
- it returns EPERM for TIOCSTI and TIOCLINUX;
- it allows `socket` only for unix, inet, inet6 and netlink minus audit, and other families get EAFNOSUPPORT.

The probe's `trimcheck` mode ran each check in a forked child. Sockets were created and closed at once; ioctls ran on a pty the probe owns.

| Check | bwrap, no filter | bwrap + allow list | bwrap + trimmed list |
|---|---|---|---|
| modify_ldt / memfd_secret | allowed | allowed | **ENOSYS** |
| reboot | EPERM | EPERM | ENOSYS |
| fanotify_mark / remap_file_pages | EINVAL | EINVAL | ENOSYS |
| TIOCSTI (also with high bits set) | EIO (host sysctl) | EIO (host sysctl) | **EPERM** |
| TIOCLINUX | ENOTTY | ENOTTY | **EPERM** |
| TIOCGWINSZ, FIONREAD | allowed | allowed | allowed |
| socket unix / inet / inet6 / netlink route | allowed | allowed | allowed |
| socket netlink audit | EPROTONOSUPPORT | ENOSYS | **EPERM** |
| socket netlink audit, protocol with high bits | EPROTONOSUPPORT | **EPROTONOSUPPORT (reached kernel)** | **EPERM** |
| socket alg / vsock | allowed | allowed | **EAFNOSUPPORT** |
| socket key / packet / xdp | EPERM | EPERM | EAFNOSUPPORT |
| Node holds an io_uring fd | yes | no | no |
| Node (8), npm (4), git + rg (5), Go (5; 12 of 12 packages) | all ok | all ok | all ok |
| wall time | ~23 s | ~23 s | ~24 s |

Findings:
- **libseccomp 2.6.0 silently drops a conditional rule for a call that already has an unconditional rule**, whatever the action and in either order, and still returns success. The first trimmed run showed it: TIOCSTI still reached the kernel. The builder now writes "allow except X" as masked-equal complement rules and refuses to mix the two kinds.
- **The base allow list never blocked TIOCSTI.** The EIO comes from the host's `legacy_tiocsti=0`.
- **seccomp compares 64-bit arguments, but the kernel truncates int arguments to 32 bits.** Podman's default netlink rule (`protocol != NETLINK_AUDIT`) can be bypassed by setting high bits. The call reached the kernel under the base allow list and failed only because this kernel lacks audit. The trimmed filter masks to 32 bits. The ioctl rule does the same, and the high-bit TIOCSTI probe confirms it.
- None of the trims, the ioctl rule or the socket restriction affected any workload.

## Fifth follow-up drill: RLIMIT pins and SQLite (after ADR-0028 acceptance)

Run on 2026-12-14 with the accepted configuration: bwrap hardened, the trimmed allow list, and a transient systemd user scope. The pins were set with `prlimit` just before bwrap, as the launcher would set them before exec. The MEMLOCK value of 64 KiB is a drill candidate, not a product decision. Evidence: [evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt](../../evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt). Script: `scripts/g1-drills/run-followups5.sh`.

| Check | Host, unsandboxed | Sandbox, inherited limits | Sandbox with pins |
| --- | --- | --- | --- |
| RLIMIT_RTPRIO soft/hard | 0/0 | 0/0 | 0/0 |
| RLIMIT_NICE soft/hard | 0/28 | 0/28 | 0/0 |
| RLIMIT_MEMLOCK soft/hard | 8 MiB/8 MiB | 8 MiB/8 MiB | 64 KiB/64 KiB |
| SCHED_FIFO / SCHED_RR | EPERM | EPERM | EPERM |
| setpriority -5 | EPERM | EPERM | EPERM |
| setpriority +5 | allowed | allowed | allowed |
| raise soft NICE to hard, then lower nice | **reaches nice -8** | **reaches nice -8** | not possible (hard is 0) |
| raise any hard limit | EPERM | EPERM | EPERM |
| mlock 16 KiB / 1 MiB | allowed / allowed | allowed / allowed | allowed / **ENOMEM** |
| mlockall(MCL_CURRENT) | ENOMEM | ENOMEM | ENOMEM |
| Node (8), npm (4), git + rg (5), Go (5; 12 of 12 packages) | — | — | all ok (~49 s at CPUQuota=200%) |
| SQLite: WAL, synchronous=FULL, 50 commits, concurrent reader, FTS5, checkpoint, integrity | — | — | pass (the bwrap-only baseline with no filter also passes) |

Findings:
- **The RLIMIT_NICE pin is needed on this host.** The desktop session hands out a NICE hard limit of 28. Without the pin, a sandboxed process with every other hardening step and the filter can raise its own soft limit and run at nice -8, ahead of the desktop and the Local Core. With the pin it cannot go below nice 0. The pin must set the hard limit as well as the soft limit, because setting only the soft limit leaves this gap open.
- **RLIMIT_RTPRIO is already 0/0 on this host**, so real-time scheduling was refused with or without the pin. The pin guards against hosts or sessions that hand out a non-zero limit.
- **The MEMLOCK pin works and affected no workload.** Node, npm, Go, git, ripgrep and SQLite passed with 64 KiB. Owner decision 2026-12-15: 64 KiB is the product value (ADR-0028).
- **SQLite runs unchanged under the trimmed filter**: WAL, FULL sync, a concurrent reader process, FTS5, checkpoint, integrity check and reopen all passed with zero reader errors. This is a smoke test, not the ADR-0020 durability or crash test.
- Workload wall time was about 49 s, against about 24 s in follow-up 4. This run capped the scope at two CPUs, and follow-up 4 had no scope.

## Sixth follow-up drill: launcher-duty regression checks with negative controls

Run on 2026-12-14 with the accepted configuration (bwrap hardened, trimmed allow list, transient scope, RLIMIT pins). Each ADR-0028 launcher duty (decision items 4 and 6) has a probe. Each negative control removes exactly that one duty and keeps the rest, to show the probe would catch a regression. Evidence: [evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt](../../evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt). Script: `scripts/g1-drills/run-followups6.sh`.

| Duty | Probe | Full config | Negative control (duty removed) | Caught? |
| --- | --- | --- | --- | --- |
| Close inherited fds | fds above 2 | none | launcher fds 7, 8 visible | yes |
| BPF passed by fd | seccomp mode; fd 9 after start | mode 2; fd 9 not visible | no `--seccomp`: mode 0, io_uring allowed | yes |
| io_uring blocked | io_uring_setup | ENOSYS | no filter: allowed | yes |
| No nested user namespaces | unshare(CLONE_NEWUSER) | EPERM | without `--disable-userns`: still EPERM (filter); without the filter: ENOSPC (`--disable-userns`); without both: allowed | yes, two independent layers |
| Mask sysrq | /proc/sysrq-trigger is /dev/null | yes | no | yes |
| New session | session leader inside the pid namespace | yes (sid 1) | no (sid 0, leader outside) | yes |
| Explicit env only | variables beyond PATH, HOME, PWD, LC_CTYPE | 0 | 81, incl. session bus, runtime dir, display | yes |
| No home mount | host home visible | no | `--ro-bind` home: yes | yes |
| No credential sockets | runtime dir; session bus, Wayland, PipeWire, drill socket | not visible | runtime dir bound: all visible and connectable | yes |
| Network: loopback only | interfaces; host loopback port; host abstract socket; external TCP 443 | lo only; refused; refused; ENETUNREACH | `--share-net`: host interfaces, all three allowed | yes |
| RLIMIT pins | hard rtprio/nice/memlock | 0 / 0 / 64 KiB | 0 / 28 / 8 MiB | yes (rtprio already 0 on this host) |
| Die with parent | sandbox processes left after SIGKILL of the parent | 0 of 4 | 3 of 4 survive | yes |
| Scope limits | the sandbox's cgroup, read from the host | run-*.scope; 2 GiB, swap 0, 512 pids, 200000/100000 cpu | not in a scope; all limits `max` | yes |
| Drop capabilities | CapInh/Prm/Eff/Bnd/Amb | all zero | without `--cap-drop ALL`: all still zero | **no observable difference** |

Findings:
- **Every duty is observable from inside or beside the sandbox, and 13 of 14 negative controls flip their probe.** These checks are ready to become launcher regression tests.
- **`--cap-drop ALL` has no observable effect for unprivileged bwrap here.** bwrap already starts the command with an empty capability set inside its user namespace. ADR-0028 should keep the flag as defence in depth (it matters if bwrap is ever setuid or run with capabilities), but a test cannot tell it from its absence on this host.
- **bwrap passes inherited fds straight into the sandbox.** Closing them is the launcher's job, as ADR-0028 already says. bwrap does close the seccomp fd 9 after loading it.
- **The userns block has two layers**: the filter returns EPERM and `--disable-userns` returns ENOSPC. Each holds when the other is removed.
- **`--new-session` is visible as session id 1.** bwrap calls setsid() in its pid-1 init, so the command is not itself a session leader. Without the flag, the leader is outside the pid namespace and getsid reports 0. TIOCSTI was not tested, because the drill had no terminal.
- The allowed environment needs PWD (set by bwrap `--chdir`) and LC_CTYPE (Python's PEP 538 locale coercion, set by the interpreter, not passed in). The Go launcher's allow-list test should expect PWD and no LC_CTYPE.
- Writing the probe turned up two probe bugs, both fixed before this run: the probe's own config fd was counted as a leak, and a "session leader" check that cannot pass under a pid namespace.


## Seventh follow-up drill: agent CLI startup, scope limit enforcement, long session

Run on 2026-12-15 with the accepted configuration. Evidence: [evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt](../../evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt). Script: `scripts/g1-drills/run-followups7.sh`.

**Agent CLI startup.** The already-installed `claude` CLI binary (a native executable) was bound read-only into the sandbox with an empty HOME, no credentials and loopback-only networking. Nothing was installed. Output was classified, never copied.

| Run | Filter | Exit | Result |
| --- | --- | --- | --- |
| `--version` | none / trimmed | 0 / 0 | valid version both times |
| `--help` | trimmed | 0 | usage text |
| `-p "<prompt>"` | none / trimmed | 1 / 1 | "not logged in" both times, in under a second |

No run hit SIGSYS. The CLI starts and reaches its auth check under the trimmed filter, the same as without it. A real agent run needs credentials and network egress, which ADR-0028 routes through the Gateway, so it is not tested here.

**Scope limit enforcement** (each with the scope removed as a negative control):

| Limit | Scoped | Unscoped control | Unit result |
| --- | --- | --- | --- |
| MemoryMax=2G, no swap (ask 3072 MiB) | stopped at 2032 MiB, exit 143 | 2560 of 2560 MiB | oom-kill |
| TasksMax=512 (ask 600 processes) | 509 started, then EAGAIN | 600 started | success |
| CPUQuota=200% (4 busy workers, 10 s) | 2.01 cores | 3.98 cores | success |
| RuntimeMaxSec=5 (hold 30 s) | killed at 5 s, exit 143 | without the property an 8 s hold completes | timeout |

**Long session.** One sandbox repeated the build/test workloads and the SQLite workload for 1217 s: 72 iterations, 1728 checks passed, 0 failed, seccomp mode 2 throughout. The scope's memory peaked at 567 MiB and its pids at 79, with no memory events (high, max, oom all 0). After exit, no scope and no processes were left.

Findings:
- **The scope limits are enforced, not just declared.** Each of the four controls changes the result.
- **Failed scopes are not garbage-collected.** A scope that ends in `oom-kill` or `timeout` stays loaded as `failed` until `systemctl --user reset-failed`. The launcher must record the unit's Result (it says why the session ended) and then reset it, or failed units pile up.
- **An OOM ends the whole session with SIGTERM (143), not SIGKILL.** The kernel kills the largest process, then the scope's default `OOMPolicy=stop` makes systemd stop the unit. The launcher should report the end reason from the unit Result, not from the exit code.
- **`RuntimeMaxSec` works on a transient scope** and is a usable wall-time limit for sessions.
- **Memory stayed well under the limit over 20 minutes** of repeated builds, with no growth trend (last sample 140 MiB).

## Eighth follow-up drill: the Krita Flatpak against the ADR-0028 launcher duties

Run on 2026-12-15. Evidence: [evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt](../../evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt). Script: `scripts/g1-drills/run-followups8.sh`, plus the new `seccomp_stack.py`.

Flatpak runs its own bwrap and seccomp filter. `flatpak run` has no option for a systemd scope, a cgroup or a seccomp filter, so the ADR-0028 bwrap flags cannot be passed. The drill measured what `flatpak run` options give, and whether the launcher's outer layer still holds when it wraps `flatpak run`. That outer layer is the scope, the RLIMIT pins, closed fds and a minimal env. The probe ran with the app's own `python3`.

| Duty | Default | Tightened | Tightened + outer layer | Mitigation measured |
| --- | --- | --- | --- | --- |
| Inherited fds | **leak** (7, 8) | **leak** (7, 8) | 0 | close on the launcher side |
| Environment | 109 vars, 106 unexpected, incl. bus address and USER | 106 / 103 | 31 / 27 (Flatpak adds its own) | `--clear-env` gives the same 31 / 27 |
| Session bus | connects | connects (filtered proxy) | path visible, connect not-found | — |
| Network | full host network | only `lo`; host loopback, abstract socket and external TCP all fail | same | — |
| Home | canary next to the work dir visible | canary hidden (only the bound dir's parents exist) | same | — |
| seccomp / NNP / caps / nested userns | mode 2 / 1 / all zero / denied | same | same | — |
| io_uring | **allowed** | **allowed** | **allowed** | stacked filter: **ENOSYS** |
| sysrq | EACCES, not masked | EACCES, not masked | same | none possible |
| New session | **no** | **no** | **no** | none in `flatpak run` |
| RLIMIT pins | rtprio 0, nice hard 28, memlock 8 MiB | same | pins apply (0 / 0 / 64 KiB) | — |
| Scope placement | — | — | **leaves our scope** for `app-flatpak-org.kde.krita-N.scope` | — |
| Scope MemoryMax=2G (ask 2560 MiB) | — | — | **all 2560 MiB allocated**, unit result success | `set-property` on the app scope 0.29 s after launch: unit result oom-kill, no allocation completed |
| kill -9 the outer process | — | — | **sandbox survives** | `--die-with-parent`: sandbox gone, 0 processes left |
| Headless export (8×8 PNG→JPEG) | — | — | offscreen: exit 1 (Gtk needs a display) | `--socket=x11`: exit 0, valid JPEG, 2.2 s |

Under the tightened profile, Flatpak's own filter gives clone3 ENOSYS, keyctl EPERM, ptrace and add_key denied, bpf EINVAL, perf EPERM, personality EPERM, mount denied, x32 SIGSYS and TIOCSTI EPERM. It allows process_vm_readv, userfaultfd and io_uring. With `seccomp_stack.py` wrapped around `flatpak run`, io_uring_setup returns ENOSYS. Everything else stays the same, Flatpak's own bwrap still starts, and the filter stacks with Flatpak's. The host bwrap is not setuid, so the no_new_privs bit the stacked filter sets does not break it.

Findings:
- **The scope does not contain a Flatpak app.** `flatpak run` moves the sandbox into its own transient app scope. This happened with the session env, with `env -i`, and without a working session bus. The launcher's MemoryMax, TasksMax and CPUQuota therefore do not apply. Capping the app scope with `systemctl --user set-property --runtime` works: the unit ended in oom-kill at 2G. But the limit only applies about 0.3 s after launch, and the drill gave it a 2 s head start. An app that allocates at once can pass the limit before the cap lands.
- **Flatpak allows io_uring,** which goes against the owner's "Block it" decision for sandboxed processes. A launcher-side stacked filter closes the gap without breaking Flatpak.
- **There is no new session.** TIOCSTI is already EPERM under Flatpak's filter, so the main reason for `--new-session` is covered, but the process still shares the launcher's session.
- **Without `--die-with-parent`, killing the launcher leaves the app running.** With it, nothing is left.
- **Headless export needs a display socket.** Krita's Gtk layer exits without one, even with `QT_QPA_PLATFORM=offscreen`. With X11 shared, the tightened profile is otherwise unchanged. Sharing X11 gives the app the X server, which is a known input-snooping and injection channel.
- **sysrq stays protected only by host file permissions,** as in the other unmasked profiles.
- **Flatpak apps can reach "Partly enforced" at most,** and only with launcher work around `flatpak run`: close fds, `env -i`, `--clear-env`, `--die-with-parent`, the stacked io_uring filter, and a post-launch scope cap with a race. Owner decision 2026-12-15: Switchboard keeps Flatpak GUI apps outside the agent sandbox, labelled *Partly enforced*, and does not wrap `flatpak run` (ADR-0028 item 7).

## Post-OS-update regression check

Added on 2026-12-15. ADR-0028 requires the G1 drills to be re-run after each SteamOS update, because an update replaces `/usr` and can change bwrap, systemd and libseccomp. `scripts/g1-drills/post-update-check.sh` does this in one command:

1. It prints the host kernel, bwrap, systemd and libseccomp versions.
2. It re-runs the fourth follow-up (`run-followups4.sh`: the reviewed allow list, the libseccomp silent-drop check and real workloads) and the sixth follow-up (`run-followups6.sh`: the launcher-duty checks with negative controls), with output in a temporary directory.
3. `post_update_compare.py` compares every key=value line with the committed evidence. Timings, byte counts, host env counts and tool versions are shown as information only. Every other key must match. Interface names are redacted to `<if>` before comparison, as in the evidence, so raw names are never printed.
4. It counts failed `run-*` scopes before and after, and fails if the run left any new ones.

The output ends in `RESULT=PASS` (exit 0) or `RESULT=REVIEW` (exit 1). On REVIEW, the lines marked `_DIFF` show what changed. Set `G1_KEEP=1` to keep the raw output. The check takes about two minutes and installs nothing.

Baseline run on 2026-12-15 (kernel 7.2.15, bwrap 0.12.0, systemd 261, libseccomp 2.6.0): `RESULT=PASS`. allowlist_workloads matched 204 keys with 0 diffs, launcher_duties matched 500 keys with 0 diffs, and no new failed scopes were left. The only information lines were wall time, host env counts (84 then 86) and stderr size. The check does not cover the Flatpak drill (eighth follow-up) or the scope-limit drill (seventh follow-up), which need the Krita Flatpak or a long session.
