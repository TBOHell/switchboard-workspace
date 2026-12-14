# Test assets

This directory contains synthetic tests, golden fixtures, fault-injection drills, adversarial inputs and acceptance evidence.

- [Schema fixture sets](fixtures/schemas/README.md) provide one or more valid and invalid examples for every draft JSON Schema.
- `validate_schemas.py` validates schema structure and all fixture pairs using JSON Schema Draft 2020-12 with format checking.
- The Phase A schema-validation workflow runs this check on specification branch pushes and pull requests.

The [testing strategy](../docs/testing/strategy.md) defines the six test groups and test families. The [acceptance matrix](../docs/testing/acceptance-matrix.md) maps evidence to milestones.

Do not store secrets or private user project data in fixtures. Synthetic fixtures should be representative without disclosing real project content.
