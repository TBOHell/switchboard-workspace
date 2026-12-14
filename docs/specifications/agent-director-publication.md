# Agent Director publication and submission protocol

**Status:** Proposed protocol supplement to the accepted read-only projection approach.

## 1. Projection build
A projection build resolves an explicit project, audience, task purpose and allowlist. It reads approved sources at pinned versions and emits a deterministic manifest plus rendered files. It records included and excluded source identities without leaking excluded content. A build is immutable and local; it works without network access.

## 2. Publication target
Each target has a registered identity, audience, visibility (private/public), authentication/access model, allowed data classes, retention/expiry and revocation capability. Public repository publication is never a default. A repository's visibility does not authorize publishing project content.

Local export is available for explicit manual transfer. Automated remote publication is a distinct network operation routed through Gateway; it requires G2/G3 controls, destination policy and destination-specific approval. No direct Core-to-internet fallback exists.

## 3. Approval
Reviewer sees exact diff from previous projection, audience/destination, included-source manifest, exclusions, freshness and leakage-check result. Approval binds to exact projection digest and destination. Any change requires new approval.

## 4. External execution boundary
A recipient reading files on a remote agent platform is not locally managed or sandboxed. Projection instructions are informational/voluntary. They cannot enforce permissions, session capture, network policy or output acceptance on that platform.

## 5. Return submission
A return package includes projection ID/version/digest, task ID, agent/provider identity as declared, creation time, changed files/artifacts, source references, claims, method, limitations and requested disposition. It is untrusted and enters Staging and Review. Remote return paths use an approved Gateway/Repository Manager route or explicit user import.

## 6. Revocation and staleness
A published projection can be marked stale/revoked locally. If destination supports deletion/revocation, execute only with approval and record evidence. Revocation cannot guarantee deletion of recipient copies. UI must disclose this limitation.

## 7. Acceptance
Publication is audience-bound, diff-reviewed and digest-bound; remote publication uses Gateway; external return identifies exact projection; stale submissions are rechecked; revocation status and limits are visible.
