# Open questions and evidence gates

Only unresolved matters belong here. Accepted decisions are in `status/decision-register.md`.

## Phase A closure
1. Final project manifest filename/schema/versioning.
2. Knowledge API requests/responses/errors.
3. Asset/revision/location schema and migrations.
4. Adapter event protocol, capability schema and compatibility.
5. Permission syntax and exact approval binding semantics.
6. Research Package schema.
7. Agent Director projection manifest and publication transport.
8. Staging artifact lifecycle and review interface.
9. Project backup scope and restore policy.
10. Final conversation data lifecycle, retention and deletion; owner approval before M6 deletion implementation.

## Evidence-dependent technical choices
- SQLite driver: benchmark maintained Go candidates on target workloads (FTS5, queries, ingest, concurrency, memory, build and restore).
- Sandbox backend: G1 tests rootless Podman and Bubblewrap on target hardware.
- Native app isolation: measure each installed application/version.
- Hardware profile: index, FTS5, scan, conversion and local-model workloads.
- GUI toolkit: defer to M7.
- Large binary retention: preserve metadata; decide snapshots after size/backup measurements.
- Local model: include only if capability/performance is practical.
- Agent Director distribution: export file, authenticated read-only endpoint or both; no public release by default.
- Git credential broker: no reusable credentials in agent environments.

## Owner approvals still required
Approve final project manifest schema, data lifecycle, binary snapshot policy, external publication destinations/recipients, and any proposed relaxation of sandbox/network defaults.

Do not block early milestone specification on GUI toolkit or local model preference.
