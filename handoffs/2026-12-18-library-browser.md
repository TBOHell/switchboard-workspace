# Concept Lab browser experiment

2026-12-18, Galileo SteamOS KDE Linux amd64, Go 1.27.5, impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No merge, publication, catalog migration or live data testing.

## Design direction

Anyone should be able to find, open and understand a document without knowing how the Knowledge Engine works. The conventional file browser is the first experiment. Keep interactions replaceable independently of identity, storage, policy and retrieval. ADR-0035 and ADR-0037 apply. No permanent layout or GUI toolkit decision.

## Use and scope

Close any older lab window and launch Switchboard Concept Lab. Double-click Sample notes, approve saving a local copy if prompted, and allow session read access. Read the full document. Use Topics, type PKE and choose Evidence. Close document ends access. Try a second sample and Compare. The toolbar searches names in the current view or exact text in the open document. Ctrl+F focuses search. Alt+Left and Alt+Right navigate, Alt+Up moves up. Recent, Favorites, view and theme are session-only. Storage reports known logical sizes. No system-wide search, arbitrary files, editing, live backups or model integration.

The validated KDE lab launcher now points to build/desktop-preview-o3ErpSL7/start --concept-lab. Its Open classic view action adds --classic. Both interfaces share the same isolated lab catalog. Close one before using the other. Prior build desktop-preview-vVoPX9VG remains available. The ordinary Switchboard.desktop shortcut is unchanged.

## Changes and evidence

- scripts/library-browser.py implements the replaceable navigation and reading interface. scripts/rehearse-library.py selects the layout and shares review and comparison dialogs. scripts/build-library-preview.sh and scripts/concept-lab-launcher.sh package and expose both modes.
- internal/core/window_linux_amd64_test.go adds a rehearsal-only full document read for the already approved, bounded, current source. The controller accepts no caller paths. tests/verify_preview_restart.py verifies denied, current, stale and revised content.
- tests/verify_browser.py exercises Tk interactions via a private test home. It requires a graphical session and the packaged directory as argument. The tests use simulated consent. They do not establish usability with a new user.
- Packaged offline restart, comparison and retention trials, hidden desktop browser and classic mode, offline verification with race tests, vet including rehearsal, preview binary vulnerability scan, formatting and desktop entry validation passed. Window-only samples at 1100 by 695 and 800 by 530 are in build/latitude-trials-checks as files.png, grid.png, reader.png and small.png. No physical Latitude evidence.

## Next

Observe whether a first-time user can open a sample, return to the file list and find a related passage without coaching. Adapt labels and navigation based on that evidence. Keep other layouts possible. Leave actual project grouping, durable favorites, global search and wider access behind their existing data and authority decisions.
