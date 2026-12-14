# Tool and processor package trust

**Status:** Proposed M5 security contract; package source/signature policy remains owner-review work.

## 1. Trust model
A tool or processor package is executable code and is treated as untrusted until inspected, approved and constrained. Publisher identity, repository popularity, marketplace badge or successful installation is not proof of safety.

## 2. Package record
Record stable tool/processor ID, version, publisher, source URI, package digest/algorithm, signature identity and verification result where available, license, dependency manifest/lock, build/runtime requirements, supported platform, installation time, approver, capabilities, permissions and conformance evidence.

## 3. Installation
1. Resolve package from an explicitly configured source.
2. Verify digest and signature where the source provides them.
3. Validate package manifest and dependency closure.
4. Inspect requested capabilities, permissions, network and subprocess behavior.
5. Compare against existing version and known publisher identity.
6. Stage installation in an isolated location.
7. Run bounded inspection/conformance tests.
8. Require approval of exact version and permission set.
9. Register as Available only after successful checks.

If signatures are unavailable, disclose that and apply a lower-trust classification. Do not fabricate publisher verification.

## 4. Updates
Updates are new package versions, not silent replacements. Show changes to executable contents/digest, publisher/signature, dependencies, supported formats, capabilities, permissions, execution model and network requirements. Any permission/capability expansion requires reapproval. Pin the installed version and retain a rollback path where technically possible.

## 5. Runtime
Run tools/processors with minimum grants in Sandbox Manager. A trusted package still does not receive implicit file/network/credential access. Package installation cannot mount the Core socket, database, home directory or credential store.

## 6. Disable/remove
Disable prevents new launches and revokes future broker grants; active sessions are stopped/captured safely. Remove package files only after active sessions and staged outputs are accounted for. Preserve user-created outputs, project files, provenance and audit records.

## 7. Acceptance
Test altered digest, invalid/missing signature, publisher mismatch, dependency substitution, update capability expansion, rollback, active-session disable and package removal without project-data deletion.
