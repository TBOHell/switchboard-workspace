# Project manifest contract — draft 0.1

**Status:** Strict JSON, the registry path and explicit owner permissions were accepted in [ADR-0018](../../decisions/accepted/ADR-0018-project-manifest-json.md). The field contract is version 0.1.

## Purpose
A project manifest is the machine-readable declaration of project identity, authority, resources and policy. It is stored in the Switchboard home project registry, not automatically in any one source repository. Project-owned instructions, decisions, questions, routes, handoffs and original assets remain at their declared authoritative locations.

## Location
Use `$SWITCHBOARD_HOME/projects/<project-id>/project.json`.

This is the registry declaration for one logical project, which may reference multiple Git repositories and non-Git asset roots. It is not a project-data relocation instruction. A sanitized Agent Director projection may publish selected instructions/status to a Git repository, but that projection is not an editable copy of the authoritative manifest.

## Required semantic fields
- `schema_version`: manifest contract version.
- `project`: stable project ID, display name, purpose and lifecycle state.
- `instructions`: ordered instruction entrypoints with scope, precedence and digest where available.
- `records`: each record class with authority kind, locator, version policy, write owner, read policy, backup class and conflict policy.
- `repositories`: stable repository IDs, clone paths, named remotes, fetch policy, integration branch, protected branches and worktree policy.
- `asset_roots`: registered roots, Referenced/Managed base mode, Live overlay, include/exclude and symlink policy.
- `knowledge`: indexing, source classes, retention reference and stale handling.
- `roles`: allowed agent roles and capability policy references.
- `permissions`: deny-by-default policy reference and explicit exceptions.
- `gateway`: exact destinations, purpose, operations, data classes and expiry.
- `backup`: recovery policy reference and required data classes.
- `publication`: Agent Director enablement, allowlist and approval policy.
- `extensions`: namespaced optional metadata only; never ignore unknown authorization fields.

## Authority declarations
Every declared source class identifies its authority kind, locator, versioning method, write owner, read policy and backup/restore expectation. A missing declaration must not be guessed from a folder name. Runtime observations (Git status, file presence, session status) are stored separately and do not rewrite the declaration.

## Serialization
Core uses strict UTF-8 JSON validated by `schemas/project-manifest.schema.json` (Draft 2020-12). No comments, duplicate keys, NaN or Infinity values. Human-authored operating context remains Markdown. Users should normally create/update the manifest through Switchboard UI/CLI; manual edit remains possible with validation and diff review.

## Validation
- Reject duplicate IDs and malformed references.
- Reject ambiguous authority.
- Ensure remote URLs and network grants are separately authorized.
- Resolve asset references to canonical Registry IDs.
- Validate role names/capabilities against installed policy.
- Detect unsupported schema versions.
- Preserve unknown optional extension fields only when namespaced and non-authorizing.
- Fail closed on unknown fields that affect authority or permissions.

## Owner permissions for shared text assets

Use [the complete synthetic example](../../tests/fixtures/schemas/valid/project-manifest-assets.json) for the structure. Each affected project declares the same canonical asset and location. The current registry trial represents a 16-byte asset ID as 32 lowercase hexadecimal digits. Never derive it from the content or path.

```json
{
  "default_network": "deny",
  "owner_assets": [
    {
      "asset_id": "00000000000000000000000000000001",
      "root_id": "root",
      "path": "a.txt",
      "operations": ["inspect", "replace", "register_revision"]
    }
  ]
}
```

This object belongs in `permissions`. The exact relative path is under a declared, absolute local referenced root. All three operations are required for replacement. An empty operation list grants nothing. An asset ID or location may appear only once per project. Conflicting identities and locations are rejected. Each participating project must be active. The shared text trial refuses overlapping repository authority, unresolved policy references or exceptions, filtered roots, Live mode and managed storage. No owner permission transfers to a managed agent.

Use private project directories (0700) and a private regular manifest file (0600). The implementation bounds each manifest to 1 MiB and JSON nesting to 64 levels. `sb check` checks the home, validates local declarations against the embedded schema and compares their bindings. It never fetches a schema, opens original assets or rewrites a declaration. A target-only folder may still have just `targets.json`. No manifest migration runs.

The production review service refuses plain-file approval for targets overlapping declared asset roots while it lacks a durable Asset Registry. The configured shared review is tested with a temporary registry. Schema validation does not verify that an asset exists or that a grant is currently exercisable. Migration, compatibility and installation-specific storage checks remain open.
