# Schema fixture sets

Each draft schema has one synthetic valid candidate and one intentionally invalid empty-object fixture.

- `valid/`: examples intended to satisfy the corresponding draft schema.
- `invalid/`: empty objects intended to fail required-field validation.

Run `python tests/validate_schemas.py` from the repository root. The validator checks each schema against the Draft 2020-12 meta-schema, enables format checking, requires every valid fixture to pass and every invalid fixture to fail.

All content is synthetic. A successful fixture run validates the current draft shape only; it does not mean the contract has been owner-approved or is stable for external consumers.
