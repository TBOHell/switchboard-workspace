# G1 environment inventory handoff — 2026-12-14

**Branch:** `impl/g1-environment-inventory`  
**Base:** `impl/m1-agent-operations`  
**PR:** #5 against `impl/m1-agent-operations` (open; merging needs separate owner approval)  
**Main:** untouched

## Purpose

Prepare the first G1 evidence step without selecting or assuming a sandbox backend. This work is intentionally limited to read-only host inventory.

## Changes

- Added `scripts/g1-inventory.sh`. It records OS/kernel, CPU/memory, filesystem type and safe mount flags, available storage, namespace visibility and limits, seccomp actions, cgroup-v2 controllers, visible LSM data, user-session indicators, and versions/presence of Podman, Bubblewrap, Flatpak and Snap.
- Added [G1 environment inventory instructions](../docs/implementation/g1-environment-inventory.md), including interpretation limits and privacy omissions.
- Added a CI `bash -n` syntax check for the inventory script.
- Updated Phase B progress with the PR #4 integration record and G1 preparation status.
- Added a post-handoff integration note to the M1.7 Core hardening handoff.

## Safety and scope

The script uses local system metadata only. It does not use network access, `sudo`, install software, create namespaces, launch containers, change host settings, or write files. It does not print hostnames, absolute home paths, mount source paths, IP/MAC addresses, serials, credentials, or remote URLs.

Presence/configuration observations are not enforcement evidence. Namespace visibility, cgroup controller listings, and installed runtime versions cannot establish that a sandbox boundary works.

No Podman/Bubblewrap choice, API/transport choice, durable store, IPC authentication mechanism, or OS enforcement claim is introduced.

## Verification

- `bash -n` passed against the script in the implementation environment.
- The script was executed as a smoke test in the model's development container. That container is not the Switchboard target host; its output is not G1 target evidence.
- ShellCheck was not installed in that environment.
- CI will run the script syntax check on the PR. No target-host G1 drill has been run.

## Owner-review gates still open

- Local API/transport baseline, including Unix socket/NDJSON, typed permission targets, event delivery/backpressure and CLI command map.
- ADR-0023 evaluation order for rootless Podman and Bubblewrap.

## Next action

Run `bash scripts/g1-inventory.sh` directly on the target Linux machine as the ordinary Switchboard user and retain the output with the G1 evidence. Then proceed to controlled, per-dimension feasibility drills; do not infer enforcement from this inventory.


## Post-handoff update — target-host inventory captured

The owner confirmed the target host: a Steam Deck running SteamOS 3.9.8, which will run Switchboard as a windowed application in Desktop Mode (KDE, Wayland). `scripts/g1-inventory.sh` was run there directly as the ordinary user (uid 1000) at 2026-12-15T00:57:38Z. The output is retained at [evidence/g1/g1-inventory-steamdeck-2026-12-14.txt](../evidence/g1/g1-inventory-steamdeck-2026-12-14.txt).

Observed presence only: Podman 6.0.2, Bubblewrap 0.12.0 and Flatpak 1.18.4 are installed; user and network namespaces are visible (max_user_namespaces=59068); cgroup v2 lists cpu, memory, io and pids controllers; enabled LSMs are capability, landlock, lockdown, yama and bpf. This is not enforcement evidence.

**Next action:** run the controlled per-dimension G1 feasibility drills on this host in a Desktop Mode session. No backend is selected.

## Post-handoff update — G1 feasibility drills run on the target host

The owner told the agent to run all G1 drills on the Steam Deck ("i aprove all keep working", 2026-12-14). That approval covered running the drills only. It is not approval of the ADR-0023 evaluation order, and it is not a backend selection.

**Files changed**
- `scripts/g1-drills/run-drills.sh`: the drill harness. It plants canaries and listeners, runs the probe on the host as a control and then in each sandbox profile, and cleans up everything it created.
- `scripts/g1-drills/probe.py`: the in-sandbox probe. It prints only booleans, counts and outcome codes.
- `scripts/g1-drills/host_listeners.py`: host-side loopback and Unix-socket listeners used as targets.
- `evidence/g1/g1-drills-steamdeck-2026-12-14.txt`: key=value output of the final full run, plus startup timings.
- `docs/implementation/g1-feasibility-results.md`: per-capability classification, bypasses, untested items, performance cost, setup needs and a recommendation.

