# Handoff — sandbox launcher, slice 4: session wiring (2026-12-15)

**Branch:** `impl/sandbox-launcher` (slice 1 `7ca8f0b`, slice 2 `6ba9a11`, slice 3 `d7c8be0`). `main` not touched.

## Owner decisions this session

- "aprove all" (2026-12-15) approved three session-wiring recommendations:
  1. Profile settings, all keeping the base protections:
     - read-only inspection: project read-only, no network, 1 GiB / 64 tasks / 100% CPU / 15 min;
     - standard scoped task: task folder read-write, no network, 2 GiB / 256 / 200% / 60 min;
     - approved research: project read-only, network allowed (Gateway later), 2 GiB / 256 / 200% / 60 min;
     - high-risk: throwaway copy only, no network, 1 GiB / 128 / 100% / 30 min.
  2. Recovery runs on every Switchboard start before any session; each cleanup gets an audit-log line.
  3. Labels: Enforced only when the launcher started the sandbox and the startup checks passed; Partly enforced for Flatpak or when any check is missing; never from configuration alone.
- "do what you reccomend": slices stay on this branch, then one PR.

## Files changed

- `internal/sandbox/profile.go` (new):
  - `Profile`, `ProfileSettings`, the approved profile table, `Settings`.
  - `Host`, `CurrentHost`.
  - `Level` (enforced, partly-enforced, not-enforced), `Label`, reason strings, `FlatpakLabel`, and the pure `label` rule.
  - `Readiness` (unexported fields; only `Startup` makes one) and `Launcher.Startup`: requires an audit callback, runs `Recover`, audits each cleanup, stops on a recovery error, then runs a `/usr/bin/true` canary that must exit 0 with Result `success`.
  - `ProfileLaunch`, `ProfileResult`, `Launcher.RunProfile`: refuses a missing, forged or other-launcher readiness, validates the spec before and after resolving symlinks, makes the high-risk copy, runs, and labels the result.
  - `throwawayCopy`: copies under a separate scratch root (must not overlap the work folder), permission bits only, `O_NOFOLLOW`/`O_EXCL` writes; refuses symlinks, special files, more than 100,000 files or 1 GiB.
- `internal/sandbox/bwrap.go`: `Spec.Network`; `--share-net` follows `--unshare-all` only when set. Default output unchanged.
- `internal/sandbox/profile_test.go` (new): unit tests.
- `internal/sandbox/host_test.go`: probe mode `write`; `EROFS`, `EACCES` names.
- `internal/sandbox/host_profile_test.go` (new): five host tests, each with a control.
- `evidence/sandbox/profile-host-tests-steamdeck-2026-12-15.txt` (new).
- Docs: `docs/specifications/sandbox-manager.md` (status, profile table, recovery, labels), ADR-0028 (evidence and owner approval), `status/phase-b-progress.md`.

## Evidence

**Unit evidence:** the profile table equals the approved values; the network flag position; the label rules (8 cases and Flatpak); every refusal before a process starts; `Startup` without an audit callback; `Startup` stopping when recovery fails; the throwaway copy (setuid and sticky dropped, original untouched, cleanup after `chmod 0`) and its refusals (symlink, fifo, file cap, byte cap, unreadable file, bad scratch root), each leaving nothing behind.

**Host enforcement, drill host only (Steam Deck, bwrap 0.12.0, systemd 261):** see the evidence file.
- Startup with no orphans: ready, nothing audited.
- Read-only and research: write to `/work` gives EROFS; standard (control) writes the original.
- High-risk: writes only the copy; cleanup removes it and leaves the scratch root empty.
- Network: only research sees more than loopback; labelled partly-enforced. The others are enforced.
- Startup with a live owner's scope: left alone, not audited. After that owner is killed: scope killed, audited, 0 survivors.
- Whole host suite: 3 runs, 180 PASS, 0 FAIL, 0 SKIP; 0 `sb-sandbox-*` units afterwards.

**CI:** host tests skip, so CI adds unit evidence only. `go test -race` runs only in CI.

## Gaps

- Research has no DNS or certificates: the sandbox has no `/etc`. Only interface visibility was tested.
- No audit-log writer exists; `Startup` calls a callback.
- No Gateway; research network is not mediated.
- No extra toolchain mounts (for example `/usr` subsets beyond the base, language runtimes in home).
- No reboot drill.
- No caller yet: nothing in Core calls `Startup` or `RunProfile`.

## Questions for the owner

- The high-risk copy caps (1 GiB, 100,000 files) were my choice, not an approved value. Keep or change?
- Research DNS and certificates: mount a read-only `/etc/resolv.conf` and the CA bundle now, or wait for the Gateway?
- Merging the PR (`impl/sandbox-launcher` → `impl/m1-agent-operations`, slices 1–4) needs your approval.

## Next action

After the owner's answers: add an audit-log writer and have Core call `Startup` once at start, then `RunProfile` per session.
