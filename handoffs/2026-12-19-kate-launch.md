# Owner-operated native text editing

[ADR-0050](../decisions/accepted/ADR-0050-concept-lab-kate.md) accepted on 2026-12-19. Updated the decision index, register, open questions and historical links. [Operator guide and evidence](../docs/implementation/concept-lab-kate.md) covers usage and limits. Task branch impl/cycle-0-integrated-foundations. Only the validated Concept Lab launcher changed from build/desktop-preview-RiTIN83Y to build/desktop-preview-WhD6lZ71/start with --concept-lab. Keep both directories. No other installation, real documents, production database, merge or publication involved.

## Work and checks

- internal/core/window_linux_amd64_test.go and window_kate_linux_amd64_test.go add the rehearsal-only confirmation and fixed native launch. window_kate_checks_linux_amd64_test.go uses a recording adapter. Fourteen cases passed three times under the race detector, including replaced file and editor, revoked access, shared registration, replay, aliases and failure.
- scripts/library-browser.py adds right-click and reader actions, focus-return checking and suppression of known stale summaries during this session. Tests in tests/verify_preview_restart.py check rejection outside approved context. The network-isolated restart suite and existing browser tests passed.
- scripts/verify-kate.sh and tests/verify_kate.py exercised real Kate under a disposable KWin session with plain text and Markdown. After cancellation and a confirmed launch, both runs saved to the correct punctuation-bearing filename. Review refusal preserved the unregistered edit. Registration retained identity and tag, ended the grant and reopened at revision 2. An independent post-shutdown copy verified catalog integrity, both registration events, document digest, original digest and tag. No attached backup drive was used.
- Offline M0 verification, rehearsal vet, packaged binary vulnerability scan, desktop validation and diff checks passed. This advances C1.4 and C3.1. Full cycle acceptance remains open.

Next verify the Ubuntu KDE package and target environment on the Latitude before enabling any different executable. Check native Wayland focus behavior and separately evaluate source refresh after registration. No always-on monitoring or automatic revision acceptance is authorized.