**Evidence summary**
- The bwrap and rootless Podman baselines enforce filesystem, PID, network-denial and credential isolation as tested.
- Resource limits on pids, memory, CPU and `/tmp` are enforced for both.
- Bypasses and gaps:
  - bwrap passes inherited fds and has no seccomp filter by default.
  - Both allow nested user namespaces. bwrap `--disable-userns` fixes that for bwrap.
  - Podman containers outlive a killed client.
  - Neither workspace disk quota nor disk I/O limits are available.
  - Krita's Flatpak leaks environment variables, fds and filtered D-Bus even with tightened permissions.
- Raw stderr stays outside the repository.
- The evidence was checked: it contains no hostnames, home paths, addresses or secrets.

**Not tested:** packet capture (needs root), IPv6 (the host has no route), Gateway exit and Local Core survival (there is no Gateway yet), host restart, encrypted DNS by name, FreeCAD and VS Code (not installed), a real unbounded fork bomb.

**Open questions for the owner**
1. Approve the ADR-0023 evaluation order (open item 5).
2. Choose a backend. The tentative recommendation is bwrap in a systemd user scope, provided a seccomp-filter drill passes first.
3. Approve the follow-up drills listed in the results document.

**Next action:** the owner reviews `docs/implementation/g1-feasibility-results.md`. After that, run the bwrap seccomp and `/proc/sysrq-trigger` masking drills, then draft the backend-selection ADR.

## Post-handoff update — G1 follow-up drills (seccomp filter, sysrq mask, nested userns)

Run on the target host on 2026-12-14 under the owner's drill approval ("i aprove all keep working"). That approval covers drills only. It does not approve the ADR-0023 evaluation order or select a backend.

**Files changed**
- `scripts/g1-drills/seccomp_filter.py` (new): compiles a deny-list seccomp BPF filter with the host's libseccomp through Python ctypes (the host has no compiler).
- `scripts/g1-drills/run-followups.sh` (new): runs the syscall probe on the host and under each profile, tries a Podman userns sysctl, masks `/proc/sysrq-trigger`, and checks common tooling under the filter.
- `scripts/g1-drills/probe.py`: new `syscalls` mode. Risky calls run in forked children; `/proc/sysrq-trigger` is only opened, never written.
- `evidence/g1/g1-followup-seccomp-steamdeck-2026-12-14.txt` (new): key=value output.
- `docs/implementation/g1-feasibility-results.md`: seccomp, nested-userns and sysrq rows; bypasses 2–4; untested items; recommendation; new follow-up section.

**Evidence summary**
- bwrap hardened + filter: Seccomp=2. All 14 targeted calls were blocked (EPERM, ENOSYS for clone3, SIGSYS for x32). Subprocesses, threads, git, Python multiprocessing, tar and `timeout` still work. Same result inside a systemd user scope. This is host enforcement evidence, not unit-test evidence.
- Podman's default profile is weaker: it allows keyctl, ptrace, process_vm_readv, personality, the x32 ABI and nested user namespaces.
- Podman rejects `--sysctl user.max_user_namespaces=0` (exit 125).
- `/proc/sysrq-trigger` open-for-write fails with EACCES everywhere, including the host control. A `/dev/null` mask works in bwrap and Podman.
- Evidence was scanned: no hostnames, home paths, addresses or secrets.

**Not tested:** io_uring (not blocked by the filter, and its operations bypass seccomp), an allow-list filter, a custom Podman seccomp JSON profile, the filter on real agent workloads, Krita with the sysrq mask.

**Open questions for the owner**
1. Approve the ADR-0023 evaluation order (open item 5).
2. Choose a backend. The seccomp condition on the bwrap recommendation is now met on this host.
3. Decide whether to deny io_uring and whether the filter must become an allow list before adoption.

**Next action:** owner review of the results document; then draft the backend-selection ADR.

## Post-handoff update — G1 second follow-up drills (io_uring, allow-list seccomp)

Run on the target host on 2026-12-14 under the same drill-only approval. No backend was selected and nothing was decided on io_uring.

