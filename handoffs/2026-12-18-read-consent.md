# Combined read consent and Core integration

December 18, 2026. Valve Galileo, SteamOS Linux amd64, Go 1.27.5. Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. Continue to preserve the whole private workspace for Latitude transfer.

Owner approved [ADR-0042](../decisions/accepted/ADR-0042-reference-retrieval-permissions.md). This resolves the permission request in the [earlier handoff](2026-12-18-reference-retrieval.md). Updated status/decision-register.md, status/phase-b-progress.md and docs/interfaces/knowledge-api.md.

- internal/core/find_linux_amd64.go and retrieval_linux_amd64.go derive three exact checks from a common consent description. The opt-in adapter binds session and declaration across reads. No grant creation, persistence or write authority.
- internal/healthipc/health.go and retrieval.go carry logical queries and citations over the existing owner Unix socket. No caller-supplied session or filesystem paths. Denials and handler errors disclose no result or underlying error.
- internal/core/retrieval_linux_amd64_test.go and internal/healthipc/retrieval_test.go exercise default refusal, registration alone, authorized lookup and inspection, wrong scope, changed authority, altered citations, revoking each grant, mixed requests and error redaction. An early test cleanup race was corrected by waiting for Serve to exit before closing the server.

The socket checks local UID. Tests supply synthetic owner state. Never install an agent session on the owner socket. Stock sb serve has no retrieval provider and denies the action. No deployment, GUI, owner consent persistence, production driver or Latitude evidence. To disable the trial leave the handler unset. Existing source and database formats are unchanged.

Next connect trusted owner session and manifest resolution with a durable registry. Review consent lifetime and revocation storage before persisting approvals. Keep managed import, native launch and production storage choices separate. No change to the original offline kit.

Verification passed on Galileo. The socket test ran ten times under race detection. scripts/verify.sh, scripts/verify-offline.sh, scripts/verify-library-drivers.sh --race for both candidates, gofmt, documentation validation and git diff --check passed. Normal-module govulncheck v1.11.0 reported no vulnerabilities. Temporary driver modules were outside that scan.
