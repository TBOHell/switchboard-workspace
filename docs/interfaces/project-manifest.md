# Project manifest contract — draft 0.1

**Status:** Proposed contract for owner review. Serialization and filename are not selected.

## Purpose
A project manifest declares project identity, authority, resources, policies and integration points in a machine-readable form. A human-readable project overview remains available.

## Required semantic fields
- Manifest schema version.
- Stable project ID and display name.
- Purpose/description and project state.
- Instruction entrypoints and authority precedence.
- Project records: start/current state, decisions, questions, routes and handoffs.
- Repositories: stable ID, local path/URI, remote list, default integration remote/branch, branch protection and operation policy.
- Asset roots: location, Referenced/Managed/Live mode, include/exclude rules and backup policy.
- Project-to-asset references.
- Knowledge policy: source classes, extraction/indexing settings, retention and access labels.
- Agent roles: allowed roles, task scopes and default capability policy.
- Network policy: components/destinations/purposes/operations allowed.
- Staging and approval policy.
- Backup and retention rules.
- Agent Director eligibility and publication allowlist.

## Authority declarations
Every declared source class identifies its authority kind, locator, versioning method, write owner, read policy and backup/restore expectation. A missing declaration must not be guessed from a folder name.

## Illustrative shape (not a committed syntax)
```yaml
schema_version: draft
project:
  id: stable-project-id
  name: Example
authority:
  records: declared-record-location
repositories:
  - id: source
    path: ./source
    remotes:
      - name: origin
        url: configured-remotely
    fetch_on_entry: true
    integration_branch: main
assets:
  roots:
    - path: ./assets
      mode: referenced
knowledge:
  indexing: enabled
agents:
  allowed_roles: [Researcher, Developer]
network:
  default: deny
```

This example is conceptual only. Do not implement a parser or commit to YAML based on this draft.

## Validation
- Reject duplicate IDs and malformed references.
- Reject ambiguous authority.
- Ensure remote URLs and network grants are separately authorized.
- Resolve asset references to canonical Registry IDs.
- Validate role names/capabilities against installed policy.
- Detect unsupported schema versions.
- Preserve unknown optional fields during forward-compatible reads where safe.

## Owner review
Approve final serialization, filename, defaults, migration and backward-compatibility policy before M1 implementation.
