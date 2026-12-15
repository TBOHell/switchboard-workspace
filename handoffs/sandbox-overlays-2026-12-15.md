# Handoff — copy-on-write work folders decided (2026-12-15)

**Branch:** `impl/sandbox-overlays`, from `impl/m1-agent-operations` at `b51274e` (PR #8 merged). `main` not touched. Documentation and evidence only; no code changed.

## Owner direction

Walking through writable roots (hardening handoff, question 1), the owner raised that full copies for several agents on several projects at once could fill the disk. Copy-on-write overlays were proposed and drilled. The owner chose the mix ("That mix does work"), and liked the hardware limits, easy cleanup and that the changes folder is the diff.

## Decision

- Agents never write originals. Each work folder is a bwrap overlay; writes and deletes go to a per-session changes folder, which is the diff that review and apply read.
- RAM changes (`--tmp-overlay`, counted against the memory cap, gone at exit): read-only inspection, approved research, high-risk (replaces the throwaway copy and its caps).
- Disk changes: standard sessions, under a Switchboard work folder.
- The work folder is never catalogued by the Asset Registry; results reach originals only through the apply path as new revisions of the same asset.

Recorded in ADR-0028, `docs/specifications/sandbox-manager.md` (new section), `status/decision-register.md`, `status/open-questions.md`.

## Evidence

`evidence/sandbox/overlay-drill-steamdeck-2026-12-15.txt`: hand-run bwrap drill, not the Go launcher.
- Disk overlay: original untouched; changes folder held only the edited and new files plus a deletion marker.
- RAM overlay in a 256 MiB scope: 150 MB write passed, 400 MB was oom-killed; negative control at 1 GiB passed.
- Cleanup finding: the overlay work folder keeps a mode-000 directory; restore permissions before removing.

## Open questions for the owner

1. Resolved (owner, "Aprove all"): the work folder is `~/Switchboard/work`, not overlapping Switchboard storage.
2. Resolved (owner, "Aprove all"): 2 GiB per-session disk cap; 50 GiB free-disk floor refuses new disk sessions and pauses running ones.
3. From the hardening handoff: writable roots are settled by the overlay decision (only `~/Switchboard/work` is written); `/opt`, `/srv`, `/mnt`, `/media` stay allowed read-only and `/run/media` stays refused (owner, "your recomendations"; tests added). Still open: which non-sandbox review item is next; research DNS and certificates.

## Next action

Build overlay mounts in the launcher (`--overlay-src` with `--overlay` or `--tmp-overlay`), a host test that repeats the drill through `RunProfile`, changes-folder cleanup, and drop the high-risk copy. The disk watcher waits for the cap and floor values.
