# Handoff — agent-operated application instances proposed and drilled (2026-12-15)

**Branch:** `impl/app-instances`, from `impl/apply-path` at `ea1c65c`. `main` not touched. No component code changed; a drill program and documentation were added.

## Owner direction

The owner pasted "Architectural Direction: Managed External Applications" (agents operating real applications such as a browser) and asked for the smallest sound step without a second permission system or a diverted milestone. The owner approved ("yes to all"): a proposed ADR, installing a Chromium-family browser on the drill host for the drill only, and running an offline drill.

## Done

- `decisions/proposed/ADR-0029-agent-operated-application-instances.md`: no new component; per-session instances separate from the agent; throwaway profile; ADR-0025 grants only; outputs through staging; pipe control channel, no TCP; headless first. Lists six conflicts with existing decisions and now the drill results. Indexed in `decisions/proposed/README.md`, `status/decision-register.md`, `status/open-questions.md` (item 8).
- Installed `org.chromium.Chromium` 159 (system Flatpak) on the drill host.
- G1 ninth follow-up: `scripts/g1-drills/run-followups9.sh` + `scripts/g1-drills/chromium-offline/main.go`; evidence `evidence/g1/g1-followup9-chromium-offline-steamdeck-2026-12-15.txt`.

## Evidence (host, one run)

- Headless Chromium ran under the unchanged launcher, offline, driven over `--remote-debugging-pipe`; read the page, downloaded into the outbox, exit 0, nothing left behind. Outbox to sealed submission verified; an edit afterwards was detected as tampered.
- Network: `net::ERR_INTERNET_DISCONNECTED`.
- `/var` is a refused mount source, so the Flatpak files had to be copied (395 MB).
- Chromium's own sandbox cannot start (userns disabled inside); `--no-sandbox` was needed.
- A CDP holder can open the browser profile through `file://`.
- One page: ~312 MiB, 141 of 256 tasks.

## Open questions for the owner

ADR-0029 decision request: items 1–9 and open questions 1–6. New from the drill: copy the Flatpak files versus a narrow launcher exception for read-only Flatpak app folders; accepting `--no-sandbox` (outer bwrap as the only boundary) for local pages and how to label it for the web.

## Next action

Owner review of ADR-0029. Earlier open items stay open: apply-path decisions (a)–(d), research DNS and certificates, then the apply handler, no-overlap check, launcher overlay mounts and disk watcher.
