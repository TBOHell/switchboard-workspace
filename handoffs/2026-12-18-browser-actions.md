# Browser actions and scoped search

2026-12-18. Galileo, SteamOS KDE Linux amd64, Go 1.27.5. Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No merge, publication, installed schema changes or live document experiments.

## Trial

Close the old Concept Lab and reopen its validated desktop shortcut. It uses build/desktop-preview-ei9GwmoF/start --concept-lab. The previous browser build desktop-preview-o3ErpSL7 remains intact. Classic mode remains available for the original bundled workflow. Switchboard.desktop is unchanged.

- scripts/library-browser.py and scripts/lab-actions.py retain the top bar, navigation and status frame during ordinary navigation. Selection updates details. A theme change still rebuilds the view. Saved locally opens Saved. Project and tag links select the corresponding scope. The field selector and Within dropdown work together. Metadata filters as you type. Press Enter or Search for case-insensitive content matches in the current scope. This is a synchronous foreground scan, with separate source grants opened and ended for each saved file. No background indexing. Large libraries need bounded asynchronous work.
- The explicit Open action including double-click requests the current single-document read under ADR-0042. Close ends access. Opening a bundled sample does not import it. Save copy asks separately. Managed reads still require the Core approval bundle. No automatic retention or agent access.
- Right-click the list or use New / import. Project creation writes a new restricted manifest without roots, roles, network access or indexing. Use Link to project on a saved document. A project link is an organizational reference under Project P's authority and does not grant another project source access. Tags and references are add-only in this trial.
- Drop a single disposable UTF-8 .md or .txt file up to 1 MiB outside Git. Confirm the verified copy. Keep the original. Aliases, duplicate filenames, unsafe locations and changed selections are refused. Use test material only. Private data protection, complete backup coverage and production import deployment remain open. scripts/build-library-preview.sh uses the optional pinned tkinterdnd2 0.4.3 wheel in build (SHA-256 checked) for TkDND 2.9.4 Linux x64. Without it the file chooser still works.
- internal/core/manifest.go and window, window_organize and window_recovery Linux rehearsal files add owner-only actions, project labels, private organization journal, storage estimates and saved document discovery. Storage is a logical size estimate. Preserve the entire lab home including project manifests and private/organization.jsonl.
- docs/specifications/local-ai-librarian.md tracks the requested two-sentence summary. No inference or summary placeholder shipped.

## Evidence and next work

tests/verify_browser.py exercised a temporary GUI with simulated confirmations, TkDND's registered generic event handlers and a synthetic decoded file list, scope combinations, linked details, file creation, popup-free double-click, access expiry and revisions. tests/verify_preview_restart.py exercised temporary offline restarts, persistent links, copy verification, aliases, collision, source changes and unchanged originals. The offline suite, rehearsal race and vet, Go binary vulnerability scan and desktop validation passed. The Go binary scan does not cover the native Tk extension. No end-to-end Dolphin drag, human flicker assessment or Latitude evidence yet.

Next verify physical drag behavior and perceived flicker in KDE. Keep the two-sentence summary behind source and model gates. Rehearse full recovery of the separate organization records and linked project manifests before real data use.
