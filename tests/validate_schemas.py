#!/usr/bin/env python3
"""Validate draft JSON Schemas and their synthetic fixture pairs."""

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
}


def load_json(path: Path):
    import json
    with path.open("r", encoding="utf-8") as stream:
        return json.load(stream)


def main() -> int:
    failures = []
    checker = FormatChecker()

    for fixture_name, schema_name in PAIRS.items():
        schema_path = SCHEMA_DIR / schema_name
        valid_path = FIXTURE_ROOT / "valid" / f"{fixture_name}.json"
        invalid_path = FIXTURE_ROOT / "invalid" / f"{fixture_name}.json"

        try:
            schema = load_json(schema_path)
            Draft202012Validator.check_schema(schema)
            validator = Draft202012Validator(schema, format_checker=checker)
            valid_data = load_json(valid_path)
            invalid_data = load_json(invalid_path)
        except (OSError, ValueError, SchemaError) as error:
            failures.append(f"{fixture_name}: could not load/check schema or fixture: {error}")
            continue

        valid_errors = sorted(validator.iter_errors(valid_data), key=lambda e: list(e.path))
        if valid_errors:
            failures.append(
                f"{fixture_name}: valid fixture rejected: "
                + "; ".join(error.message for error in valid_errors)
            )

        invalid_errors = list(validator.iter_errors(invalid_data))
        if not invalid_errors:
            failures.append(f"{fixture_name}: invalid fixture unexpectedly accepted")

    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1

    print(f"Validated {len(PAIRS)} draft schemas and {len(PAIRS) * 2} fixtures.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
