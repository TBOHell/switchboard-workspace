# G1 environment inventory handoff — 2026-12-14

**Branch:** `impl/g1-environment-inventory`  
**Base:** `impl/m1-agent-operations`  
**PR:** not opened yet  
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
