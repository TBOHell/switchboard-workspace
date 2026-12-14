# Project manifest serialization comparison

**Status:** Open owner decision. JSON Schema candidate and proposed home-registry location exist; no serialization has been approved.

## Requirements
The project manifest must be machine-readable, versioned, validated, diffable, stable across platforms, safe to parse, understandable when inspected manually and able to represent nested repositories, asset roots, authorities, permissions, roles and policies.

## Comparison

| Format | Strengths | Costs/risks |
|---|---|---|
| JSON | Strict data model; direct JSON Schema validation; widely supported; predictable parsing; easy for UI generation | No comments; verbose; hand editing is less pleasant |
| TOML | Readable configuration; comments; explicit types; less implicit coercion than YAML | Nested arrays/tables become cumbersome; JSON Schema requires conversion or separate validator |
| YAML | Compact; comments; common in DevOps; maps naturally to JSON data | Parser/loader complexity; implicit typing and surprising coercions; multiple YAML dialects; harder canonicalization |

## Recommendation
Use **strict versioned JSON** as the canonical machine-readable manifest, validated by JSON Schema Draft 2020-12. Keep human-authored instructions, start cards, decisions, routes, questions and handoffs in Markdown. Users should normally edit project configuration through Switchboard UI/CLI rather than hand-editing JSON; advanced users can inspect and edit it directly.

Store one manifest per logical project in the Switchboard home project registry. Candidate path: `$SWITCHBOARD_HOME/projects/<project-id>/project.json`. This prevents a project spanning multiple repositories from having competing manifests in each clone. A sanitized Agent Director projection may publish selected context but is read-only and never becomes the registry authority.

## Decision requested
Approve or revise (1) JSON as canonical serialization and (2) the home-registry location/filename. Until approval, the schema and path remain candidates only.
