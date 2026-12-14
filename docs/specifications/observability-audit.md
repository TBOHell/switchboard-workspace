# Observability and audit specification

**Status:** Required architectural capability; event schema to be finalized.

## Purpose
Make consequential operations understandable and recoverable without logging credentials or excessive private content.

## Events to record
Session lifecycle; permission decision; sandbox create/stop/cleanup; repository fetch/commit/push/merge/rebase; tool install/update/disable; file revision registration; Knowledge state transition; Research Package intake/review; Agent Director generation/publication; backup/restore; source deletion/retention; Gateway network request/decision; user approval/rejection.

## Event fields
Event ID, timestamp, actor/session, project, component, operation, target identifier, safe parameter summary, authority/permission decision, enforcement mechanism/state, result/error class, correlation/request ID, source version and related artifact reference.

## Privacy
Never log secret values, access tokens, passwords or private keys. Do not duplicate entire private document/conversation payloads into general logs. Apply access controls and retention to audit records. Redact URLs/query parameters when they carry sensitive data.

## User visibility
Expose human-readable timelines for repository status, agent actions, approvals, file revisions, knowledge processing, publication, failures and recovery. Clearly distinguish planned action, attempted action, completed action and verified enforcement.

## Acceptance
An operator can answer who acted, what operation was attempted, on which target, under what permission, by what mechanism, with what result and evidence—without exposing secrets.
