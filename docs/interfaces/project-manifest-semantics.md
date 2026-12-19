# Project manifest semantic contract

**Status:** Proposed field semantics; serialization and filename are accepted under ADR-0018.

## 1. Manifest is a declaration, not a discovery dump
It defines stable project identity, purpose, source authorities, policies and registered resources. Runtime observations (current Git status, file presence, session state) are stored separately and refreshed. The manifest must not be rewritten merely because a remote is unavailable or a file is temporarily missing.

## 2. Required sections
- `schema_version`: manifest contract version.
- `project`: stable ID, name, purpose, lifecycle state.
- `instructions`: ordered entrypoints with authority level and applicability.
- `records`: start/current status, decisions, questions, routes, handoffs and their authority.
- `repositories`: stable repository ID, local path, remote identities, fetch/integration policy, branch/worktree policy.
- `asset_roots`: roots, Referenced/Managed base mode, Live overlay, include/exclude and symlink policy.
- `knowledge`: indexing/extraction, source access, retention and stale handling.
- `roles`: allowed roles, task scopes and capability requirements.
- `permissions`: default and task-specific file/tool/network/repository/resource rules.
- `gateway`: named destinations and permitted purposes, operations, data classes and expiry.
- `backup`: recovery classes, destinations and retention references.
- `publication`: Agent Director allowlists, audience and approval requirements.
- `extensions`: namespaced optional fields with declared version/owner.

## 3. Authority declaration
Each authoritative record specifies information class, authority kind, locator, versioning method, write owner, read access, backup class and conflict behavior. Multiple authorities for one class require explicit precedence or disjoint scope. Ambiguous or missing authority is a validation error for writes.

## 4. Path and URI rules
Paths are resolved relative to a declared project root only when explicitly marked relative. Canonicalization rejects traversal outside approved roots. Symlink traversal follows an explicit policy. Remote URIs are not mounted or fetched by parsing the manifest; they require separate network authorization.

## 5. Policy inheritance
System policy is a hard ceiling. Project policy can narrow it. Role policy can narrow further. Task grants are short-lived and target-specific. No lower layer can widen a higher layer's denial. Conflicts resolve to deny. Overrides require explicit owner approval and are audited.

## 6. Unknown fields and compatibility
Unknown optional extension fields may be preserved if they are namespaced and do not affect authorization. Unknown required fields or unsupported major schema versions fail closed. Never ignore an unknown permission field and proceed with broader access.

## 7. Runtime separation
Manifest declarations and runtime observations are separate records. A declaration that a tool is network-disabled does not prove enforcement; enforcement evidence comes from Sandbox Manager/Gateway tests.

## 8. Acceptance
Validator rejects ambiguous authority, duplicate IDs, invalid roots, unrecognized permission semantics and incompatible schema versions; temporary missing files do not rewrite declarations; runtime status does not mutate manifest unexpectedly.
