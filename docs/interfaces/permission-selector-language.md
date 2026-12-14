# Permission selector language — proposed

**Status:** Typed selector schema drafted; owner review required before contract freeze.

## 1. Design goals
Selectors must be explicit, parseable, auditable, bounded and resistant to accidental scope expansion. A policy rule identifies a resource class and operation. Use structured typed objects rather than opaque strings, shell patterns or arbitrary regular expressions.

## 2. Candidate selector kinds
- `project`: project ID.
- `repository`: repository ID.
- `git_ref`: repository ID, remote and exact ref.
- `asset` / `asset_location`: canonical asset ID and optional location ID.
- `path_root`: registered root ID, relative path and exact/subtree scope.
- `tool` / `capability`: exact tool ID/version and capability ID.
- `network`: exact scheme, normalized hostname and port.
- `resource`: resource kind, numeric limit and unit.
- `knowledge`: project ID and project/source/item scope.
- `publication`: registered destination ID and audience.

The JSON Schema uses `oneOf` and dimension-specific checks. A file grant cannot contain a network selector; a network rule cannot be expressed as a free-form URL string.

## 3. Path matching
- Canonicalize path and root before authorization.
- Resolve dot segments; reject traversal outside root.
- Resolve symlinks and verify final target remains inside an allowed root.
- Deny symlink creation or following unless separately granted.
- Default to exact path or declared subtree; no glob in draft 0.1.
- A path grant does not imply execute/delete/write; operations remain separate.

## 4. Network matching
- Exact scheme/protocol, hostname and port by default.
- No wildcard domains or arbitrary CIDR ranges by default.
- Resolve DNS at request time, validate resolved addresses against denied/private ranges and policy, and bind the connection to the validated resolution to reduce rebinding risk.
- Redirects are re-evaluated; credentials are not forwarded across origin changes.
- Localhost, loopback, LAN and link-local are separate destinations, not implicitly allowed by internet access.
- A domain allowlist is not proof of process-level network isolation.

## 5. Repository and tool targets
Repository operations identify repository ID, exact remote/ref/commit and expected base. Push, merge, rebase, reset, force-push and delete are distinct. Protected integration requires approval bound to exact diff/base/target.

A tool grant identifies exact tool ID/version and capability. A capability grant does not authorize all parameters or all file/network access. Parameter constraints are validated before execution.

## 6. Rule resolution
System hard-deny rules cannot be overridden. Any applicable deny wins. Effective allow is the restrictive intersection of system, project, role/adapter, task and runtime-enforcement capabilities. A lower scope cannot broaden a higher scope. Human approval is an additional gate, not a replacement for policy permission.

## 7. Approval semantics
High-impact/destructive operations are single-use by default. Reusable approvals require explicit low-risk policy and bind to the same target, operation, parameter digest, base version and expiry. Any material change invalidates approval.

## 8. Owner decision
Approve or revise the structured selector contract before Phase B. The policy schema and fixtures are draft validation artifacts, not implementation approval.