**Files changed**
- `scripts/g1-drills/seccomp_allowlist.py` (new): derives an allow-list policy from the host's Podman default profile (x86_64, no capabilities), tightens 24 calls to EPERM, allows `clone` only without `CLONE_NEWUSER`, and writes both BPF for bwrap and an OCI JSON profile for Podman.
- `scripts/g1-drills/seccomp_filter.py`: new `--deny-io-uring` option.
- `scripts/g1-drills/probe.py`: `syscalls` mode now reports `kernel.io_uring_disabled` and tries `io_uring_setup` (fd closed at once).
- `scripts/g1-drills/run-followups2.sh` (new): probe and seven functional checks under each new profile.
- `evidence/g1/g1-followup2-io-uring-allowlist-steamdeck-2026-12-14.txt` (new).
- `docs/implementation/g1-feasibility-results.md`: seccomp and nested-userns rows, bypasses 2–3, untested items, recommendation, new section.

**Evidence summary** (host enforcement evidence, not unit tests)
- The host allows io_uring (`io_uring_disabled=0`). The first deny-list filter lets `io_uring_setup` through; the `--deny-io-uring` variant, the allow list and Podman's default profile all block it.
- The allow list under bwrap and as a custom Podman profile blocks every targeted call, including nested userns in Podman. Podman starts normally with it.
- All seven functional checks (git, multiprocessing, pipeline, tar/gzip, timeout, asyncio, socketpair) pass under every new profile.
- The stderr log was empty. Evidence was scanned for private data and is clean.

**Not tested:** real agent workloads, programs that use io_uring directly, a call-by-call review of the allow list, Krita with the sysrq mask.

**Open questions for the owner**
1. Approve the ADR-0023 evaluation order (open item 5).
2. Choose a backend.
3. Deny io_uring or not (the drills found nothing that broke when it was denied).
4. Adopt the allow list as the starting filter, and who reviews it.

**Next action:** owner review; then draft the backend-selection ADR.

## Post-handoff update — G1 third follow-up drill (real workloads)

Run on the target host on 2026-12-14 under the same drill-only approval. No backend was selected and nothing was decided on io_uring or the filter.

**Files changed**
- `scripts/g1-drills/run-followups3.sh` (new): runs the workloads under bwrap with no filter, the deny list, the deny list with io_uring denied, and the allow list, and under Podman with its default profile and with the custom allow-list profile. Node and Go are bound read-only at neutral paths.
- `scripts/g1-drills/workloads.sh` (new): the in-sandbox workload set, covering Node, npm offline, git, ripgrep, and Go vet/build/test of this repository.
- `scripts/g1-drills/node_workload.js` (new): Node checks for fs, watch, child_process, workers, loopback HTTP and crypto, plus an io_uring fd check.
- `evidence/g1/g1-followup3-workloads-steamdeck-2026-12-14.txt` (new).
- `docs/implementation/g1-feasibility-results.md`: bypass 2, untested items, follow-up list, new section.

**Evidence summary** (host enforcement and functional evidence, not unit tests)
- All 22 pass/fail workload checks pass under all six profiles, and Go tests pass for 12 of 12 packages in each.
- Node.js 26 opens an io_uring instance by default and does so inside the sandbox under the first deny list. With io_uring denied (EPERM or ENOSYS) it falls back and still passes everything.
- Podman's default `--tmpfs /tmp` is mode 755 and root-owned with `--rootfs` and `keep-id`, so the user cannot write to it. A launcher must pass `mode=1777`. This was a harness problem in the first attempt, not a seccomp effect.
- The stderr log of the recorded run was empty. Evidence was scanned for private data and is clean.

**Not tested:** agent CLIs, databases, networked package installs, long-running workloads, a call-by-call review of the allow list, Krita with the sysrq mask.

**Open questions for the owner:** unchanged (ADR-0023 order, backend, io_uring, allow-list adoption and review). The drills now give a concrete reason to deny io_uring: common tooling reaches it and nothing tested breaks without it.

**Next action:** owner review; then draft the backend-selection ADR.

## Resume point — end of the 2026-12-14 drill session

**Branch state:** `impl/g1-environment-inventory`. Commits are `5c64631`, `619e10a`, `65117bb`, `e10f5d8` (pushed) and `2a9b00c` plus this handoff commit (local only, push needs owner approval). No PR opened. Main untouched.

