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
