#!/usr/bin/env python3
"""Validate draft JSON Schemas and all synthetic valid/invalid fixtures."""

from pathlib import Path
import sys

from jsonschema import Draft202012Validator, FormatChecker
from jsonschema.exceptions import SchemaError

ROOT = Path(__file__).resolve().parents[1]
SCHEMA_DIR = ROOT / "schemas"
FIXTURE_ROOT = ROOT / "tests" / "fixtures" / "schemas"

PAIRS = {
    "project-manifest": "project-manifest.schema.json",
    "permission-policy": "permission-policy.schema.json",
    "research-package": "research-package.schema.json",
    "agent-event": "agent-event.schema.json",
    "agent-capability-manifest": "agent-capability-manifest.schema.json",
    "agent-director-manifest": "agent-director-manifest.schema.json",
    "submission": "submission.schema.json",
    "api-error": "api-error.schema.json",
    "backup-manifest": "backup-manifest.schema.json",
    "handoff": "handoff.schema.json",
    "decision-record": "decision-record.schema.json",
    "gateway-request": "gateway-request.schema.json",
    "agent-delegation": "agent-delegation.schema.json",
    "audit-event": "audit-event.schema.json",
    "knowledge-api-request": "knowledge-api-request.schema.json",
    "knowledge-api-response": "knowledge-api-response.schema.json",
    "permission-approval": "permission-approval.schema.json",
    "processor-manifest": "processor-manifest.schema.json",
    "asset-package-revision": "asset-package-revision.schema.json",
}


def load_json(path: Path):
    import json
    with path.open("r", encoding="utf-8") as stream:
        return json.load(stream)


def main() -> int:
    failures = []
    checker = FormatChecker()
    valid_count = 0
    invalid_count = 0

    for fixture_name, schema_name in PAIRS.items():
        schema_path = SCHEMA_DIR / schema_name
        valid_paths = sorted((FIXTURE_ROOT / "valid").glob(f"{fixture_name}*.json"))
        invalid_paths = sorted((FIXTURE_ROOT / "invalid").glob(f"{fixture_name}*.json"))

        try:
            schema = load_json(schema_path)
            Draft202012Validator.check_schema(schema)
            validator = Draft202012Validator(schema, format_checker=checker)
        except (OSError, ValueError, SchemaError) as error:
            failures.append(f"{fixture_name}: could not load/check schema: {error}")
            continue

        if not valid_paths:
            failures.append(f"{fixture_name}: no valid fixtures found")
        if not invalid_paths:
            failures.append(f"{fixture_name}: no invalid fixtures found")

        for path in valid_paths:
            try:
                data = load_json(path)
            except (OSError, ValueError) as error:
                failures.append(f"{path.name}: could not load fixture: {error}")
                continue
            errors = sorted(validator.iter_errors(data), key=lambda e: list(e.path))
            if errors:
                failures.append(
                    f"{path.name}: valid fixture rejected: "
                    + "; ".join(error.message for error in errors)
                )
            valid_count += 1

        for path in invalid_paths:
            try:
                data = load_json(path)
            except (OSError, ValueError) as error:
                failures.append(f"{path.name}: could not load fixture: {error}")
                continue
            errors = list(validator.iter_errors(data))
            if not errors:
                failures.append(f"{path.name}: invalid fixture unexpectedly accepted")
            invalid_count += 1

    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1

    print(f"Validated {len(PAIRS)} draft schemas, {valid_count} valid fixtures and {invalid_count} invalid fixtures.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
