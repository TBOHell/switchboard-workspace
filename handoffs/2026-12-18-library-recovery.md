# Independent Library recovery trial

December 18, 2026 on impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. Valve Galileo, SteamOS Linux amd64, Go 1.27.5. No changes to the installed preview, live data, Git history or production authorization.

## Findings and changes

- internal/journal/journal.go and journal_test.go. Lookup previously opened the writer lock and created missing files or reset permissions. Lookup now uses a shared lock on an existing read-only descriptor. Writers also take the matching exclusive lock. Private single-link files are required. Shared or aliased journal files are refused without repair. Oversized records fail before append so the journal stays readable. An absent journal still means no record for Lookup. Recovery must explicitly require the relevant receipts.
- internal/core/recovery_trial_linux_amd64_test.go and retrieval_trial_linux_amd64_test.go. A quiescent writer snapshots SQLite and bundles a synthetic managed document, project declaration and journal. A fresh test process restores into an independent directory, refuses a second restore over it and checks identity, project scope, revision, intent, receipt, manifest location and content digest. An old receipt cannot automatically authorize the restored location. This trial does not coordinate concurrent edits or grant durable discovery.
- scripts/verify-library-drivers.sh and scripts/run-latitude-trials.sh now package Core with both candidates and the fixture. Keep all extracted directories together. On the Latitude, extract build/latitude-trials-recovery.tar.gz to a new private folder on local SSD and run `bash run.sh "$PWD"` inside the extracted directory. SHA-256 is 361ad2bd124a23a397556df8d406ffbb41cc138650b05e603be35c073e7ade52. The older baseline kit remains separate.

## Evidence and next step

The full offline verifier passed. Driver race tests and packaged network-isolated smoke tests each passed three recovery trials per driver. An initial driver invocation hit a shell parse error while its source was changing. The unchanged final script passed syntax checks and the complete rerun. Normal module govulncheck v1.11.0 excluded disposable driver modules. This is development evidence. Power loss, live backup consistency, retention, encryption and Ubuntu KDE remain open.

Keep the original home independent of the recovery folder. Do not follow archived absolute paths, silently rewrite a manifest, reuse a grant or replace a live root. Next resolve the [durable discovery authority question](2026-12-18-chooser.md) before changing what is visible upon reopening. Retain ADR-0042 read confirmation separately from ADR-0044 import.
