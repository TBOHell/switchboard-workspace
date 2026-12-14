# Project manifest contract — draft 0.1

**Status:** Proposed JSON manifest contract. Canonical filename/location and serialization require owner approval in ADR-0018.

## Purpose
A project manifest is the machine-readable declaration of project identity, authority, resources and policy. It is stored in the Switchboard home project registry, not automatically in any one source repository. Project-owned instructions, decisions, questions, routes, handoffs and original assets remain at their declared authoritative locations.

## Proposed location
Candidate: `$SWITCHBOARD_HOME/projects/<project-id>/project.json`.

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
The current candidate is strict UTF-8 JSON validated by `schemas/project-manifest.schema.json` (Draft 2020-12). No comments, duplicate keys, NaN or Infinity values. Human-authored operating context remains Markdown. Users should normally create/update the manifest through Switchboard UI/CLI; manual edit remains possible with validation and diff review.

## Validation
- Reject duplicate IDs and malformed references.
- Reject ambiguous authority.
- Ensure remote URLs and network grants are separately authorized.
- Resolve asset references to canonical Registry IDs.
- Validate role names/capabilities against installed policy.
- Detect unsupported schema versions.
- Preserve unknown optional extension fields only when namespaced and non-authorizing.
- Fail closed on unknown fields that affect authority or permissions.

## Owner review
Approve or revise JSON, the candidate registry path, defaults, migration and backward-compatibility policy before M1 implementation.
