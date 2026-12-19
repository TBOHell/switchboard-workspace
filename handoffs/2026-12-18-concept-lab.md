# Concept Lab — explicit saves and owner review

2026-12-18, Galileo SteamOS KDE Linux amd64, Go 1.27.5, impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No merge, publication, installed catalog upgrade or experiments on live data.

## Use

Open Switchboard Concept Lab, import Sample notes and grant read access. Choose Remember / review and confirm saving this revision. Choose it again to review the suggested link between Progressive Knowledge Enrichment and Source links. Select the line and accept or reject. Reopen the sample with new read consent to view the latest decision or correct it. Forget previews the number of current revision matching lines, links and review events. It removes those catalog records only. Backup copies may survive.

The additional KDE shortcut runs build/desktop-preview-vVoPX9VG/start --concept-lab. The app initializes ~/.local/share/switchboard-concepts-lab only on first launch. The normal Switchboard.desktop still points to build/desktop-preview-EGuqxzIU/start. Keep the homes separate. Do not open the newer catalog with old software. A separate lab launcher can be generated with bash scripts/concept-lab-launcher.sh followed by the new packaged preview directory as its argument.

## Changes

- ADR-0049 moved to decisions/accepted. Updated proposed index, status/decision-register.md and status/phase-b-progress.md.
- internal/sqlitestore/002_concepts.sql, migration.go and migration_linux_test.go add explicit transactional upgrade and version verification. Snapshot recreation can reorder indexes. Compare exact definitions in sorted order and verify both migration checksums. Only fresh lab initialization calls the upgrade in the preview.
- internal/core/remember_linux_amd64.go and remember_trial_linux_amd64_test.go bind a save to the authorized project, asset, revision and digest. The catalog stores seed labels and aliases with method version, line coordinates, same-line proposals and append-only review events until explicit removal. The trial reconstructs expected evidence and compares stored records before exposing reviews. The initial insert bug was corrected by inserting both mentions before each link.
- internal/core/window_linux_amd64_test.go and window_store_linux_amd64_test.go, scripts/rehearse-library.py, scripts/concept-lab-launcher.sh and tests/verify_preview_restart.py add separate lab entry, single-use action confirmations and modal review. Both driver scripts include upgrade and recovery checks.

## Evidence

Both SQLite candidate race suites and the offline verification including race, vet and smoke passed. Additional rehearsal vet, three binary govulncheck scans, desktop validation, packaged restart tests and offscreen Tk controls with simulated consent passed. Disposable tests exercised rollback, invalid checksum, altered labels, changed authority, revoked reads, stale confirmation, rejection after acceptance, snapshot reopen and forget. The prior desktop binary refused a disposable v2 catalog without changing DB bytes. A separate revision 2 check required fresh opt-in. The fixture catalog snapshot grew from 24,576 to 77,824 bytes including schema overhead. This is not a per-document cost.

Extract build/latitude-trials-memory.tar.gz outside Git on local storage. Run bash run.sh "$PWD" from its extracted directory on the Latitude. SHA-256 9ef21c3ee3c1c34857d42a057177309ab644bd6c12d5881671caa46dd3fb7c1a. Offline packaged smoke passed six upgrade and six review recovery runs here. No target measurements yet.

## Remaining work

Only bundled samples are supported. Current revision reviews persist, while older revision records are suppressed and cannot yet be individually forgotten through the window. Review decisions appear in the review dialog. Raw term matches and Compare still describe literal mentions independently of review. No saved cross-project relationships, model or automatic processing. A snapshot reopen drill used the same synthetic managed root. Full encrypted migration recovery after physical relocation remains open. The installed v1 catalog must stay unchanged without separate approval. Extend prior revision management and test explicit recovery bindings before considering any installed migration.
