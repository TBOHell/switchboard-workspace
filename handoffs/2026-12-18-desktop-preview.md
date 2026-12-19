# Galileo KDE desktop preview

2026-12-18, branch impl/cycle-0-integrated-foundations, base 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. SteamOS Linux amd64, KDE. No merge or publication.

[ADR-0044](../decisions/accepted/ADR-0044-one-time-managed-import.md), status/decision-register.md and docs/implementation/cycle-1-managed-intake.md record approval for selected-file preview and one confirmed import. No blanket write or read permission follows.

Updated internal/core/window_linux_amd64_test.go and scripts/rehearse-library.py for bundled document selection, cancellation, one-use confirmation and a scrollable inspector. The prototype remains test-backed and disposable. It reads bundled copies of the V1 roadmap and foundational principles plus synthetic notes. It never accepts arbitrary host paths. No real-file policy or production installation is active.

Installed the user-requested executable ~/Desktop/Switchboard.desktop with a prebuilt offline snapshot in build/desktop-preview-FJtzs6cr under this workspace. The .gitignore entry excludes private build snapshots. Keep this folder in place for the launcher. The desktop entry is machine-specific. To retire the shortcut, remove the desktop entry separately from the build. No user Library migration is needed. Rebuild separately for Ubuntu KDE.

Verified desktop-file-validate, rehearsal-tag vet, controller self-test in an isolated network namespace, hidden Tk import, search, open and revoke for all three documents and a visible launch from the desktop entry. No Latitude or live-file evidence. Next implement the trusted chooser and operation-specific authorization for real files, review durable manifest and recovery policy and run the Latitude gates before live use.
