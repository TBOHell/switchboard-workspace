# ADR-0018: Use JSON as canonical project manifest

**Status:** Accepted by the owner on 2026-12-17  
**Related:** Project authority; project manifest semantics; home layout; manifest format comparison.

## Context
Switchboard needs one machine-readable project declaration for identity, instructions, records, repositories, assets, authority, policies and publication rules. A logical project may span several Git repositories and non-Git roots. Storing a separate competing manifest in every repository would create ambiguity. Human-readable instructions and decisions already have Markdown as a natural home.

## Decision
Use strict versioned JSON as the canonical machine-readable project manifest, validated against JSON Schema Draft 2020-12. Keep one declaration in the Switchboard home project registry. Use `$SWITCHBOARD_HOME/projects/<project-id>/project.json`. The manifest points to authoritative project records and repositories; it does not relocate them.

Users normally edit configuration through Switchboard UI/CLI; advanced users can inspect/edit JSON. Keep human-authored instructions, start cards, decisions, routes, questions and handoffs in Markdown. Do not maintain a parallel TOML/YAML manifest.

## Alternatives
- TOML: better comments/readability, but nested project structures are awkward and validation requires separate conversion/tooling.
- YAML: compact and familiar, but implicit typing, parser/dialect differences and loader complexity increase risk.
- Multiple per-repository manifests: useful for local tools, but a project spanning repositories risks multiple conflicting project authorities.
- Multiple formats: flexible but creates conversion, ambiguity and multiple-authority problems.

## Consequences
- Stable, strict parser and direct schema validation.
- No inline comments; use Markdown companion records.
- UI/CLI must provide approachable editing and validation.
- A project home relocation/backup must include the project registry.
- Agent Director may publish a sanitized, read-only projection, never a second writable manifest authority.

## Shared asset authority
Every affected project must explicitly permit the local owner to inspect and replace the exact referenced asset and register its revision. Missing, conflicting or revoked authority denies the change. One consolidated owner review covers all affected projects. A change to any declaration invalidates the review. These declarations grant no managed-session rights. Target registration alone never grants asset authority.

Schema evolution, migration and durable asset registry storage are separate decisions.
