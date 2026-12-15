# Handoff — sandbox hardening after two independent reviews (2026-12-15)

**Branch:** `impl/sandbox-hardening`, from `impl/m1-agent-operations` at `d5b0a8c` (PRs #6 and #7 merged). `main` not touched.

## Owner direction

The owner pasted two independent reviews ("Independent Review" findings 1–4; "Independent Blind Review" H1, H2, M1–M4, L1, L2). Standing instruction: "go with your recomendations keep working"; pushes of task branches are approved.

## Triage

| Finding | Status |
|---|---|
| R1 F1: mounts writable by default, caller-supplied home, check-then-mount race | Fixed here (access modes, trusted host, pinned descriptors, writable roots) |
| R2 M3: denied sources checked one way; `/etc`, `/var`, `/root`, X11/ICE missing | Fixed here |
| R1 F2: descriptor sweep changes the whole process | Kept on purpose; documented in code; new test that handed-over descriptors still arrive |
| R1 F4 / R2 L1: stale status docs | Fixed here |
| R1 F3: recovery not run | Partly stale: `Startup` runs it, but Core does not call `Startup` yet; no reboot drill |
| R2 L2: `reflect.DeepEqual` on `time.Time` (`internal/agentops/entry.go`) | Not changed; low priority |
| Durable storage, Core orchestration order, UID-only IPC, apply path, single vs multiple users | Owner-level; see questions |

## Files changed

- `internal/sandbox/bwrap.go`: `Access` (unset / read-only / read-write; unset is refused); descriptor mounts (`--bind-fd` / `--ro-bind-fd`) with fd > filter fd and unique; refused sources extended and checked both ways, with the home-under-`/var` exception.
- `internal/sandbox/launcher.go`: `Host` from `os/user` and `/run/user/<uid>` (`TrustedHost`); `Launcher.WritableRoots`; `prepare` pins each source with `O_PATH`, checks its real path and that it is the same file, refuses read-write sources outside the roots, then hands the descriptors over as `ExtraFiles` after the filter. Documented the descriptor sweep.
- `internal/sandbox/profile.go`: no caller-supplied host; readiness records host and roots; the high-risk scratch root must be inside a writable root, checked before copying.
- Tests: `bwrap_test.go`, `launcher_test.go`, `profile_test.go`, `host_test.go`, `host_profile_test.go`.
- Evidence: `evidence/sandbox/hardening-host-tests-steamdeck-2026-12-15.txt` (new).
- Docs: `docs/specifications/sandbox-manager.md` (Mounts section), ADR-0028 evidence, `status/decision-register.md`, `status/open-questions.md`, `status/phase-b-progress.md`.

## Evidence

**Unit evidence:**
- Refusals: no or unknown access mode, each new refused source and its parents, descriptor collisions and caller descriptors, a caller-supplied home or runtime directory, symlinks into refused paths, missing sources, writable mounts outside the roots or through a link escaping them, bad roots (`/`, relative, missing).
- Readiness is invalidated when roots or host change.
- A high-risk scratch root outside the roots is refused with no copy made.
- A pinned descriptor still points to the original object after a rename and symlink swap; a removed directory is refused.
- `ExtraFiles` still reach a child after the sweep.

**Host enforcement, drill host only (Steam Deck, bwrap 0.12.0, systemd 261):** whole host suite 3 runs, 540 PASS (subtests included), 0 FAIL, 0 SKIP, 0 `sb-sandbox-*` units afterwards. Descriptor mounts work for folders and a single file; only fds 0–2 inside the sandbox.

**Not host-tested:** the swap race itself (the window is inside `Run`; covered by the unit test of the pinning). `go test -race` runs only in CI (no C toolchain here).

## Questions for the owner

1. **Writable roots:** Core must now configure them. Which folders: the Switchboard worktree folder only, or also project folders for standard tasks?
2. **Other top-level folders:** `/opt`, `/srv`, `/mnt` and `/media` stay allowed as read-only sources. Keep that?
3. **Review items outside the sandbox:** durable storage (ADR-0006/0020), Core orchestration order, UID-only IPC versus a broker, the apply path, single versus multiple users. Which comes next?
4. Still open from slice 4: research DNS and certificates (I recommend waiting for the Gateway); the high-risk copy caps (1 GiB, 100,000 files) were my choice.

## Next action

Owner reviews the PR `impl/sandbox-hardening` → `impl/m1-agent-operations` and answers the questions; then Core wiring (`Startup` at start, writable roots).