**Approvals in force:** the owner approved running G1 feasibility drills on the Steam Deck target host. That approval does **not** cover the ADR-0023 evaluation order, a backend choice, installing apps (FreeCAD, VS Code), merging, or pushing without asking.

**Where things stand**
- Results: `docs/implementation/g1-feasibility-results.md` covers the inventory, both baselines, the three follow-up drills, bypasses, the untested list and a non-binding recommendation (bwrap + systemd user scope looks the better fit, with conditions).
- Drill scripts: `scripts/g1-drills/`. `run-followups3.sh` is the latest. It binds Node and Go from the owner's home read-only at `/opt/node` and `/opt/go`, so home paths stay out of evidence.
- Evidence: `evidence/g1/`. Raw stderr logs stay outside the repo. Every evidence file is scanned for private data before commit.
- Host toolchain: python3, git and rg are in `/usr/bin`; node 26 and go 1.27 are in the user's local directory. There is no C compiler, so seccomp BPF is built through libseccomp from Python with ctypes.

**Owner decisions pending**
1. ADR-0023 evaluation order (open item 5).
2. Backend: bwrap or rootless Podman.
3. Deny io_uring or not. Node.js uses it by default; nothing tested broke when it was denied.
4. Adopt the allow list as the starting filter, and who reviews it call by call.

**Candidate next work (each needs owner say-so)**
- Push `2a9b00c` and this commit; open a PR against `impl/m1-agent-operations`.
- Draft the backend-selection ADR once decisions 1–2 are made.
- Further drills: agent CLIs and a database under the filters, Krita with the sysrq mask, a call-by-call allow-list review, FreeCAD and VS Code (install needs approval).

## Post-handoff update — owner decisions, allow-list review, fourth follow-up (2026-12-14)

**Owner decisions in conversation:**
- the backend is bwrap with a systemd user scope;
- io_uring is blocked;
- the allow list is the starting filter, with a call-by-call review drafted by the assistant and owner sign-off on flagged items;
- re-run the workloads under the trimmed list on this host.

None of this approves the ADR-0023 evaluation order, merging, pushing without asking, or app installs.

**Done**
- `docs/implementation/g1-seccomp-allowlist-review.md`: the review covers all 283 allowed calls by group, 9 candidate trims with evidence, the argument rules, the 60 calls that fall to ENOSYS, and 5 owner sign-off items.
- `scripts/g1-drills/seccomp_allowlist.py --trim`, `probe.py trimcheck` and `run-followups4.sh` (bwrap only).
- Evidence file `evidence/g1/g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt`. Every workload passes under the trimmed list, the stderr log was empty, and the evidence was scanned for private data and is clean.
- `decisions/proposed/ADR-0028-bubblewrap-sandbox-backend.md` (Proposed). The status files, the results document and the ADR index are updated.

**Findings that matter for the product launcher**
- libseccomp 2.6.0 silently drops a conditional rule for a call that also has an unconditional rule. The builder now refuses to mix the two.
- int-typed arguments need 32-bit masked compares. Podman's default netlink rule can be bypassed with high bits set. The trimmed filter fixes this.
- The base allow list never blocked TIOCSTI. The host sysctl did.

## Resume point — after the fourth follow-up (2026-12-14)

**Branch state:** `impl/g1-environment-inventory`. `5c64631`, `619e10a`, `65117bb` and `e10f5d8` are pushed. `2a9b00c`, `d3a1e83` and the commit that adds this section are local only, and pushing needs owner approval. No PR has been opened, and main is untouched.

**Owner decisions pending**
1. Accept ADR-0028 and mark ADR-0023 superseded.
2. Sign off on the review items: the trims, socket families, the ioctl rule, RLIMIT pins and ENOSYS for future calls.

**Candidate next work (each needs owner say-so)**
- Push the local commits and open a PR against `impl/m1-agent-operations`.
- Agent CLIs and a database under the trimmed filter.
- Launcher regression drills for each ADR-0028 duty, including the RLIMIT pins (not yet drilled).
- Krita with the sysrq mask; FreeCAD and VS Code (installing them needs approval).

## Post-handoff update — ADR-0028 accepted, fifth follow-up (2026-12-14)

