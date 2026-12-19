# Managed intake rehearsal

2026-12-18 on impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted changes. Valve Galileo, SteamOS Linux amd64, Go 1.27.5. No production installation, publication or live knowledge. Preserve the private working tree for the Ubuntu KDE Latitude.

## Decision and changed files

[ADR-0043](../decisions/accepted/ADR-0043-managed-library-storage.md) records the owner-approved managed storage approach. Updated status/decision-register.md, status/phase-b-progress.md and the [implementation design](../docs/implementation/cycle-1-managed-intake.md).

- internal/core/intake_linux_amd64.go and its test bind confirmation to a verified source, destination folder identity and project. Reuse Registry.Assess with an authorized view, require explicit distinct-copy confirmation, and journal the intent and receipt. internal/library/registry.go adds first registration with a reserved UUID.
- internal/staging/managed_linux_amd64.go and its test use pinned directory handles, exclusive creation, SHA-256 readback, file and directory sync and no-replace directory rename. The private staging sibling is kept on failure.
- internal/core/manifest_policy_linux_amd64.go and owner_read_linux_amd64.go preserve the referenced-only default. The managed rehearsal also checks the registration receipt and declaration before granting retrieval.
- internal/core/window_linux_amd64_test.go and scripts/rehearse-library.py now preview the synthetic destination before copying. internal/core/retrieval_trial_linux_amd64_test.go exercises the managed copy with both disposable database drivers, replay, FTS5 rebuilding and independent backup restoration.

## Verification and limits

Run python3 scripts/rehearse-library.py for the temporary sample or add --self-test for the controller. Both the self-test and a hidden Tk control drill passed, including preview cancellation, confirmation, passage inspection and revocation. The graphical sample imports one synthetic Markdown file. Duplicate decisions and recovery inspection are Core tests only.

scripts/verify.sh and scripts/verify-offline.sh passed with race detection and vet. The final review helper and extra staging tests were checked in the normal race suite after the offline run. scripts/verify-library-drivers.sh --race passed three runs per candidate. Rehearsal vet and main-module govulncheck v1.11.0 passed. The scan excludes disposable driver modules. No physical power loss, disk-full, hostile concurrent host, KDE or Latitude evidence.

On interruption preserve the original, private journal, database and pending or final folder. Review by operation ID without changing files. Suspect or incomplete entries require explicit human resolution. No automatic retry, cleanup or repair. Keep independent filesystem and Git access.

Next obtain the scoped import permission decision before binding the synthetic policy callback to real files. Resolve manifest publication, journal provenance and retention, local filesystem eligibility, Git exclusions and target drills before production. The existing Latitude archive predates this trial.
