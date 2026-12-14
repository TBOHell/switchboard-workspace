# Schemas

This directory contains draft machine-readable contracts. Draft schemas are validation aids for review, not yet stable public APIs or implementation authorization.

## Current drafts
- `project-manifest.schema.json` — JSON serialization candidate for project manifest semantics.
- `permission-policy.schema.json` — independent-grant policy candidate.
- `permission-approval.schema.json` — exact-operation human approval record.
- `research-package.schema.json` — Research Package envelope and evidence structure.
- `agent-event.schema.json` — provider-independent event envelope.
- `agent-capability-manifest.schema.json` — adapter capability declarations.
- `agent-delegation.schema.json` — bounded child-task delegation.
- `agent-director-manifest.schema.json` — curated projection manifest.
- `submission.schema.json` — staged submission envelope.
- `api-error.schema.json` — common error envelope.
- `knowledge-api-request.schema.json` and `knowledge-api-response.schema.json` — Knowledge API envelopes.
- `gateway-request.schema.json` — outbound request to the Network Gateway.
- `processor-manifest.schema.json` — Knowledge Engine processor registration.
- `backup-manifest.schema.json` — backup inventory and integrity record.
- `handoff.schema.json` — project continuation handoff.
- `decision-record.schema.json` — durable project decision metadata.
- `audit-event.schema.json` — append-only operational event.

## Fixtures
`tests/fixtures/schemas/valid/` and `invalid/` contain one synthetic example pair for every current schema. Run `python tests/validate_schemas.py` to validate the Draft 2020-12 schemas and fixture pairs with format checking.

## Still required
- Operation-specific Knowledge API argument/result schemas.
- Conversation export/lifecycle record.
- Compatibility/migration tests for schema version changes.

## Schema rules
Each schema declares JSON Schema dialect, identifier, version and compatibility policy. Use strict validation for authorization/security-relevant fields. Unknown optional extension data must be namespaced. Unknown permission or required fields fail closed.

A schema file is not accepted merely because it parses or its sample fixtures pass. It must match its semantic contract, pass adversarial fixtures and receive owner review. All current schemas are drafts; the project manifest JSON serialization in particular remains an owner decision.
