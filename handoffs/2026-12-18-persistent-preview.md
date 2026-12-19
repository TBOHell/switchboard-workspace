# Persistent bundled preview

December 18, 2026. Valve Galileo, SteamOS Linux amd64 KDE, Go 1.27.5, impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus local uncommitted work. No production driver selection, live deployment, publication or Git integration.

## Authority and implementation

[ADR-0045](../decisions/accepted/ADR-0045-persistent-managed-discovery.md) resolves durable owner discovery. See status/decision-register.md and status/phase-b-progress.md. Current project and root policy, immutable import evidence and the registry must agree. Explicit inspection restrictions remain effective. No content is opened at list time. A file changed outside Core may remain listed. Retrieval rechecks the version and denies stale contents. The first implementation admits original managed revision 1 and withholds later revisions until verified revision lineage is available.

- internal/journal/journal.go supplies a consistent read-only snapshot. internal/core/intake_linux_amd64.go, discovery_linux_amd64.go, owner_read_linux_amd64.go and discovery_linux_amd64_test.go enforce the checks. Existing referenced-file policy stays separate.
- internal/core/retrieval_trial_linux_amd64_test.go and recovery_trial_linux_amd64_test.go exercise reopening without adding per-asset permissions. A separately restored root still needs review.
- internal/core/window_linux_amd64_test.go, window_store_linux_amd64_test.go, scripts/rehearse-library.py, scripts/build-library-preview.sh and tests/verify_preview_restart.py implement and test a separate saved sample Library. Only the packaged window persists samples. The development script and --self-test remain disposable.

## Desktop and recovery

The verified KDE shortcut ~/Desktop/Switchboard.desktop now points to build/desktop-preview-0oohK6Tb/start. The previous snapshot remains in build/desktop-preview-K6Qb2Z0H. Existing windows keep the version they launched. The packaged preview uses modernc.org/sqlite v1.64.0 as a provisional test driver without changing go.mod. scripts/build-library-preview.sh builds another private snapshot using cached modules. It does not install or update the shortcut.

On first ordinary launch, the packaged preview creates ~/.local/share/switchboard-bundled-preview with catalog.db, private journal, projects and Library. It holds an exclusive directory lock and refuses to initialize over an existing home. Keep the entire folder intact. If unavailable, close other preview windows and inspect independently. Never reset, regenerate or relocate it automatically. To roll back the interface use the previous build's launcher, which does not open this home. Do not transfer this test home as a live installation.

## Verification and next steps

A three-process packaged test in a network namespace used a private temporary home, checked identical citations and unchanged manifest and journal, then verified missing evidence denial. Two hidden Tk launches with simulated consent confirmed Import then Reopen, fresh consent and cleared excerpts on switch. The driver race trial passed three times per candidate including SQLite close/reopen and independent restore. The offline verifier, rehearsal vet and desktop entry validation passed. Existing portable archives predate this change.

Next address stale and missing document status after consent, verified revision transitions and cross-directory restoration review. Real user files remain outside this bundled rehearsal. Ubuntu KDE, power interruption, live backup coordination and driver selection remain open.
