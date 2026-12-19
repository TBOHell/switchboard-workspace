# Owner read sessions and synthetic Library window

Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. Galileo, SteamOS Linux amd64, Go 1.27.5. Preserve the complete private workspace for Ubuntu KDE transfer per [Cycle 0](2026-12-17-cycle-0-foundations.md). No installation, merge or publication.

## Run the rehearsal

From the repository on Linux amd64 with Python 3, Tk and the cached Go dependencies, run `python3 scripts/rehearse-library.py`. Choose Import sample, confirm the session, find Latitude, open the passage and revoke. Close to discard the temporary test home. Use `python3 scripts/rehearse-library.py --self-test` for the headless controller drill. The Tk window is an interaction prototype. No toolkit selection is implied.

## Files and evidence

- internal/core/owner_read_linux_amd64.go and its test bind a private manifest, exact registered asset, owner UID and declaration version to a single-use prompt. Approval publishes three grants together in memory. Revocation or detected authority loss terminates the session. No durable approvals or approval IPC. A trusted controller must authenticate and display the exact prompt. The normal daemon remains disabled for retrieval.
- internal/core/window_linux_amd64_test.go and scripts/rehearse-library.py exercise a synthetic snapshot copy, reference registration, consent, literal search, citation inspection and revocation in a test-only process. The window calls the shared Core handler through the rehearsal controller. It cannot select real files. The headless drill passed. A hidden Tk control drill confirmed that opening shows the correct passage and revocation clears it and disables Open. KDE visual and accessibility testing remains open.
- internal/core/retrieval_trial_linux_amd64_test.go and scripts/verify-library-drivers.sh test isolated staging, duplicate destination refusal, stable re-registration, a single-source in-memory FTS5 rebuild, literal phrase quoting, stale and revoked denial and independent document recovery. Both drivers passed three race-enabled runs. The window uses literal search. There is no production index, cross-document deduplication, managed catalog or automatic backup policy.
- internal/core/librarian_trial_linux_amd64_test.go uses a test-only suggestion adapter. Unauthorized input, altered citations and revoked evidence fail. Model failure preserves deterministic inspection. No real inference, semantic quality or persistent knowledge claim.
- scripts/verify.sh and scripts/verify-offline.sh passed. The additional simulated adapter passed the Core race suite and vet. Rehearsal-tag vet passed. Normal module govulncheck v1.11.0 found no vulnerabilities, excluding disposable driver modules. No G1 or Latitude validation here.

Next review the [managed intake proposal](../docs/implementation/cycle-1-managed-intake.md) before implementing real copy destinations. Keep the storage transaction, write authority, automatic backup, drivers, toolkit and model evidence gates open. The original Latitude kit predates this work. Transfer the working tree as well.