**Owner decision in conversation ("Aprove all keep working"):** ADR-0028 is accepted and ADR-0023 is marked superseded. All five review sign-off items are approved: the 9 trims, the socket family restriction, the TIOCSTI/TIOCLINUX ioctl rule, the RLIMIT pins and ENOSYS for future calls. This does not approve pushing without asking, merging or app installs.

**Done**
- ADR-0028 moved to `decisions/accepted/`. The ADR index, the decision register, open questions, phase-B progress, the results document and the review are updated.
- Fifth follow-up drill: `scripts/g1-drills/run-followups5.sh`, `probe.py rlimits`, `db_workload.py`. Evidence is in `evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt`: stderr was empty, and the evidence was scanned for private data and is clean.

**Findings**
- This host's inherited RLIMIT_NICE hard limit is 28. Without pins, a hardened, filtered sandbox process can reach nice -8. Pins that set both hard and soft limits close the gap.
- With MEMLOCK pinned to 64 KiB (a drill candidate, not a product value), mlock of 1 MiB is refused and every workload still passes.
- A SQLite WAL/FULL/FTS5 smoke workload with a concurrent reader passes under the trimmed filter.

## Resume point — after the fifth follow-up (2026-12-14)

**Branch state:** `impl/g1-environment-inventory`. `5c64631`, `619e10a`, `65117bb` and `e10f5d8` are pushed. `2a9b00c`, `d3a1e83`, `a5fec89` and the commits that add this section are local only, and pushing needs owner approval. No PR has been opened, and main is untouched.

**Owner decisions pending**
1. Push the local commits (and whether to open a PR against `impl/m1-agent-operations`).
2. The product RLIMIT_MEMLOCK value.

**Candidate next work (each needs owner say-so)**
- Agent CLIs under the trimmed filter (installing them may need approval).
- Regression drills for the other ADR-0028 launcher duties.
- Long-running sessions and host restart recovery.
- Krita with the sysrq mask; FreeCAD and VS Code (installing them needs approval).

## Post-handoff update — sixth follow-up (2026-12-14)

**Owner decision in conversation ("Push and continue"):** the commits up to `670fa96` were pushed to `origin/impl/g1-environment-inventory`. That approval covered that one push only.

**Done**
- Sixth follow-up drill: `scripts/g1-drills/run-followups6.sh`, plus the `probe.py launcher` and `probe.py hold` modes. Evidence is in `evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt`. It was scanned for private data and is clean. Its 220 bytes of stderr are two bash "Killed" notices from the scope-check cleanup.
- Each launcher duty ran fully configured and with that duty removed (negative control). The results document, ADR-0028, open questions, phase-B progress and the decision register are updated.

**Findings**
- 13 of 14 negative controls change their probe result. `--cap-drop ALL` shows no difference for an unprivileged bwrap. It is kept as defence in depth.
- bwrap passes inherited fds into the sandbox; it closes only the seccomp fd after loading it. The launcher must close every other fd itself.
- With `--new-session` the sandbox sees session id 1. Without it, it sees 0.
- The sandbox environment after `--clearenv` holds PATH and HOME (set by the launcher), PWD (set by bwrap), and for Python, LC_CTYPE (locale coercion).
- The user-namespace block has two layers. The filter returns EPERM and `--disable-userns` returns ENOSPC.

## Resume point — after the sixth follow-up (2026-12-14)

**Branch state:** `impl/g1-environment-inventory`. Everything up to `670fa96` is pushed. The commit that adds the sixth follow-up is local only, and pushing it needs owner approval. No PR has been opened, and main is untouched.

**Owner decisions pending**
1. Push the local commit (and whether to open a PR against `impl/m1-agent-operations`).
2. The product RLIMIT_MEMLOCK value.

**Candidate next work (each needs owner say-so)**
- Agent CLIs under the trimmed filter (installing them may need approval).
- Long-running sessions and host restart recovery.
- Krita with the sysrq mask; FreeCAD and VS Code (installing them needs approval).
- Porting the launcher-duty checks into Go tests once the launcher exists.

## Post-handoff update — seventh follow-up (2026-12-15)

**Owner decision in conversation (second "Push and continue"):** the commits up to `eca4864` were pushed to `origin/impl/g1-environment-inventory`. That approval covered that one push only.

