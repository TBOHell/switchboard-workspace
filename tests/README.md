# Test assets

This directory contains synthetic tests, golden fixtures, fault-injection drills, adversarial inputs and acceptance evidence.

- [Schema fixture sets](fixtures/schemas/README.md) provide one or more valid and invalid examples for every draft JSON Schema.
- `validate_schemas.py` validates schema structure and all fixture pairs using JSON Schema Draft 2020-12 with format checking.
- Multi-file asset revision fixtures verify that required members are present and capture state is explicitly confirmed.
- `scripts/verify.sh` runs gofmt, race-enabled tests, vet, build, CLI/Core lifecycle, forced-process-exit recovery and socket cleanup.
- `scripts/verify-offline.sh` runs the same suite in a Linux network namespace with Go module fetching disabled; exit 77 means the host cannot establish the isolation and no offline claim can be made.
- `fixtures/authority/mixed-project.json` is a semantic test fixture only, not the canonical Project Manifest schema.
- `validate_docs.py` checks local Markdown links and ensures every product requirement ID appears in the traceability matrix.
- The Phase A specification-validation workflow runs both checks on specification branch pushes and pull requests.

The [testing strategy](../docs/testing/strategy.md) defines the six test groups and test families. The [acceptance matrix](../docs/testing/acceptance-matrix.md) maps evidence to milestones.

Do not store secrets or private user project data in fixtures. Synthetic fixtures should be representative without disclosing real project content.
