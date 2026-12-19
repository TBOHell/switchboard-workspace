# Pre-Latitude work — deterministic reference retrieval

The owner resumed hardware-independent development on December 18. The [Cycle 0 transfer instructions](2026-12-17-cycle-0-foundations.md) still apply. Branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work on Valve Galileo, SteamOS Linux amd64, Go 1.27.5. Preserve the entire workspace. The December 17 kit remains the original baseline and does not include these tests.

## Scope

- internal/core/reference_linux_amd64.go shares a pinned verified read with registration. It retains the existing regular-file, alias, path, digest, UTF-8 and 1 MiB limits.
- internal/core/find_linux_amd64.go provides a private first-match literal search over one registered non-Git reference. It uses one-based LF lines and half-open UTF-8 byte offsets with the exact registry revision and SHA-256. Inspection checks the revision, match and line again and returns one line within a supplied byte budget. Treat it as untrusted plain text. No model, derivative store or new schema.
- internal/core/find_linux_amd64_test.go covers repeated matches, Unicode, CRLF, missing sources, edits, project denial, session replacement, revocation, cancellation, altered locators, excerpt budgets and restart.
- scripts/verify-library-drivers.sh links each trial driver into disposable Core tests. The normal module still skips durable tests without a driver. Driver trials explicitly rebuild from the reopened registration ledger, repeat the search, inspect the original citation and enforce denial after revocation.

## Owner decision requested before exposing retrieval

Recommend requiring file.read, asset.read and knowledge.read together on the exact project and source declaration, including its authority version. Show one understandable consent for that scope. Bind the actor through Core and check the current grants for each search and inspection. Never infer these rights from registration, project membership, a previous hit or another project. Exclude denied sources before computing counts or snippets. Deny an individual unauthorized lookup without revealing whether a source exists. No write, launch or agent delegation rights follow.

The private exercise uses synthetic managed session grants for the three resource kinds with a shared declaration digest. No permission is issued by this code. Owner IPC binding, consent persistence, wire encoding, response size and error redaction still need review. A citation is a locator, never a capability. The source can change after verification. Do not pass paths directly to a native application.

Next implement the approved read scope in the shared Core boundary and test owner and session denials through IPC. Keep managed import storage, production driver, toolkit, native launch and target evidence open. Preserve the external editor and Git recovery route. No live data, installed preview or production database changes.

## Development evidence

scripts/verify.sh and scripts/verify-offline.sh passed with race detection, vet and smoke checks. scripts/verify-library-drivers.sh --race passed three repetitions per driver including durable inspection. Normal-module govulncheck v1.11.0 found no vulnerabilities. Temporary driver dependencies are outside that scan. Documentation validation, formatting, shell syntax and diff whitespace checks passed. These are development and isolated network namespace results only. No Latitude, GUI, G1 confinement, power-loss or FTS5 retrieval claim.
