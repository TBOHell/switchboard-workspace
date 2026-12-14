# Permission evaluation and approval semantics

**Status:** Proposed normative algorithm; selector syntax and approval UI remain open.

## 1. Decision inputs
Trusted actor/session identity; project ID and policy version; role and adapter capability; task declaration; target resource; requested operation and parameters; sandbox/backend enforcement capabilities; current approvals and expiry; system safety rules.

## 2. Evaluation algorithm
1. Reject malformed or unsupported operation.
2. Resolve actor/session from trusted Local Core state.
3. Confirm project and resource authority.
4. Apply system-level hard denials.
5. Apply project policy.
6. Apply role/adapter constraints.
7. Apply task-specific grants.
8. Check approval record where required.
9. Intersect requested action with actual enforcement capability.
10. Deny if a required control is unavailable and no explicit lower-assurance owner exception exists.
11. Issue short-lived authorization decision scoped to exact target/operation.
12. Record decision and enforcement evidence.

A lower layer cannot widen a higher-level denial. Any applicable deny wins. An allow is effective only when all required scopes permit it. Missing policy is deny for write, network, external publication, destructive and credential-sensitive operations. Read access also requires a declared project/source scope.

## 3. Selector semantics
The selector syntax is not final. The proposed model uses typed targets and exact matching by default. Paths are anchored to declared roots and checked after canonicalization/symlink resolution. Network grants use exact scheme/host/port by default; redirects are re-evaluated; loopback/LAN are separate scopes. See the Permission selector language document.

## 4. Approval binding
Approval must bind to:
- Reviewer identity and authority.
- Actor/session requesting the operation.
- Operation and operation version.
- Exact target identity and destination.
- Parameters and content digest where applicable.
- Expected base/source version.
- Expiry and single-use/reuse policy.
- Preconditions that must still hold at apply time.

Approval is invalid if any bound value changes. The UI must display the actual operation and diff, not a broad phrase such as “allow agent to continue.” High-impact/destructive approvals are single-use by default.

## 5. Separation of permission and approval
Permission answers whether policy allows an actor to request an operation. Approval answers whether a human authorized this specific consequential instance. Both may be required. Neither proves the OS/runtime enforced the boundary.

## 6. Runtime enforcement
Sandbox Manager applies file/process/resource restrictions; Gateway applies network policy; Repository Manager constrains Git operations; Tool Chest constrains tool capabilities; Knowledge API constrains data operations. Enforcement state is recorded per capability, not as one global sandboxed boolean.

## 7. Revocation
Revocation prevents new operations and closes active brokered handles where supported. It cannot undo data already read or transmitted. Active sessions are notified/stopped according to policy; resulting partial work is captured and reviewed.

## 8. Human approval UX
A prompt must show actor/role/adapter, project/task, operation, exact target, changed paths/content summary, data leaving the device, destination, effective duration, reversibility, preconditions, enforcement status and reason approval is needed. Broad “allow everything” actions are not the default.

## 9. Acceptance
Test policy precedence, missing policy, stale approval, approval replay, changed target/content, role mismatch, partial enforcement, revocation, symlink/path escape, network redirect/DNS rebinding, and denied action with no side effects.
