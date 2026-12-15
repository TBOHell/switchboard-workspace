# ADR-0028 — Bubblewrap with a systemd user scope as the managed sandbox backend

**Status:** Accepted  
**Date:** 2026-12-14  
**Supersedes:** ADR-0023 (evaluation only; G1 drills are complete).
**Related:** ADR-0008; ADR-0023 (superseded); ADR-0024; Sandbox Manager; [G1 feasibility results](../../docs/implementation/g1-feasibility-results.md); [G1 seccomp allow-list review](../../docs/implementation/g1-seccomp-allowlist-review.md).

## Context

ADR-0023 proposed evaluating rootless Podman and then Bubblewrap, and said the final backend needs G1 evidence and a new accepted ADR. G1 drills ran on the Steam Deck target host on 2026-12-14 under the owner's drill-only approval. They covered:
- the baselines;
- three follow-ups: a seccomp deny list with the sysrq mask and the userns restriction; io_uring with an allow list; real workloads;
- a fourth follow-up: the reviewed allow list.

Configured as tested, both candidates enforced filesystem grants, PID isolation, network denial and credential isolation. They differed in four ways:
- **Lifecycle:** bwrap `--die-with-parent` ends the sandbox with its launcher. A Podman container outlives its client and must be reaped.
- **Launch cost:** about 26 ms for bwrap in a systemd user scope, against about 141 ms for rootless Podman with `--rootfs`.
- **State:** bwrap leaves no container state to reconcile after a crash.
- **Launcher work:** bwrap needs the launcher to supply hardening that Podman partly provides. Podman's default seccomp profile proved weaker than the drill filters: it allows user namespaces, `ptrace`, `keyctl`, `personality` and the x32 ABI, and it has a 64-bit compare gap on netlink.

The drills also showed that Node.js opens an io_uring ring by default on this host. io_uring operations bypass seccomp argument checks, and every workload passed with io_uring denied.

## Decision

