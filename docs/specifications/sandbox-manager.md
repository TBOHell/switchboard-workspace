# Sandbox Manager specification

**Status:** Default local execution isolation requirement adopted. Backend selected after G1: bwrap with a systemd user scope ([ADR-0028](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md)). The launcher is built in `internal/sandbox` (filter loader, argument builder, `Launcher.Run` and `Launcher.Recover` for scopes left by a dead launcher); its duties were checked on the drill host by opt-in host tests with negative controls. Session wiring (`Launcher.Startup`, `Launcher.RunProfile`) applies the four profiles below and labels each run. Not yet wired to the Gateway.

## Purpose
Create, configure, monitor and destroy scoped execution environments for Switchboard-managed agents and sandboxed tools. A sandbox is an isolation policy/boundary, not synonymous with a container.

## Default
Every managed session receives a session-scoped local enforcement boundary, including read-only sessions. Local agent/model processes, tools and processors execute inside the selected local sandbox. For a remote provider, the remote inference process cannot be enclosed by the local OS sandbox; only its local connector, workspace, tools, credentials and network/data-egress boundary are locally controlled. Such sessions are labelled “remote execution — locally mediated, not locally sandboxed.” Agent Director-only external agents are outside local managed enforcement entirely.

## Isolation dimensions
- Filesystem: explicit paths and read/write mode.
- Process: namespace/process visibility and lifecycle for local processes.
- Network: disabled by default; approved destinations through Gateway where enforceable.
- Credentials: brokered, scoped, temporary; not mounted into general workspace.
- Resources: CPU, memory, storage, process count, execution time, concurrency for local processes.
- IPC: only required local interfaces; no broad host socket exposure.
- Lifecycle: session identity, start/stop, output capture, revocation, cleanup.

## Runtime candidates
- Rootless Podman: first container-runtime candidate.
- Bubblewrap: lightweight process/filesystem namespace candidate.
- Firecracker/VM backend: possible later high-isolation option.
- Other mechanisms only if enforcement is demonstrated and documented.

ADR-0028 selected Bubblewrap with a systemd user scope after G1 testing on the target host; the candidates above are kept for history.

## Baseline
No privileged container by default; no unrestricted home mount; no container-engine socket; no host credential directory; no direct SQLite; no unrestricted network; no implicit write access to originals/protected branches; scratch separate from authoritative storage; outputs leave via staging; cleanup only after capture and checks.

## Logical profiles
Read-only inspection, standard scoped task, approved research access, and high-risk/untrusted-input profile. Actual enforcement varies by backend and is reported per local component/dimension.

Settings approved by the owner on 2026-12-15 for the bwrap backend. Every profile keeps the base protections (seccomp filter with io_uring blocked, RLIMIT pins, cleared environment, no home or runtime directory, die-with-parent). Limits are memory / tasks / CPU quota / wall time.

| Profile | Work folder at `/work` | Network | Limits |
|---|---|---|---|
| Read-only inspection | overlay on the project, changes in RAM | none (loopback only) | 1 GiB / 64 / 100% / 15 min |
| Standard scoped task | overlay on the task folder, changes on disk in a session folder; held to 2 GiB / 50 GiB free by the polling disk watcher (Partly enforced) | none (loopback only) | 2 GiB / 256 / 200% / 60 min |
| Approved research | overlay on the project, changes in RAM | host network shared; Gateway mediation later | 2 GiB / 256 / 200% / 60 min |
| High-risk / untrusted input | overlay on the input, changes in RAM | none (loopback only) | 1 GiB / 128 / 100% / 30 min |

### Mounts (bwrap backend)

- Every mount names its access, read-only or read-write; a mount with no access mode is refused. There is no default.
- The host home and runtime directory come from the operating system (the passwd entry and `/run/user/<uid>`), never from the session request. A request that names a different home is refused.
- Read-write mounts must resolve inside one of the launcher's writable roots, which Core configures. `/` is not accepted as a root.
- Refused sources, checked in both directions (a source inside one of these, and a source that contains one): `/proc`, `/sys`, `/dev`, `/run`, `/var`, `/boot`, `/etc`, `/root`, `/tmp/.X11-unix`, `/tmp/.ICE-unix`, the host home itself, its hidden entries and the runtime directory. A home under `/var` (for example `/var/home/<user>`) is allowed for its project folders. `/opt`, `/srv`, `/mnt` and `/media` stay allowed as sources; removable media under `/run/media` is refused with the rest of `/run` (owner, 2026-12-15). One source under `/var` is allowed (ADR-0029, built 2026-12-15): the files folder of one commit of a system-installed Flatpak application, `/var/lib/flatpak/app/<id>/<arch>/<branch>/<64-hex commit>/files`, read-only only. The path must name the commit, not the `active` link; nothing above or below it matches; and after pinning, the launcher refuses it unless it is a directory owned by root that group and others cannot write. `FlatpakAppFiles` resolves the `active` link to that path without running `flatpak`. Host evidence: `evidence/sandbox/flatpak-app-files-host-tests-steamdeck-2026-12-15.txt`.
- Research sessions have host network until the Gateway mediates it, so they should only be given folders whose contents may go online.
- `/etc` and every path under it are reserved: no caller mount may use them as a destination.

