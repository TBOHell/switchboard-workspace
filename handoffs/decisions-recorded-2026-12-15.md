# Handoff — owner decisions recorded (2026-12-15)

**Branch:** `impl/app-instances`. `main` not touched. Documentation only; no code changed.

## Owner direction

After a walkthrough of open decisions, the owner approved every recommendation ("Your recommendations keep working").

## Done

- ADR-0029 moved to `decisions/accepted/` with an *Owner decisions* section: items 1–9 approved; read-only mount of a system Flatpak app's files folder (never `flatpak run`), `--no-sandbox` for local pages labelled Partly enforced, open web after the Gateway, a Gateway browsing route type (docs only), narrow broker operations, a Tool Chest operator field, visible instances deferred. The earlier handoff `handoffs/app-instances-2026-12-15.md` still names the old `decisions/proposed/` path; it is kept as written.
- ADR-0028: item 7 amended for agent-operated apps; owner-approval paragraphs for the apply-path decisions (a)–(d) and the research profile's fixed `/etc` list (e).
- `status/decision-register.md`, `status/open-questions.md` (item 8 resolved, Staging decisions recorded), `decisions/proposed/README.md`.
- `docs/specifications/staging-review-contract.md` section 9: decisions (a)–(d). `docs/specifications/tool-chest-contract.md`: operator field. `docs/specifications/network-gateway.md`: browsing routes (docs only).

## Not decided

ADR-0018, ADR-0020, ADR-0021, ADR-0022, ADR-0024 and the draft 0.1 interface stay open; the owner will take them one at a time later.

## Next action

Build the approved launcher changes on a new task branch with unit and host tests: the research profile's fixed `/etc` list, then the read-only Flatpak app-files mount. Then the work-folder setting with its no-overlap check and the whole-submission apply handler.
