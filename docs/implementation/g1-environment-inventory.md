# G1 environment inventory

This is a read-only first step for collecting the target Linux host profile required by the G1 feasibility plan.

## Run

From the repository root:

```bash
bash scripts/g1-inventory.sh
```

Run it directly on the Linux machine that will host Switchboard, from the ordinary user account that will run Switchboard. Do not run it inside a CI runner, development container, toolbox, or remote build container when collecting target-machine evidence.

The script requires Bash and uses standard system inspection tools when available. It does not require `sudo`, install packages, create namespaces, launch containers, alter settings, or write files. It makes no network requests. It prints to standard output; capture the output locally if you want to retain it with the G1 evidence.

## What it records

It records the distribution and kernel, CPU architecture/model/count, memory, available storage and filesystem type/mount flags for the home and configured Switchboard home, visible namespace interfaces, user-namespace limits, seccomp actions, cgroup-v2 controllers, exposed Linux security modules, user-session/systemd indicators, and presence/versions of Podman, Bubblewrap, Flatpak, and Snap.

It deliberately does not print the hostname, absolute home/Switchboard paths, mount source paths, IP or MAC addresses, device serials, credentials, SSH-agent state, or remote URLs.

## How to interpret it

This inventory is an environment snapshot, not a sandbox test. In particular:

- A visible user or network namespace does not prove an unprivileged process can create or use a new namespace.
- A nonzero user-namespace limit does not prove the required namespace operations are permitted.
- A listed cgroup controller does not prove it is delegated to the Switchboard user.
- An installed Podman or Bubblewrap binary does not prove any isolation boundary works.
- Filesystem type and mount flags do not prove that a process cannot escape its intended filesystem view.
- An unavailable value means the script could not observe it through the current account and environment; it does not mean the feature is absent.

The subsequent G1 drills must test actual filesystem, process, network, credential, IPC, resource, lifecycle, and native-application boundaries on the target host, and retain the observed results. No backend is selected by this inventory.
