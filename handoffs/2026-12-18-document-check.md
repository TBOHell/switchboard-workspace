# Saved document checks and interrupted writes

December 18, 2026. Galileo, SteamOS KDE Linux amd64, Go 1.27.5. Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No production merge, external publication or live data tests.

## Changes and use

- internal/core/retrieval_linux_amd64.go and owner_read_linux_amd64_test.go check a consented source against its current observation. Only the owner controller sees the result. Denial stays generic. No automatic monitoring or new revision.
- internal/core/window_linux_amd64_test.go, window_recovery_linux_amd64_test.go, scripts/rehearse-library.py and tests/verify_preview_restart.py add Check document, clear displayed text on failed verification and pause new sample imports when receipts or directory entries disagree. Rechecking a restored matching document permits a fresh search. A changed, missing or unsafe source remains unavailable. The safety check for exact folder layout only applies to this dedicated rehearsal home.
- internal/staging/managed_linux_amd64_test.go forces a real partial write in a child with a file-size limit. internal/core/interruption_trial_linux_amd64_test.go forces writer exits during staging and after publication but before registration. scripts/verify-library-drivers.sh and scripts/run-latitude-trials.sh include both process cases.

The existing KDE shortcut points to build/desktop-preview-pI58dL9U/start. The earlier build/desktop-preview-0oohK6Tb is preserved. Close an old window before using the updated shortcut. Both versions use the same private bundled preview home. Do not reset that home or remove pending files. Preserve the full directory before independent investigation.

## Evidence

Normal and offline verification, race tests, vet including rehearsal, desktop entry validation, formatting and main-module govulncheck passed. Both trial drivers passed three runs each at both interruption points. Three packaged launches in a private test home verified changed, missing, symlink, restored, revoked and missing receipt cases. Hidden Tk control testing with simulated consent verified passage clearing, disabled controls and recovery. The final missing-receipt guard was checked through the packaged controller. File-size limits do not simulate a full disk, and process exits do not simulate hardware power loss.

The new build/latitude-trials-interruption.tar.gz passed a packaged smoke run in a network namespace. SHA-256 e8fffa2215fbf654b9a249953bdca2265e476010122df10e00553d938ff36054. Keep the whole extracted structure. Run bash run.sh "$PWD" on the Latitude from the extracted directory. Target evidence remains open.

## Owner decision needed

ADR-0042 allows reads. ADR-0044 permits one import. Neither permits a new revision after an external edit. Recommend a separate explicit owner action for an existing managed text document in one project. Present old and new fingerprints and sizes, confirm the same asset, recheck source stability and authority before registration, then bind a new revision to that identity without changing file bytes. Preserve old revision evidence, mark dependent results stale and require new read consent. Do not promise restoration of prior bytes without a verified snapshot. Missing files, uncertain identity, conflicting policy and multi-project edits remain blocked for review.
