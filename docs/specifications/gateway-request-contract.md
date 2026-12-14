# Network Gateway request contract

**Status:** Proposed G2/G3 contract; transport and enforcement backend remain open.

## 1. Request boundary
A network operation is requested by a trusted Local Core component on behalf of an identified actor/session. Agents do not connect directly to the Gateway's privileged credential store or choose arbitrary destinations outside policy.

Request fields: request ID, component/tool/adapter ID and version, actor/session/project, operation, destination identity, protocol/port where enforceable, purpose, data classification, payload/source manifest, requested response handling, policy version and expiry. The Gateway derives trust identity from the brokered channel; caller-supplied identity is not sufficient.

## 2. Authorization
Gateway checks:
- Component is registered and eligible for network access.
- Actor/session/project is active and not revoked.
- Destination and protocol are explicitly allowed.
- Purpose and operation match grant (fetch is not push; search is not upload).
- Data classes/payload manifest are allowed for this destination.
- Approval and expiry remain valid.
- Requested route is technically enforceable in this environment.

Any mismatch denies. Redirects are re-evaluated against destination policy; an allowed host cannot redirect to an unapproved host or private/LAN address.

## 3. Data minimization
Before egress, identify what leaves Local Core: query terms, request headers, uploaded files, snippets, metadata and credentials. Record a safe payload manifest/digest and data class. Do not send whole project context when a narrow query is sufficient.

## 4. Credential mediation
Gateway or trusted host broker performs the operation with scoped credentials. Prefer protocol-level operation brokering (for example, a Git fetch request) over exposing a general-purpose credential-bearing proxy. If a generic proxy is unavoidable, isolate it and restrict destinations/methods. Credentials are never returned in response payloads, prompts, environment variables or logs.

## 5. Response handling
Responses are untrusted external data. Enforce size/time/content limits, preserve destination and retrieval provenance, and route content through Staging or Knowledge Engine intake. Never execute returned content. Redirects, compressed bodies and archive payloads are bounded and revalidated.

## 6. Activity record
Record request ID, component/session, destination, operation, purpose, data class, policy decision, bytes/duration, result/error class, redirect chain summary and correlation ID. Redact secrets, authorization headers, private query values and sensitive paths.

## 7. Failure and revocation
Denied or unavailable requests have no hidden fallback to direct networking. Gateway failure returns Unavailable and leaves Local Core functioning. Revocation blocks new operations and terminates active broker handles where possible; data already transmitted cannot be recalled.

## 8. Acceptance
Test destination mismatch, redirect to unapproved/private host, DNS rebinding, expired/replayed approval, disallowed upload data class, oversized response, secret redaction, Gateway crash, credential non-disclosure and direct-network bypass.
