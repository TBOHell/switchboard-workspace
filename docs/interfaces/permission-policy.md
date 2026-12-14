# Permission policy contract — draft 0.1

**Status:** Proposed typed-selector schema and evaluation order; owner review required.

## Policy subject
Project, agent role, adapter/runtime, session, tool, or human actor.

## Independent grant dimensions
- Filesystem: asset, asset location or declared path root; read/write/create/delete/execute; exact or bounded subtree.
- Tool: exact tool ID/version and capability ID; parameter constraints remain explicit.
- Network: exact scheme/hostname/port, operation, purpose and data class. Wildcards are denied by default.
- Repository: exact repository ID and optionally remote/ref; inspect, fetch, commit, push, merge, rebase and destructive refs are separate operations.
- Knowledge: project/source/item scope and recall/excerpt/propose/verify/decide authority.
- Publication: registered destination and audience (private/team/public), permitted data classes and exact projection digest.
- Resources: resource kind and numeric limit/unit.

## Typed target selector
A rule's `target` is a structured object, not a free-form string. Supported selector kinds:
- `project`: project ID.
- `repository`: repository ID.
- `git_ref`: repository ID, remote and exact ref.
- `asset` / `asset_location`: canonical asset and optional location ID.
- `path_root`: registered root ID, relative path and `exact` or `subtree` scope.
- `tool` / `capability`: tool ID, exact version and capability ID.
- `network`: exact scheme, normalized hostname and port.
- `resource`: resource kind, limit and unit.
- `knowledge`: project ID and project/source/item scope.
- `publication`: registered target ID and audience.

The schema rejects selectors whose kind does not match the rule dimension.

## Evaluation
1. Identify actor/session and task from trusted Core state.
2. Apply system hard denials.
3. Apply project policy and declared authority.
4. Apply role/adapter capability restrictions.
5. Apply task-specific grants.
6. Require exact human approval where policy designates it.
7. Intersect policy grants with technically enforceable controls.
8. Deny when required enforcement is unavailable unless a documented owner-approved lower-assurance exception exists.
9. Issue short-lived, operation/target-scoped authorization and audit evidence.

Any applicable deny wins. Lower scopes cannot broaden higher-level grants. Effective permission is a restrictive intersection, not a union.

## Path and network rules
Paths are anchored to registered roots, canonicalized, traversal-checked and symlink-resolved before each operation. The final resolved path must remain within the grant. No arbitrary glob or shell expansion is used.

Network destinations are exact by default. DNS results are validated against address policy and bound to the connection; redirects are re-evaluated; credentials are not forwarded across origins. Loopback, LAN and link-local destinations are separate scopes. A hostname rule alone is not proof that a process cannot bypass Gateway.

## Approval token semantics
Approval binds to reviewer authority, actor/session, operation/version, exact typed target/destination, parameters/content digest where practical, expected base/source version, expiry and preconditions. Any material change requires fresh approval. High-impact/destructive operations are single-use by default. Reusable approvals are limited to explicitly low-risk, non-destructive repeated operations over the same exact target and parameters. Replay and expiry are rejected.

## Enforcement result
Every decision returns allowed/denied plus enforcement state (enforced, partly enforced, declared-only, unavailable), reason code, mechanism and audit reference. Policy permission and technical enforcement are separate facts.

## Defaults
Deny network; restrict filesystem to declared roots; no automatic tool authorization; no implicit repository write/integration; no implicit knowledge verification/decision; no external publication without review; finite resource budgets; no credential disclosure.