**Done**
- Seventh follow-up drill: `scripts/g1-drills/run-followups7.sh` and `longrun.sh`, plus a worker count for `probe.py cpu`. Evidence is in `evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt`. It was scanned for private data and is clean. Its 84 bytes of stderr are two bash "Terminated" notices from the OOM and wall-time runs.
- The results document, ADR-0028 evidence, open questions, phase-B progress and the decision register are updated.

**Findings**
- The installed agent CLI starts under the trimmed filter (version, help, and a prompt run that stops at "not logged in"). No SIGSYS. Nothing was installed.
- The memory, task, CPU and `RuntimeMaxSec` limits are enforced; each control without the scope differs.
- Scopes that end in `oom-kill` or `timeout` stay loaded as failed. The launcher must read the unit Result and run `systemctl --user reset-failed`.
- An OOM ends the session with SIGTERM (143) because of `OOMPolicy=stop`; report the end reason from the unit Result.
- A 20-minute session: 72 iterations, 1728/1728 checks passed, memory peak 567 MiB, pids peak 79, no memory events, nothing left behind.

## Resume point — after the seventh follow-up (2026-12-15)

**Branch state:** `impl/g1-environment-inventory`. Everything up to `4d23927` (the seventh follow-up) is pushed; the owner approved that push with the third "Push and continue". No PR has been opened, and main is untouched.

**Owner decisions pending**
1. Push the local commit (and whether to open a PR against `impl/m1-agent-operations`).
2. The product RLIMIT_MEMLOCK value.

**Candidate next work (each needs owner say-so)**
- Host restart recovery (needs a reboot of this device).
- Credentialed agent runs, which depend on the Gateway design.
- Krita with the sysrq mask; FreeCAD and VS Code (installing them needs approval).
- Porting the launcher-duty checks into Go tests once the launcher exists.

## Post-handoff update — eighth follow-up (2026-12-15)

**Owner decision in conversation ("Aprove all pushes keep working"):** standing approval to push `impl/g1-environment-inventory`. It does not cover merging to main, opening PRs or installing apps.

**Done**
- Eighth follow-up drill: `scripts/g1-drills/run-followups8.sh` and `seccomp_stack.py` (a libseccomp ctypes helper that stacks an io_uring ENOSYS filter before exec). Evidence is in `evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt`, scanned for private data and clean. Nothing was installed; the already-installed Krita Flatpak was used.
- The results document, ADR-0028 evidence, open questions, phase-B progress and the decision register are updated.

**Findings**
- Flatpak's bwrap gives seccomp (mode 2), no new privileges, zero capabilities, nested-userns denial and, with `--unshare=network`, loopback only.
- Gaps: io_uring allowed; sysrq not masked (EACCES only); no new session; inherited fds and about 106 host env vars pass through by default; RLIMITs inherited (nice hard 28); the sandbox moves to its own `app-flatpak-*.scope`, so the launcher's `MemoryMax` is not enforced; without `--die-with-parent` it outlives its launcher.
- Mitigations that worked: outer-side fd closing and `env -i`, `flatpak run --clear-env --die-with-parent`, the stacked io_uring filter, RLIMIT pins on the outer side, and `systemctl --user set-property --runtime` on the app scope about 0.3 s after launch (then the cap held; the app scope ended `oom-kill` and needed `reset-failed`).
- Headless export fails offscreen (Gtk needs a display) and works with `--socket=x11`, which exposes the X server.

## Resume point — after the eighth follow-up (2026-12-15)

**Branch state:** `impl/g1-environment-inventory`, pushed under the standing approval. No PR has been opened, and main is untouched.

**Owner decisions pending**
1. ~~How Flatpak apps fit ADR-0028~~ — decided 2026-12-15: they stay outside the agent sandbox, labelled *Partly enforced* (ADR-0028 item 7).
2. The product RLIMIT_MEMLOCK value.
3. Whether to open a PR against `impl/m1-agent-operations`.

**Candidate next work (each needs owner say-so)**
- Host restart recovery (needs a reboot of this device).
- Credentialed agent runs, which depend on the Gateway design.
- FreeCAD and VS Code (installing them needs approval).
- Porting the launcher-duty checks into Go tests once the launcher exists.

## Post-handoff update — post-OS-update check (2026-12-15)