1. **Backend.** Managed sessions run under Bubblewrap inside a transient systemd user scope. The Sandbox Manager interface stays backend-neutral, so another backend can be added later through a new ADR.
2. **io_uring is blocked.** `io_uring_setup`, `io_uring_enter` and `io_uring_register` return ENOSYS. Runtimes fall back to their thread pools.
3. **Seccomp filter.** The starting filter is the reviewed allow list. Since 2026-12-15 it is kept in the repository as `policy/seccomp/agent-x86_64.json` and compiled by `scripts/seccomp/build_policy.py`; the compiled output is byte-identical to the drill build (`seccomp_allowlist.py --trim`). Its rules:
   - default ENOSYS; foreign ABIs are killed;
   - 283 plain allows;
   - `clone` without `CLONE_NEWUSER`; `clone3` gets ENOSYS;
   - `ioctl` except TIOCSTI and TIOCLINUX;
   - `socket` limited to unix, inet, inet6 and netlink minus audit;
   - EPERM for 24 namespace, mount, tracing, keyring and similar calls.

   The owner signed off on the trims, the socket families and the ioctl rule on 2026-12-14 (see the review's sign-off section).
4. **Launcher duties.** The launcher must:
   - pass `--unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL --unshare-user --disable-userns --assert-userns-disabled`;
   - close every inherited fd except the ones it passes on purpose;
   - supply the seccomp BPF through an fd (`--seccomp`);
   - bind `/dev/null` over `/proc/sysrq-trigger`;
   - set RLIMIT_RTPRIO=0 and RLIMIT_NICE=0, and set RLIMIT_MEMLOCK to 64 KiB (soft and hard; owner decision 2026-12-15);
   - place the process in a systemd user scope with cpu, memory and pids limits;
   - pass only an explicit environment and explicit bind mounts; no home directory mount and no inherited credential sockets.
5. **Filter build rules.** When the product builds its filter:
   - it must refuse to mix unconditional and conditional rules for the same call (libseccomp silently drops the conditional rule);
   - it must compare int-typed arguments on their low 32 bits;
   - both behaviours must be covered by tests that check the resulting filter's behaviour, not only the libseccomp return codes.

   `scripts/seccomp/build_policy.py` follows these rules and `scripts/seccomp/test_policy.py` checks the compiled filter's outcomes in CI. The Go launcher does not build a filter (owner decision 2026-12-15, below): it embeds the committed, digest-pinned BPF, and its loader checks the filter's behaviour, not only its bytes.
6. **Network.** Managed sessions use full network denial (loopback only) until the Gateway is designed and drilled.
7. **Native apps** such as Flatpak are shown as *Partly enforced* at best. This ADR does not cover them. Owner decision 2026-12-15: Flatpak GUI apps stay outside the agent sandbox and are labelled *Partly enforced*; the launcher does not wrap `flatpak run`. The eighth follow-up mitigations are recorded for a later decision if agents need to drive GUI apps. Amended 2026-12-15 by ADR-0029 for agent-operated apps only: the launcher may mount a system Flatpak app's own files folder read-only and run its binary directly; it still never runs `flatpak run`.

## Alternatives

- **Rootless Podman.** It is viable with a custom seccomp JSON profile (the same allow list works), explicit reaping and an explicit `/tmp` mode. It was rejected for its lifecycle behaviour, its launch cost and the container state it leaves after a crash.
- **bwrap with the deny-list filter.** It works, but new kernel calls are allowed by default. The allow list blocks them until they are reviewed.
- **Allowing io_uring.** It would give a small, unmeasured performance gain at the cost of a seccomp bypass path. Rejected by the owner.
- **A VM.** Kept in reserve in case a later threat boundary cannot be met with namespaces.

## Consequences

- The launcher owns hardening that Podman would partly have given. A missed flag weakens isolation without any visible error, so each launcher duty needs a regression drill.
- SteamOS updates replace `/usr`, which can change the bwrap, systemd and libseccomp versions. The G1 drills, including the libseccomp silent-drop check, must be re-run after OS updates. `scripts/g1-drills/post-update-check.sh` does this in one command and compares the results with the committed evidence.
- New kernel calls get ENOSYS until someone adds them to the list. Runtimes that adopt a call without a fallback will break until the list is updated, so ENOSYS hits should be logged during testing.
- Disk quota and I/O limits need root configuration and are not provided.
- Agent CLIs, databases, FreeCAD and VS Code have not run under the filter yet. Each needs a run before it is supported.

## Affected components

Sandbox Manager (launcher, filter builder, scope management), the session status UI (enforcement labels), the G1 drill scripts, and future Gateway integration.

## Evidence

- `evidence/g1/` baseline and follow-up files 1 to 4 for 2026-12-14, Steam Deck target host.
- `scripts/g1-drills/`: the drill scripts, the filter builders and the probe.
- Fifth follow-up (after acceptance): `evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt`. It is the first regression drill for the RLIMIT pin duty. It found that the host's inherited RLIMIT_NICE hard limit (28) lets a fully hardened, filtered process reach nice -8; the pins stop that. Implementation note, not a change to the decision: the pins work only if they set the hard limit as well as the soft limit.
- Sixth follow-up: `evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt`. It is the regression drill for every other launcher duty, each run once fully configured and once with that duty removed as a negative control. 13 of 14 controls change their probe result. Implementation notes, not changes to the decision: bwrap passes inherited file descriptors straight into the sandbox, so the launcher must close or mark close-on-exec every fd except the ones it means to pass. `--cap-drop ALL` has no observable effect for an unprivileged bwrap and is kept as defence in depth. With `--new-session` the sandbox sees session id 1 (bwrap's init calls setsid); the sandbox environment also carries `PWD` (set by bwrap) and, for Python, `LC_CTYPE` (locale coercion).
- Seventh follow-up: `evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt`. The installed agent CLI starts under the trimmed filter (version, help, and a prompt run that stops at its auth check; no SIGSYS). All four scope limits (memory, tasks, CPU, and `RuntimeMaxSec` wall time) are enforced, each shown against a control. A 20-minute session in one sandbox passed 1728 of 1728 workload checks with memory peaking at 567 MiB. Implementation notes, not changes to the decision: a scope that ends in `oom-kill` or `timeout` stays loaded as failed, so the launcher must read the unit Result and then run `reset-failed`; an OOM ends the session with SIGTERM because of the scope's default `OOMPolicy=stop`.
- Eighth follow-up: `evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt`. It tested the installed Krita Flatpak against each launcher duty, with `flatpak run` started inside the ADR-0028 outer layer (scope, RLIMIT pins, cleared environment, closed fds). It confirms item 7: under Flatpak's own bwrap, io_uring is allowed, sysrq is not masked, there is no new session, and the sandbox leaves the launcher's scope for its own `app-flatpak-*.scope`, so `MemoryMax` is not enforced (2560 MiB allocated). Without `--die-with-parent` the sandbox outlives its launcher. Mitigations that worked: closing fds and clearing the environment on the outer side, `flatpak run --clear-env --die-with-parent`, a stacked libseccomp filter that returns ENOSYS for io_uring, and setting the limits on the app scope after launch (applied about 0.3 s after start, which leaves a short window). A headless export needs the X11 socket. The owner then kept Flatpak apps outside the agent sandbox (item 7).

- Launcher host tests: `evidence/sandbox/launcher-host-tests-steamdeck-2026-12-15.txt`. The Go launcher (`Launcher.Run`) ran on the drill host through the chain systemd user scope → `prlimit` pins → `env -i` → bwrap, with the filter on fd 3 from a sealed memfd. Every duty held in the full launch, and each of the 14 negative controls, die-with-parent, the scope limits, `RuntimeMaxSec` (Result `timeout`) and `MemoryMax` (Result `oom-kill`) changed or ended as expected; the failed scopes were gone after the launcher's `reset-failed`. Implementation note: bwrap adds `PWD` to the explicit environment.

- Recovery host tests: `evidence/sandbox/recover-host-tests-steamdeck-2026-12-15.txt`. Each scope records its launcher's pid and process start time in its Description. With the owner alive, `Launcher.Recover` left the scope running. After the launcher was killed (and, with `--die-with-parent` removed, the sandbox outlived it), `Recover` killed the scope and cleared it, while a scope owned by the running test process was left alone. Treating a live owner as dead killed its sandbox, so the owner check is what protects live sandboxes.

- Mount hardening host tests: `evidence/sandbox/hardening-host-tests-steamdeck-2026-12-15.txt`. After the launcher started passing mounts as pinned descriptors (`--bind-fd` / `--ro-bind-fd`) with explicit access modes, a trusted host and writable roots, the whole host suite passed three runs in a row, including a single-file descriptor mount and only fds 0–2 open inside the sandbox. That the pinned descriptor survives a symlink swap, and the new refusals, are unit evidence only.
- Session wiring host tests: `evidence/sandbox/profile-host-tests-steamdeck-2026-12-15.txt`. `Launcher.Startup` ran `Recover` and a canary sandbox before returning a readiness token; with a dead launcher's scope present it killed the scope and reported it to the audit callback, and with the owner alive it left the scope alone. The read-only and research profiles could not write `/work` (EROFS) while the standard profile, the control, wrote the original. The high-risk profile wrote only the throwaway copy, and cleanup removed it. Only research saw more than loopback, and it is labelled *Partly enforced*.
- Research `/etc` list host tests: `evidence/sandbox/research-etc-host-tests-steamdeck-2026-12-15.txt`. Inside a research sandbox `/etc` held only the fixed list; the copies could not be written (EROFS) or replaced; name lookup and a TLS handshake verified against the copied CA bundle worked; the probe held no extra descriptors. The standard profile, the control, saw an empty `/etc` and could not resolve names. No TLS negative control (handshake without the bundle) was run.
- Flatpak application files host tests: `evidence/sandbox/flatpak-app-files-host-tests-steamdeck-2026-12-15.txt`. The installed Chromium's files folder, named by its commit, was mounted read-only at `/app`: the probe listed entries, a write failed with EROFS, and `/var` was absent. The same folder read-write, the `active` link path, the commit folder, `/var/lib/flatpak/app` and `/var/lib/flatpak` were all refused. Running the application from the mount was not part of this test.

Still needed: credentialed agent runs through the Gateway, an audit-log writer, a host reboot drill (transient scopes are not expected to survive a reboot; untested), and Gateway drills.

## Owner approval

The owner approved the following in conversation on 2026-12-14 ("Aprove all keep working"):
1. The backend choice: bwrap plus a systemd user scope.
2. Blocking io_uring.
3. The allow-list review items: the nine trims, the socket family restriction, the TIOCSTI/TIOCLINUX ioctl rule, the RLIMIT pins (RTPRIO=0, NICE=0, explicit MEMLOCK) and ENOSYS for future calls.
4. Marking ADR-0023 superseded.

On 2026-12-15, after the eighth follow-up, the owner approved keeping Flatpak GUI apps outside the agent sandbox, labelled *Partly enforced* ("go with your recomendations"). Wrapping `flatpak run` was not adopted.

Also on 2026-12-15 the owner set the RLIMIT_MEMLOCK value to 64 KiB, soft and hard ("Go with 64 KiB"). This is the value the fifth to seventh follow-ups tested; no tested workload needed more. A tool that needs more gets a clear mlock error, and raising the limit for it needs an owner decision.

Also on 2026-12-15 the owner chose to own the seccomp policy in the repository ("go with b"). The policy is a readable file, `policy/seccomp/agent-x86_64.json`, with a credit note for the Podman containers-common default profile (Apache-2.0) it was first derived from. Podman's host profile is no longer an input; it is compared for information only. Policy changes need a review entry and owner approval.

Also on 2026-12-15 the owner chose how the Go launcher gets its filter ("your recomendation", option 2 of three): the BPF compiled from the policy on the drill host (libseccomp 2.6.0) is committed as `policy/seccomp/agent-x86_64.bpf` and embedded in the Go binary. The launcher needs no cgo and no libseccomp at run time. CI does not produce these bytes, because the hosted runner has a different libseccomp; it checks them. `scripts/seccomp/check_policy.sh` requires the committed file to match the pinned digest and to pass `test_policy.py` under the kernel, and requires the committed syscall number table to match libseccomp. A policy change therefore means rebuilding the BPF on a host with the pinned libseccomp, updating the digest and committing both. The rejected options were linking libseccomp through cgo (a C toolchain and a runtime library dependency) and compiling the policy in pure Go (a second compiler to keep in step with libseccomp).

Also on 2026-12-15 the owner approved the session wiring ("aprove all"):
1. Profile settings, all keeping the base protections: read-only inspection (project read-only, no network, 1 GiB / 64 tasks / 100% CPU / 15 min); standard scoped task (task folder read-write, no network, 2 GiB / 256 / 200% / 60 min); approved research (project read-only, network allowed until the Gateway mediates it, 2 GiB / 256 / 200% / 60 min); high-risk (throwaway copy only, no network, 1 GiB / 128 / 100% / 30 min).
2. Restart recovery runs on every Switchboard start before any session, and each cleanup gets an audit-log line.
3. Labels: *Enforced* only when the launcher started the sandbox and the startup checks passed; *Partly enforced* for Flatpak or when any check is missing; never set from configuration alone.

Also on 2026-12-15 the owner chose copy-on-write work folders ("That mix does work"), after raising that full copies for several agents at once could fill the disk:
1. Agents never write to originals. A session's work folder is a bwrap overlay: the original is the read-only lower layer and every write or delete goes to a per-session changes folder. The changes folder is the session's diff, and it is what review and the apply path read.
2. Read-only inspection, approved research and high-risk sessions keep their changes in RAM (`--tmp-overlay`). The changes count against the session's memory cap and disappear when the sandbox exits. For high-risk sessions this replaces the throwaway copy, so the copy and its caps go away. For read-only and research sessions, stray writes now succeed inside the sandbox and are discarded, instead of failing.
3. Standard sessions keep their changes on disk under a Switchboard work folder, so they survive a crash and can be reviewed and applied. Core must cap each session's changes folder and refuse new sessions when free disk is low.
4. Consequences recorded with the decision: the work folder is Switchboard scratch, never catalogued by the Asset Registry, so copies there do not create second asset IDs; results reach originals only through the apply path, as new revisions of the same asset (Git: Core fetches the agent's branch back). An original must not change while a session's overlay sits on it. Per-session changes folders (`<work>/sessions/<id>`), a session lock and cleanup that handles the kernel's mode-000 folder are built on `impl/profile-overlays` (host evidence: `evidence/sandbox/session-folders-host-tests-steamdeck-2026-12-15.txt`); a polling disk watcher (refuse at start, pause the scope on a breach; Partly enforced, because it can overshoot between checks) is built on the same branch (host evidence: `evidence/sandbox/disk-watcher-host-tests-steamdeck-2026-12-15.txt`); standard sessions are wired to both on the same branch, Partly enforced, ending a session on a breach and keeping its changes for review (host evidence: `evidence/sandbox/standard-sessions-host-tests-steamdeck-2026-12-15.txt`); 7-day retention and the original-in-use lock are not built.

Evidence: `evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt` (hand-run drill, not the launcher). The original was untouched, the changes folder held only the changes and a deletion marker, a RAM overlay write past a 256 MiB cap was stopped (oom-kill) and the same write passed under a 1 GiB cap. Later on 2026-12-15 the owner approved the remaining settings ("Aprove all"): the work folder lives at `~/Switchboard/work` and must not overlap Switchboard's own storage (database, Managed store); each standard session's changes folder is capped at 2 GiB; below 50 GiB free disk no new disk-backed session starts and running ones are paused. Overlay mounts in the launcher are built on `impl/launcher-overlays` (layers pinned by descriptor; host evidence `evidence/sandbox/overlay-host-tests-steamdeck-2026-12-15.txt`). The profiles were switched on `impl/profile-overlays` (owner, 2026-12-15, "your reccomedations keep working"): read-only, research and high-risk use RAM overlays, and standard sessions are refused until the disk watcher is built (host evidence `evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt`). That work found that the overlay layer descriptors leaked into the sandboxed command, letting a read-only session write the original; it is fixed there (each layer descriptor is also bind-mounted, so bwrap closes it). Not yet built: the disk watcher, the per-session changes-folder layout and cleanup.

Also on 2026-12-15 the owner kept `/opt`, `/srv`, `/mnt` and `/media` allowed as read-only mount sources ("your recomendations"): they hold plain files, not host services, and a folder there is mounted only when a session names it. Removable media under `/run/media` stays refused with the rest of `/run`, which holds the session bus and other host service sockets; opening the owner's own card folder alone can be revisited if projects move to an SD card. The real exposure is what a session's folders contain and whether it has network: until the Gateway mediates research traffic, research sessions should only get folders whose contents may go online. Unit tests pin both rules (`internal/sandbox/bwrap_test.go`).

Also on 2026-12-15 the owner decided the apply-path questions ("Your recommendations keep working"):
1. The work folder (`~/Switchboard/work` by default) is its own setting, separate from the Switchboard home. Core checks that it does not overlap Switchboard storage or any registered original. The check is built on `impl/work-folder` (unit tests only, not wired into Core yet).
2. A submission is accepted or rejected whole at first; per-file acceptance can come later.
3. Git projects apply as a commit on a task branch through the Repository Manager; a submission that changes anything under `.git` is refused.
4. Rejected changes folders are kept 7 days, then removed; they count against the 50 GiB free-disk floor.
5. The approved research profile gets a short fixed read-only list of host `/etc` files for DNS and certificates. The list is part of the launcher, not something a caller can name, and no other `/etc` file is mounted. Built on `impl/launcher-etc` (see the sandbox manager specification); item 1's check is built on `impl/work-folder`; item 2 and the `.git` refusal of item 3 are built on `impl/apply-plain-files` as the plain-file apply handler (unit tests and one host test, not wired into Core); the Repository Manager commit path of item 3 and item 4 are not built yet.

Also on 2026-12-15 the owner accepted ADR-0029, which amends item 7 for agent-operated applications only: the launcher may mount a system Flatpak app's own files folder (`/var/lib/flatpak/app/<id>/<arch>/<branch>/<commit>/files`) read-only. Nothing else under `/var` is allowed and `flatpak run` is never used.

Acceptance records the decision only. The launcher is built in `internal/sandbox`: the filter loader (digest check, a strict classic-BPF decoder, and behaviour checks that refuse a filter that allows namespaces, io_uring or other architectures), the bwrap argument builder with its input refusals, and `Launcher.Run`, which starts the sandbox in a systemd user scope. Unit tests cover the filter bytes, the argument lists and the refusals. Host enforcement is claimed only from the opt-in host tests on the drill host (listed above), not from the configuration and not from CI, where they skip. The policy file, its compiler and a CI test of the compiled filter check the filter on its own, not the sandbox around it.
