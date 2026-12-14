# Schemas

This directory contains draft machine-readable contracts. Draft schemas are validation aids for review, not yet stable public APIs or implementation authorization.

## Current drafts
- `project-manifest.schema.json` — JSON serialization candidate for project manifest semantics.
- `permission-policy.schema.json` — independent-grant policy candidate.
- `research-package.schema.json` — Research Package envelope and evidence structure.
- `agent-event.schema.json` — provider-independent event envelope.
- `agent-capability-manifest.schema.json` — adapter capability declarations.
- `agent-delegation.schema.json` — bounded child-task delegation.
- `agent-director-manifest.schema.json` — curated projection manifest.
- `submission.schema.json` — staged submission envelope.
- `api-error.schema.json` — common error envelope.
- `gateway-request.schema.json` — outbound request to the Network Gateway.
- `backup-manifest.schema.json` — backup inventory and integrity record.
- `handoff.schema.json` — project continuation handoff.
- `decision-record.schema.json` — durable project decision metadata.
- `audit-event.schema.json` — append-only operational event.

## Fixtures
`tests/fixtures/schemas/valid/` and `invalid/` contain one synthetic example pair for every current schema. The invalid examples are intentionally empty objects and should fail required-field validation. These fixtures have not yet been run through a JSON Schema validator.

## Still required
- Knowledge API operation request/response payload schemas.
- Conversation export/lifecycle record.
- Automated JSON Schema 2020-12 validation with format checking and compatibility tests.

## Schema rules
Each schema declares JSON Schema dialect, identifier, version and compatibility policy. Use strict validation for authorization/security-relevant fields. Unknown optional extension data must be namespaced. Unknown permission or required fields fail closed. Include valid/invalid fixture sets and compatibility tests before a schema is accepted.

A schema file is not accepted merely because it parses as JSON. It must match its semantic contract and pass fixture validation. All current schemas are drafts; the project manifest JSON serialization in particular remains an owner decision.
