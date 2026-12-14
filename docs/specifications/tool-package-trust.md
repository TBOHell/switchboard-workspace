# Tool and processor package trust

**Status:** Proposed M5 security contract; signature format and trust-root operations remain owner-review work.

## 1. Trust model
A tool or processor package is executable code and is treated as untrusted until inspected, approved and constrained. Publisher identity, repository popularity, marketplace badge or successful installation is not proof of safety. A valid signature proves that the package was signed by a key trusted under the configured policy; it does not prove the code is benign.

## 2. Package record
Record stable tool/processor ID, version, publisher, source URI, package digest/algorithm, signature identity and verification result where available, license, dependency manifest/lock, build/runtime requirements, supported platform, installation time, approver, capabilities, permissions and conformance evidence.

The package digest covers the exact executable payload and dependency manifest. Each resolved dependency is pinned to a version and digest. Mutable tags are not sufficient package identities.

## 3. Signature recommendation
- Require a cryptographic content digest for every package.
- Prefer signed package manifests and an explicit local trust store of approved signing keys/identities.
- Use a standard, documented signature envelope; do not invent a bespoke cryptographic format.
- Verify signatures and package digests before staging installation. Record verification output and trust-root version.
- Support offline verification when the signing key and signed metadata are already available.
- Key rotation/revocation is a separate trusted administrative operation and must be auditable.
- If a package is unsigned or its signature cannot be verified, label it unverified. Do not silently treat it as trusted.
- The final signature envelope, trust-root management and publisher identity system remain open; do not block basic local development on a marketplace.

## 4. Installation
1. Resolve package from an explicitly configured source.
2. Verify digest and signature where the source provides them.
3. Validate package manifest and dependency closure.
4. Inspect requested capabilities, permissions, network and subprocess behavior.
5. Compare against existing version and known publisher identity.
6. Stage installation in an isolated location.
7. Run bounded inspection/conformance tests.
8. Require approval of exact version/digest and permission set.
9. Register as Available only after successful checks.

A manually approved unsigned package remains lower-trust and must still run under the Sandbox Manager. Manual approval does not waive isolation or grant network access.

## 5. Updates
Updates are new package versions, not silent replacements. Show changes to executable contents/digest, publisher/signature, dependencies, supported formats, capabilities, permissions, execution model and network requirements. Any permission/capability expansion requires reapproval. Pin the installed version and retain a rollback path where technically possible.

## 6. Runtime
Run tools/processors with minimum grants in Sandbox Manager. A trusted package still does not receive implicit file/network/credential access. Package installation cannot mount the Core socket, database, home directory or credential store. Network-enabled dependencies are not fetched at runtime without Gateway policy.

## 7. Disable/remove
Disable prevents new launches and revokes future broker grants; active sessions are stopped/captured safely. Remove package files only after active sessions and staged outputs are accounted for. Preserve user-created outputs, project files, provenance and audit records.

## 8. Acceptance
Test altered digest, invalid/missing signature, publisher mismatch, dependency substitution, update capability expansion, rollback, active-session disable and package removal without project-data deletion. Every displayed trust status is backed by verification evidence; Verified is not a safety guarantee.
