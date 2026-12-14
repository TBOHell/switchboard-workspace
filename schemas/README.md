# Schemas

This directory contains draft machine-readable contracts. Draft schemas are validation aids for review, not yet stable public APIs or implementation authorization.

## Current drafts
- project-manifest.schema.json — JSON serialization candidate for project manifest semantics.
- permission-policy.schema.json — typed independent-grant policy candidate.
- permission-approval.schema.json — exact-operation human approval record.
- research-package.schema.json — Research Package envelope and source-version evidence structure.
- asset-package-revision.schema.json — stable single-file/multi-file asset revision manifest.
- agent-event.schema.json — provider-independent event envelope and event-specific payload rules.
- agent-capability-manifest.schema.json — adapter capability declarations.
- agent-delegation.schema.json — bounded child-task delegation.
- agent-director-manifest.schema.json — curated projection manifest.
- submission.schema.json — staged submission envelope.
- api-error.schema.json — common error envelope.
- knowledge-api-request.schema.json and knowledge-api-response.schema.json — operation-aware Knowledge API envelopes.
- gateway-request.schema.json — outbound request to the Network Gateway.
- processor-manifest.schema.json — Knowledge Engine processor registration.
- backup-manifest.schema.json — backup inventory and integrity record.
- handoff.schema.json — project continuation handoff.
- decision-record.schema.json — durable project decision metadata.
- audit-event.schema.json — append-only operational event.

## Fixtures
tests/fixtures/schemas/valid/ and invalid/ contain synthetic examples for every current schema. Run python tests/validate_schemas.py to validate Draft 2020-12 schemas and all fixture pairs with format checking.

## Still required
- Conversation export/lifecycle record schema after owner approves the retention/deletion contract.
- Migration/compatibility tests for schema version changes.
- Target-system integration and security tests; schema validation is not runtime enforcement.

## Schema rules
Each schema declares JSON Schema dialect, identifier, version and compatibility policy. Use strict validation for authorization/security-relevant fields. Unknown optional extension data must be namespaced. Unknown permission or required fields fail closed.

A schema file is not accepted merely because it parses or its sample fixtures pass. It must match its semantic contract, pass adversarial fixtures and receive owner review. All current schemas are drafts; project manifest serialization/path and permission selectors remain owner decisions.