### Fixed `/etc` list for research sessions (built 2026-12-15)

Research sessions get a short fixed list of `/etc` files for name lookup and certificates; every other profile gets no `/etc` at all. The list is in the launcher; a caller cannot add to it, and a spec that names its own `/etc` files is refused.

| Inside the sandbox | Read from the host | Allowed real locations |
|---|---|---|
| `/etc/resolv.conf` (required) | `/etc/resolv.conf` | under `/etc`, or systemd-resolved's `stub-resolv.conf` / `resolv.conf` under `/run/systemd/resolve` |
| `/etc/hosts` (skipped if missing) | `/etc/hosts` | under `/etc` |
| `/etc/nsswitch.conf` | not read: always the fixed text `hosts: files dns` | — |
| `/etc/ssl/certs/ca-certificates.crt` and `/etc/ssl/cert.pem` (required) | the first of `/etc/ssl/certs/ca-certificates.crt`, `/etc/pki/tls/certs/ca-bundle.crt`, `/etc/ssl/cert.pem` | under `/etc` or `/usr/share/ca-certificates` |

- The launcher opens each host file once, checks where it really resolves to (symlinks are followed, then the real path must be in the allowed locations), that it is a regular file and that it is at most 4 MiB, and reads it. A missing required file, a link that points elsewhere (for example into the home or `/run/user`), a directory, a FIFO or an oversized file stops the launch before bwrap starts.
- Each copy goes into its own sealed memfd and is placed with `--ro-bind-data`, so the sandbox sees a read-only snapshot, not the host file. The descriptors are closed before the agent starts.
- The host's own `nsswitch.conf` is never copied, so host name-service modules (systemd-resolved, mymachines) are not consulted.
- The copies are taken at launch: a change to the host's `resolv.conf` during the session (network switch) is not seen until the next session.
- Host evidence: `evidence/sandbox/research-etc-host-tests-steamdeck-2026-12-15.txt`. No TLS negative control was run.
- The sandbox root itself is a writable in-memory tmpfs (bwrap's default), so a process can create new paths outside the mounts; they are discarded at exit and do not reach the host.
- The launcher opens each source once (`O_PATH`), checks the opened object (its real path, and that it is the same file as the path it resolved), and hands bwrap the descriptor (`--bind-fd` / `--ro-bind-fd`). bwrap never looks the path up again, so swapping a path component for a symlink after the check does not change what is mounted. The descriptors are closed before the agent starts.

### Copy-on-write work folders (decided 2026-12-15; profiles switched and standard sessions wired on `impl/profile-overlays`)

The owner chose overlays over copies (ADR-0028), and on 2026-12-15 approved switching the profiles ("your reccomedations keep working"):

| Profile | Work folder | Changes stored in |
|---|---|---|
| Read-only inspection | overlay on the project | RAM (`--tmp-overlay`), discarded at exit |
| Standard scoped task | overlay on the task folder | disk, per-session folder under the Switchboard work folder |
| Approved research | overlay on the project | RAM (`--tmp-overlay`), discarded at exit |
| High-risk / untrusted input | overlay on the input (replaces the throwaway copy) | RAM (`--tmp-overlay`), discarded at exit |

- Originals are never written by a sandbox. The changes folder is the session's diff (new and edited files, plus deletion markers) and is the input to review and apply.
- RAM changes count against the session's memory cap (swap is off). Disk changes need a Core watcher: each changes folder is capped at 2 GiB, and below 50 GiB free disk no new disk-backed session starts and running ones are paused (owner, 2026-12-15; the watcher is built, labelled Partly enforced, see below; nothing calls it yet).
- Editing part of a large file copies the whole file into the changes folder.
- The original must not change while an overlay sits on it; Core pauses Live monitoring for it or refuses to start the session.
- The overlay's internal work folder is left with mode 000; cleanup must restore permissions before removing it (session-folder removal does this; see below).
- Launcher support (built on `impl/launcher-overlays`): a spec's `Overlays` list names the original (lower), the changes folder and overlay work folder (both empty for RAM), and the mount point. Validation refuses: relative or unclean paths, an original that a mount rule refuses or that is a Flatpak app-files folder, only one of changes/work set, changes or work folders that overlap each other, any original, another overlay's folders or a mount source, a read-write mount over an original, and mount points that nest with each other or with plain mounts. The launcher opens every layer once (`O_PATH`), requires a directory, requires the changes and work folders to be inside a writable root, and passes the layers to bwrap as `/proc/self/fd/N`, so a path swap after the check changes nothing. Each layer descriptor is also given as `--ro-bind-fd FD DEST` before the overlay at the same mount point; bwrap closes bind descriptors after setup but not ones named by a `/proc` path, and without these binds the command inherited a directory handle on the original and could write it (found and fixed 2026-12-15; the overlay then covers the binds). Host evidence: `evidence/sandbox/overlay-host-tests-steamdeck-2026-12-15.txt`, `evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt`.
- The Switchboard work folder is `~/Switchboard/work` (owner, 2026-12-15). It is scratch: the Asset Registry never catalogues it, and it must not overlap Switchboard's own storage (database, Managed store). The check is `internal/home.CheckWork` (see the staging review contract); Core runs it at start (see Core startup below).

- Profiles (built on `impl/profile-overlays`): `RunProfile` mounts the work folder as an overlay at `/work`. Read-only, research and high-risk keep changes in RAM, so writes inside the sandbox succeed and are discarded at exit; a write past the memory cap ends the session (oom-kill) with nothing on disk. Standard sessions were refused here until the disk watcher existed; see the standard sessions bullet below. The high-risk throwaway copy is gone. Host evidence: `evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt`.
- Session folders (built on `impl/profile-overlays`; nothing calls them yet): each disk session gets `<work>/sessions/<id>/changes` and `<work>/sessions/<id>/overlay`, with a random 16-hex id. The work folder must be an absolute path that is not a symlink, owned by the user and private (no group or other access); `sessions` and every session folder are checked the same way and created mode 700. A session holds a lock (`flock` on its folder) while it runs; removal is refused while the lock is held. Removal works on open folder handles, never follows symlinks (a symlink is unlinked, its target left alone), refuses folders owned by someone else, opens up the kernel's mode-000 folder and read-only folders before removing them, and treats an already removed session as done. Host evidence: `evidence/sandbox/session-folders-host-tests-steamdeck-2026-12-15.txt`.
- Disk watcher (built on `impl/profile-overlays`; **Partly enforced**; used by standard sessions): a launch may carry a `DiskWatch` (session folder, limits, breach callback). Defaults: 2 GiB per session, 50 GiB free floor, checked every 2 seconds. Before bwrap starts, the launcher measures the session and the free space and refuses to start on a breach. While the session runs it measures again on every check; on the first breach it pauses the session (`systemctl --user freeze` on its scope), retrying on the next check if pausing fails, and reports the breach once. The caller decides what happens next (end the session or, later, resume it); after a paused run the launcher stops the scope. Usage is the space the files take on disk (allocated blocks, each hard-linked file counted once, symlinks never followed); if the changes folder cannot be measured that is a breach (fails closed). It is Partly enforced because it polls: a session can write more between two checks (51 MiB over a 32 MiB test cap at a 50 ms interval on the drill host), and a hard cap needs a disk quota, which needs root. Host evidence: `evidence/sandbox/disk-watcher-host-tests-steamdeck-2026-12-15.txt`.
- Standard sessions (wired on `impl/profile-overlays`; **Partly enforced**): `RunProfile` needs `Launcher.WorkFolder` (set before `Startup`; a change afterwards refuses the run) and refuses without it (`ErrNoWorkFolder`). Before anything starts it checks the free-space floor, makes a session folder under the work folder and locks it; the work folder is then mounted at `/work` as a disk overlay whose changes go to that session folder, with the disk watcher attached. On a breach the session is paused, then ended, and `RunProfile` returns `ErrDiskLimit`. The session folder is returned in `ProfileResult.Changes` and kept for review whether the session finished or was ended; the caller removes it with `RemoveSessionFolder`. A session that never started leaves no session folder. Every standard run is labelled Partly enforced (the watcher polls), with an extra reason if a breach could not be paused. The launcher refuses an overlay whose changes or work folder overlaps the original, in either direction. There is no resume after a breach: the session ends and its changes are kept for review (owner, 2026-12-15). Not built: the lock that keeps an original from changing under a session, and 7-day retention (see Core startup below). Host evidence: `evidence/sandbox/standard-sessions-host-tests-steamdeck-2026-12-15.txt`.

- Core startup (built on `impl/profile-overlays`; owner, 2026-12-15): `sb serve` calls `core.StartSessions` once, after it holds the single-instance lock. It resolves the work folder and runs `home.EnsureWork` against the Switchboard home and the registered originals (refusing any overlap, creating the folder mode 700), builds the launcher with the work folder as its only writable root and as `Launcher.WorkFolder`, then runs `Startup`. If the work folder is refused, `Startup` still runs so left-over scopes are recovered, but no work folder is set and agent sessions stay blocked. Any failure blocks agent sessions only; Core keeps running and prints `Agent sessions: blocked: <reason>`. Not built yet: a persistent original registry (serve passes no originals, so only the home overlap is checked today; a newly registered original must be rechecked against the work folder), the sessions status in health and `sb status`, and sending the recovery audit to the journal (it goes to stdout). Host evidence: `evidence/sandbox/core-sessions-host-tests-steamdeck-2026-12-15.txt`.
- Retention (owner, 2026-12-15; not built): each changes folder gets a review state (applied, discarded or unreviewed). Applied and discarded folders are deleted after 7 days. Unreviewed folders are never deleted without asking; they go on a cleanup list for the owner.

- Descriptors (built on `impl/profile-overlays`, 2026-12-15): the launcher starts the chain through its own executable under a marker `argv[0]`. In that child only, every descriptor above the handed-over ones is closed (`close_range`, with a `/proc/self/fd` fallback) before it execs the chain. The launcher's own descriptor flags are not changed, and descriptors opened by other goroutines during a launch still do not reach the sandbox. Unit evidence: a control child inherits a leaked pipe and the closer child does not. Host negative control: `no_fd_closer`.
- Core run path (built on `impl/profile-overlays`, 2026-12-15): agent runs go only through `core.Runner`. A request names a session ID, a target ID and one of the fixed profiles. It carries no host path, project or scope. Core resolves the principal, session, project, task and folder from its own records. It requires an exact `sandbox.run` grant whose digest binds the folder and the profile, and it starts the sandbox with its own verified launcher. A denied request never reaches the sandbox. Targets are registered through `Sessions.AdmitOriginal`, which rechecks the work folder against every registered original and the Switchboard home.
- Run records and restart recovery (built on `impl/profile-overlays`, 2026-12-15): before the launch base is taken and before the sandbox starts, `Runner` records the run (session, project, task, target, profile, state `preparing`). Once the session folder is locked, it records the folder (`running`). When the run returns, it records the end (`ended` or `not_started`). If a record cannot be written, the run does not start. At startup, after `Startup`, `sb serve` runs `Sessions.Reconcile`. Any record still `preparing` or `running` belongs to a dead Core, because the instance lock is held and left-over scopes were already recovered. Such a run is marked `abandoned`, its changes folder is kept for review, and each finding is reported. A folder that is still locked is left alone. A session folder with no record is reported and kept. Reconcile never removes anything and is idempotent. If the store cannot be read or updated, agent sessions are blocked. The records are an interim file store in `<home>/staging/runs` behind the `RunStore` interface; the SQLite decision is still open.
- Revocation while running (built on `impl/profile-overlays`, 2026-12-15): while a run is going, `Runner` rechecks it every second. The session must still exist with the same owner and project, and the `sandbox.run` request must still be allowed. Revoking the grant, ending the session or failing the recheck stops the sandbox (`ErrRunRevoked`), and the stop is recorded. Resources the run was issued are handled this way: a standard session's changes folder is kept for review and is never applied by the stop, the scope is stopped by the launcher, and the launch base stays in the run record. A revocation is noticed within one recheck interval, not instantly. Unit evidence only.

Restart recovery runs on every Switchboard start, before any session: `Startup` runs `Recover`, reports each cleanup to an audit callback, then runs a canary sandbox. Only then does it return the readiness token that `RunProfile` requires.

Run labels: **Enforced** only when the launcher started the sandbox and the startup checks passed. **Partly enforced** for Flatpak apps, for the research profile until the Gateway mediates its network, for the disk cap and free-space floor (a polling watcher), or when the scope state could not be read after the run. **Not enforced** when the sandbox did not start or the checks did not pass. A label is never set from configuration alone.

## Failure behavior
If requested isolation is unavailable, refuse or require explicit owner-approved lower-assurance mode under policy. Never silently downgrade to unrestricted execution. Sandbox failure stops/contains task without committing partial output to authoritative locations.

## G1 evidence
For each runtime/native app, classify filesystem, process, network, resource, credential and IPC controls as enforced, partly enforced, declared-only or unavailable.

## Acceptance
Escape/path attempts fail; bypass attempts fail where controlled; credentials/sockets are not exposed; resource limits are enforced where claimed; exit revokes access; output is captured before cleanup; remote inference is never described as locally sandboxed.
