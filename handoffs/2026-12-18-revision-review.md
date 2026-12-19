# Managed revision review

2026-12-18. Galileo SteamOS KDE Linux amd64, Go 1.27.5. Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No merge, publication, live Library testing or Latitude measurements.

## Changes

- ADR-0046, status/decision-register.md and status/phase-b-progress.md record the owner's approval. The previous document-check handoff's permission question is resolved.
- internal/library/registry.go exposes detached single-project revision history. In internal/core, revision_linux_amd64.go and its tests, discovery_linux_amd64.go and owner_read_linux_amd64.go bind revision evidence to the original import and project. Changed bytes require one confirmation in a current owner session. The controller consumes the prompt on the next action. Revision-bound reads and old catalog matches become invalid. There is no background queue, model call or snapshot of previous bytes.
- The window and window_recovery rehearsal controllers, scripts/rehearse-library.py and tests/verify_preview_restart.py implement review and restart checks. Each approved edit adds journal evidence. SQLite and the journal remain separate writes. An interruption can require independent recovery. Preserve the entire home. Never infer approval from an incomplete record.
- Updated the existing KDE shortcut after comparing it with the last installed launcher. Close any older window and start build/desktop-preview-OLVVby43/start via the shortcut. The earlier build/desktop-preview-pI58dL9U is preserved but cannot discover revised assets. The preview still handles bundled samples only. Use Check document, Review change, then Reopen.

## Checks

Offline race suite, vet including rehearsal, smoke checks and main module govulncheck passed. Both driver trial race suites passed. Six packaged launches in a network namespace tested stale text, missing and unsafe sources, repeat edits, cancelled and replayed confirmations, fresh consent, stable identity, restart and incomplete or missing journal evidence. Hidden Tk controls with simulated confirmation passed in temporary storage. The simulated interrupted journal is a fixture, not a power-loss test. Desktop entry validation passed.

## Next

Keep content retention open. External edits can destroy earlier bytes before detection. Restoring them requires separate permission to retain content before edits, plus storage, recovery and deletion rules. Continue to withhold stale results. Hardware and Ubuntu KDE checks await the Latitude.

## Latitude trial archive

scripts/run-latitude-trials.sh adds TestManagedRevision. The first smoke run under the workspace correctly refused a managed edit under Git. A fresh private directory under /var/tmp passed all packaged smoke checks offline, including three revision runs per driver binary. The revision test itself uses the in-memory registry. Durable restart coverage comes from the desktop controller test. Extract build/latitude-trials-revision.tar.gz outside Git on local storage. Run bash run.sh "$PWD" from the extracted kit on the Latitude. SHA-256 1b161ba9ac4a27f59ea64c233d1342d9024e9e85c499d7a8d0e2c80fa4f6d086.