**Owner decision in conversation ("go with your recomendations keep working"):** Flatpak GUI apps stay outside the agent sandbox, labelled *Partly enforced*; `flatpak run` is not wrapped. Recorded in ADR-0028 item 7.

**Done**
- `scripts/g1-drills/post-update-check.sh` with `post_update_compare.py`: re-runs the fourth and sixth follow-ups and compares them key by key with the committed evidence. Baseline run: `RESULT=PASS` (204 + 500 keys matched, 0 diffs, no new failed scopes). Documented in the results document and in the ADR-0028 Consequences.
- Two failed `run-*` scopes left over from the 2026-12-14 baseline drill (the intended 512 MiB OOM) were cleared with `reset-failed`.

**Resume point:** run `scripts/g1-drills/post-update-check.sh` after every SteamOS update. Owner decisions later on 2026-12-15 ("Go with 64 KiB and open the PR"): RLIMIT_MEMLOCK is 64 KiB soft and hard (ADR-0028), and a PR against `impl/m1-agent-operations` is approved. Merging it still needs separate owner approval. No G1 owner decisions are pending. Candidate next work is unchanged from the previous resume point.

## Post-handoff update — second-pass review of PR #5 (2026-12-15)

The owner supplied an independent second-pass review of PR #5 at `646ea38`. Each finding was checked again at `21d0b8b`:

1. **Unbounded gzip drain in backup Restore (High): fixed.** Restore now accepts at most 64 KiB of zero padding after the tar end-of-archive marker, rejects any non-zero or oversized trailing data, and still reads to the end of the stream so gzip checks its CRC. `TestRestoreBoundsDataAfterArchive` covers no trailer, record padding, padding at the limit, one byte over, 64 MiB of zeros and a non-zero trailer, and checks that a failed restore leaves nothing behind. Three of its cases fail on the old code.
2. **`sb status` mutated the home (Medium): fixed.** Only `check` and `serve` call `home.Ensure`. `status` uses a new read-only `home.Inspect`, which rejects a missing, symlinked, foreign-owned or non-private home without creating anything or changing permissions. Covered by `cmd/sb/main_test.go`.
3. **PR #5 title and description outdated (Medium): done by the owner.** The PR cannot be edited from this host; the owner pasted the updated title and description on 2026-12-15 (not checked from this host).
4. **Stale approval records (Medium):** (A) the Flatpak decision was already recorded as decided in `f26800e`; the only change now is that the header references PR #5. (B) The `seccomp_allowlist.py` header said the trims were not owner-approved; it now cites the 2026-12-14 sign-off.
5. **Workflow-wide `contents: write` (Medium): fixed.** The workflow default is `contents: read`. A separate `format` job, which runs only on pushes to `impl/**`, has `contents: write`; the verification job is read-only and checks out without persisted credentials.
6. **Host-derived seccomp policy (Medium): partly addressed, still open before production.** The source profile's SHA-256 is recorded in the allow-list review, `--expect-source-sha256` refuses a changed source, and two builds on this host were byte-identical. Pinning or owning the source, digests for the generated artefacts, cross-host reproducibility and CI behavioural tests remain open.

Also noted by the review and still true: CI skips the offline-isolation check when a runner cannot create a network namespace, and that is not a pass. CI does not run the G1 drills.

Verification on this host: `go build ./...`, `go vet ./...`, `gofmt -l .` (clean), `go test ./...` and `scripts/verify.sh` all passed. `go test -race` could not run because there is no C compiler here, and none was installed.

## Post-handoff update — policy digests and CI race tests (2026-12-15)

**Done (no new owner decisions needed)**
- Reference digests for the trimmed seccomp build (source, BPF and JSON, libseccomp 2.6.0) are recorded in `docs/implementation/g1-seccomp-allowlist-review.md`. Two builds matched byte for byte.
- `post-update-check.sh` now rebuilds the filter and compares all three digests before it re-runs the drills. Any difference makes the result REVIEW. Negative control: a wrong reference BPF digest gave `policy_bpf_digest=DIFF` and exit 1.
- CI `go` job: added `go test -race ./...`. It can't run on this host (no C compiler, and installing one is not approved), so its first result will come from CI.

**Still open for finding 6, before production:** pinning or owning the source policy in the repository (this is an architecture decision for the owner), generation that is reproducible across hosts, and behavioural filter tests in CI. *(Superseded by the next section: the owner chose to own the policy.)*

