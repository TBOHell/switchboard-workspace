# ADR-0018: Use JSON as canonical project manifest

**Status:** Proposed — owner decision required  
**Related:** Project authority; project manifest semantics; manifest format comparison.

## Context
Switchboard needs one machine-readable project declaration for identity, instructions, records, repositories, assets, authority, policies and publication rules. The manifest is consumed by the Local Core and UI/CLI, validated and versioned. Human-readable project instructions and decisions already have Markdown as a natural home.

## Proposal
Use strict versioned JSON as the canonical machine-readable project manifest, validated against JSON Schema Draft 2020-12. Users normally edit configuration through Switchboard UI/CLI; advanced users can inspect/edit JSON. Keep human-authored instructions, start cards, decisions, routes, questions and handoffs in Markdown. Do not maintain a parallel TOML/YAML manifest.

## Alternatives
- TOML: better comments/readability, but nested project structures are awkward and validation requires separate conversion/tooling.
- YAML: compact and familiar, but implicit typing, parser/dialect differences and loader complexity increase risk.
- Multiple formats: flexible but creates conversion, ambiguity and multiple-authority problems.

## Consequences
- Stable, strict parser and direct schema validation.
- No inline comments; use Markdown companion records.
- UI/CLI must provide approachable editing and validation.
- Filename, canonical location and migration policy still need owner decision.

## Decision request
Approve JSON as canonical manifest serialization, or reject and select an alternative. Until approval, schema and examples remain candidates only.
