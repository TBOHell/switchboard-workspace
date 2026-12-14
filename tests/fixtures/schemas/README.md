# Schema fixture sets

Each schema has one synthetic valid candidate and one intentionally invalid empty-object fixture.

- `valid/`: examples intended to satisfy the corresponding draft schema.
- `invalid/`: empty objects intended to fail required-field validation.

All content is synthetic. These fixtures are not proof of schema conformance until run through a JSON Schema 2020-12 validator with format checking enabled. The test harness must report schema ID, fixture path and validation errors, and must verify that every invalid fixture is rejected.