**Resume point:** unchanged. Candidate next work still needs owner say-so: host restart recovery (reboot), credentialed runs (Gateway design), FreeCAD and VS Code (installs), and pinning the seccomp source policy in the repository.

## Post-handoff update — seccomp policy owned in the repository (2026-12-15)

**Owner decision in conversation ("go with b"):** the seccomp policy becomes a readable file owned in this repository, with a credit note for Podman's Apache-2.0 profile (no licence file added). The builder becomes a compiler from that file. Podman's host profile is kept as a comparison reference only. Policy changes need review and owner approval. Recorded in ADR-0028 and in `docs/implementation/g1-seccomp-allowlist-review.md` ("Policy provenance").

**Done**
- `policy/seccomp/agent-x86_64.json`: 283 allowed calls (grouped), 24 refused with EPERM and a reason each, argument rules for `clone`, `ioctl` and `socket`, 22 never-allow names, default ENOSYS.
- `scripts/seccomp/build_policy.py` compiles it (strict input checks; `--compare-podman` prints reference-only differences). Its BPF and JSON output are byte-identical to the approved drill build (`seccomp_allowlist.py --trim`), which is kept only to reproduce the drill evidence.
- `scripts/seccomp/test_policy.py`: behavioural test that loads the filter and checks 29 cases (blocked namespaces, io_uring, clone3, TIOCSTI/TIOCLINUX and high-bit variants, socket families, x32 SIGSYS, plus allowed calls behaving as without the filter). A mutation that allows `unshare` makes it fail.
- `policy/seccomp/agent-x86_64.digests` and `scripts/seccomp/check_policy.sh`: the JSON digest must always match; the BPF digest must match when libseccomp 2.6.0 is in use and is reported as unpinned otherwise. New CI job `seccomp-policy` runs the check on ubuntu-latest, read-only.
- `post-update-check.sh` now runs `check_policy.sh` and reports the Podman profile digest as information only.
- `post_update_compare.py`: the number of passing Go test packages is information only, because the cmd/sb tests added in `b67ea5d` raised it from 12 to 13 after the evidence was recorded (checked at `a5fec89`). All modes in a run must still pass the same number, otherwise it is a DIFF.
- `workloads.sh` now prints `*_go_test_failed_pkgs` (module-relative package names) and sends the failure lines to the local raw log. The compare script treats an empty value as matching older evidence that lacks the key.

**Finding — one unexplained trim-mode Go test failure.** One full `post-update-check.sh` run returned REVIEW: under the trimmed filter, 12 of 13 Go test packages passed while the other modes passed 13. So one package failed; `pkgs_fail=3` counts `FAIL` lines, and a failing package prints more than one. The raw logs were in a temporary directory and are gone, so the failing tests are unknown. Afterwards it did not reproduce: 3 direct `go test` runs under bwrap with the compiled filter, 6 host runs, and 3 complete fourth follow-up runs (all modes 13/13, 0 diffs against the evidence). A missing syscall would fail every time, so a timing or load flake is more likely, but this is not proven. Next time the evidence will name the packages.

**Still open before production:** the libseccomp version the product will ship with, and porting the guards and tests to the Go launcher (not implemented). The policy tests cover the filter only, not the sandbox.

Verification on this host: `gofmt -l .` clean, `go vet ./...` and `go test ./...` pass, `bash -n` on the changed scripts, the workflow YAML parses, `check_policy.sh --compare-podman` passes with matching digests, and the diff contains no host names, home paths, IPs or credentials. `go test -race` and the new CI job have not run here yet.

**Resume point:** run `scripts/g1-drills/post-update-check.sh` after every SteamOS update. If the trim-mode Go test failure comes back, read `*_go_test_failed_pkgs` and the raw log before deciding whether it is the filter. Candidate next work still needs owner say-so: host restart recovery (reboot), credentialed runs (Gateway design), FreeCAD and VS Code (installs), and the Go launcher. PR #5 stays unmerged until the owner separately approves. *(Superseded: the owner approved PR #5 on 2026-12-15 ("a for pr5") and it was merged into `impl/m1-agent-operations` as `70742d7`; `main` was not touched. Work continues in [the sandbox launcher handoff](sandbox-launcher-2026-12-15.md).)*
