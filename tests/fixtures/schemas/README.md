# Schema fixture sets

Each draft schema has one or more synthetic valid examples and one or more intentionally invalid examples.

- `valid/`: examples intended to satisfy the corresponding draft schema.
- `invalid/`: examples intended to fail required-field, operation-specific or cross-field validation.

Run `python tests/validate_schemas.py` from the repository root. The validator checks each schema against the Draft 2020-12 meta-schema, enables format checking, requires every valid fixture to pass and every invalid fixture to fail.

The extra fixtures exercise important cross-field rules: remote inference must be labelled remote-external, failed Knowledge API responses must carry structured errors, mutating requests require idempotency keys, Researcher claims require exact source-version evidence, network permission rules require purpose/data-class declarations, approval records require expiry/use policy, and project Gateway destinations require declared data classes.

All content is synthetic. A successful fixture run validates the current draft shape only; it does not mean the contract has been owner-approved or is stable for external consumers.
