# Permission selector language — proposed

**Status:** Proposed selector semantics for owner review; not an accepted syntax.

## 1. Design goals
Selectors must be explicit, parseable, auditable, bounded and resistant to accidental scope expansion. A policy rule must identify a resource class and operation. Avoid free-form shell patterns or arbitrary regular expressions.

## 2. Candidate target forms
Use typed targets in the policy model, serialized as structured objects rather than opaque strings where possible.

| Target kind | Candidate fields | Example meaning |
|---|---|---|
| Project | project ID | One named project |
| Repository | repository ID | One registered Git repository |
| Git ref | repository ID, remote/ref namespace | One branch/ref within a repository |
| Asset | asset ID | One canonical asset |
| Asset location | asset ID, location ID | One declared location |
| Path root | root ID, relative path | Path under an approved root |
| Tool | tool ID, exact version | One installed tool version |
| Capability | tool ID/version, capability ID | One operation provided by that tool |
| Network destination | scheme/protocol, exact host, port | One approved endpoint |
| Resource | resource kind, limit | CPU/memory/process/time/storage budget |

## 3. Path matching
- Canonicalize path and root before authorization.
- Resolve dot segments; reject traversal outside root.
- Resolve symlinks and verify final target remains inside an allowed root.
- Deny symlink creation or following unless separately granted.
- Default to exact path or declared subtree; no arbitrary glob.
- If glob support is added, allow only bounded wildcard patterns with explicit root anchoring and test expansion before approval.
- A path grant does not imply execute/delete/write; operations remain separate.

## 4. Network matching
- Exact scheme/protocol, hostname and port by default.
- No wildcard domains or arbitrary CIDR ranges by default.
- If subdomain wildcard is explicitly approved, it must not match the apex domain unless separately declared.
- Resolve DNS at request time, validate resolved addresses against denied/private ranges and policy, and bind the connection to the validated resolution to reduce rebinding risk.
- Redirects are re-evaluated; credentials are not forwarded across origin changes.
- Localhost, loopback, LAN and link-local are separate destinations, not implicitly allowed by internet access.
- A domain allowlist is not proof of process-level network isolation.

## 5. Repository targets
Repository operations identify repository ID, operation, exact remote/ref/commit and expected base. Push, merge, rebase, reset, force-push and delete are distinct. Protected integration requires approval bound to exact diff/base/target.

## 6. Tool targets
A tool grant identifies exact tool ID/version and capability. A capability grant does not authorize all parameters or all file/network access. Parameter constraints are validated before execution.

## 7. Rule resolution
System hard-deny rules cannot be overridden. Any applicable deny wins. Effective allow is the restrictive intersection of system, project, role/adapter, task and runtime-enforcement capabilities. A lower scope cannot broaden a higher scope. Human approval is an additional gate, not a replacement for policy permission.

## 8. Owner decision
Approve, revise or reject structured typed selectors. The existing target string in the draft schema is temporary and must not be treated as a final wire format.
