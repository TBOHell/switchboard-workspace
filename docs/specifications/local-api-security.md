# Local Core API security

**Status:** Proposed security contract; transport and token mechanism remain open.

## Threat
A local untrusted process, compromised tool, managed agent, or another user/process may attempt to impersonate a client, reuse a session endpoint, enumerate projects, or invoke operations beyond its grants.

## Recommended Linux-first transport
Use Unix domain sockets with a private user-owned runtime directory. Application/CLI clients use the Core endpoint; sandboxes receive only a session-scoped broker endpoint. The wire format candidate is NDJSON over AF_UNIX stream sockets; see [Local API wire protocol](../interfaces/local-api-wire-protocol.md). TCP listeners are disabled by default.

## Required controls
- Bind local API to a local-only IPC mechanism by default.
- Restrict endpoint filesystem permissions and validate peer identity where OS supports it.
- Authenticate each client/session; socket path possession alone is insufficient.
- Issue scoped, short-lived, revocable capabilities from Core.
- Bind capability to actor, session, project, operation set, target scope and expiry.
- Do not give sandbox processes the unrestricted Core endpoint.
- Use per-session proxy endpoints or brokered request channels exposing only allowed methods.
- Reauthorize each operation in Core; client-side filtering is not enforcement.
- Reject unsupported protocol versions and malformed/oversized requests.
- Apply request rate/resource limits.
- Avoid ambient authority through environment variables, inherited file descriptors or host sockets.
- Audit denied and consequential operations without logging capability secrets.

## Credential handling
Credentials are held by trusted host-side brokers. A sandbox requests a specific operation; it does not receive a reusable credential. Broker response is scoped to the operation and must not return secret material to the agent unless the operation inherently requires it and owner policy explicitly permits.

## Revocation and failure
On session stop, revoke capability and close broker channels. If Core restarts, old session tokens are invalid unless a safe recovery protocol explicitly reissues new ones. IPC disconnect is not proof an operation did not complete; inspect operation journal.

## Acceptance
Tests cover forged client identity, stale/replayed token, cross-project ID substitution, endpoint discovery, inherited socket/FD, path traversal, oversized payload, request flooding, session revocation and Gateway/credential isolation.
