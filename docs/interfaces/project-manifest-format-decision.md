# Project manifest serialization comparison

**Status:** Open owner decision. JSON Schema candidate exists; no serialization has been selected.

## Requirements
The project manifest must be machine-readable, versioned, validated, diffable in Git, stable across platforms, safe to parse, understandable when inspected manually and able to represent nested repositories, asset roots, authorities, permissions, roles and policies.

## Comparison

| Format | Strengths | Costs/risks |
|---|---|---|
| JSON | Strict data model; direct JSON Schema validation; widely supported; predictable parsing; easy for UI generation | No comments; verbose; hand editing is less pleasant |
| TOML | Readable configuration; comments; explicit types; less implicit coercion than YAML | Nested arrays/tables become cumbersome; JSON Schema requires conversion or separate validator |
| YAML | Compact; comments; common in DevOps; maps naturally to JSON data | Parser/loader complexity; implicit typing and surprising coercions; multiple YAML dialects; harder canonicalization |

## Recommendation
Use **JSON as the canonical machine-readable manifest**, with a strict versioned JSON Schema. Keep human-authored instructions, start cards, decisions, routes and handoffs in Markdown. Users should normally edit project configuration through Switchboard UI/CLI rather than hand-editing JSON; advanced users can still inspect and edit the manifest directly.

If comments or hand-editability prove important, use a separate Markdown project guide rather than adding a second competing manifest. Do not maintain both TOML and JSON as independent authorities.

## Decision still required
Owner must approve JSON as canonical, confirm filename/location and decide whether the manifest is edited directly or primarily through UI/CLI. Until then, the current JSON Schema remains a candidate only.
