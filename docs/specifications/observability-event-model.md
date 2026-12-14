# Observability event model

**Status:** Proposed event contract supplement.

## Event envelope
- Event ID and schema version.
- UTC timestamp and monotonic sequence within producer where available.
- Actor kind/ID, session ID and project ID.
- Producer component and producer version.
- Operation name and target type/ID.
- Correlation/causation IDs.
- Outcome: attempted, allowed, denied, started, completed, failed, cancelled or interrupted.
- Authorization decision ID and enforcement state.
- Safe summary, error class and related artifact/source reference.

## Event integrity
Events are append-only in the application model. Corrections append a correction/reference event; they do not rewrite history. A local administrator may rotate/archive logs under retention policy, with an audit record of the archive operation. Hash chaining is a possible tamper-evidence enhancement, not a substitute for access control or backups.

## Ordering
Wall-clock timestamps can be wrong or adjusted. Use sequence/correlation IDs for causal ordering within a producer/session. Do not infer a global total order across independent processes from timestamps alone.

## Privacy
Allowlisted structured fields only. Secret scanning/redaction occurs before persistence. Avoid arbitrary raw command lines, full URLs with query secrets, prompts, full file content or unrestricted environment dumps.

## User-facing activity
Render operation intent separately from result and verification. A permission decision is not proof enforcement succeeded. A successful process exit is not proof output was accepted. A commit is not proof it was pushed.
