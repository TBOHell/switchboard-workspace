# Open questions and evidence gates

This file tracks unresolved choices only. Accepted direction is summarized in `status/decision-register.md`; technical detail is in linked specifications. “Drafted” means documented for review, not approved.

## Phase A owner review
1. **Project manifest serialization and filename** — JSON recommendation is proposed in ADR-0018; decide canonical serialization, filename/location, companion human-readable files and compatibility policy.
2. **Knowledge API contract** — request/response envelopes and operation-specific argument/result schemas drafted; finalize remaining result shapes (especially generic record/provenance payloads), local transport, authentication/authorization context and versioning.
3. **Agent adapter protocol** — event-specific payload schemas drafted; finalize wire encoding, streaming/backpressure, cancellation latency, artifact transfer/replay and compatibility rules.
4. **Permission policy syntax** — dimensions/evaluation and approval schema drafted; finalize selectors, inheritance, expiry, approval UX and single-use semantics.
5. **Research Package schema** — source-version-level evidence locators are required; finalize source identity/deduplication rules and package versioning.
6. **Agent Director manifest/publication** — manifest and workflow drafted; choose distribution mechanism(s), access model, revocation limits and publication approval flow.
7. **Staging lifecycle** — state machine and approval binding drafted; finalize artifact storage, validators, partial acceptance, rejection retention and apply recovery.
8. **Conversation data lifecycle** — ADR-0021 proposes managed-session capture and deletion behavior; owner must approve capture gaps, retention classes, deletion effects, backup expiry and unsupported-claim handling before M6.
9. **Relational schema** — logical table map drafted; finalize ID encoding, timestamp representation, normalized schema, content store and migration policy before M3.
10. **Backup policy** — ADR-0022 proposes local-first coverage; select destinations, cadence, retention, encryption/key ownership, RPO/RTO and required coverage before destructive workflows.
11. **Asset boundary and revision model** — model drafted; decide multi-file project boundaries, stable-save app rules, large binary snapshot retention and asset deletion behavior.
12. **Repository Manager command/API surface** — semantics drafted; finalize command names, exact Git operation allowlist, worktree path policy and per-operation approvals.
13. **Audit retention** — event model/schema drafted; choose retention/rotation and integrity-evidence requirements.
14. **Processor/tool compatibility** — processor and Tool Chest contracts drafted; finalize package trust/signature, update verification, rollback and compatibility rules.
15. **Sandbox backend** — ADR-0023 proposes evaluating rootless Podman first and Bubblewrap second; select only after G1 target-machine evidence.
16. **SQLite driver/durability** — ADR-0019/0020 propose the benchmark shortlist and WAL/FULL baseline; final choice requires target hardware/filesystem tests.
17. **Remote agent isolation language** — ADR-0024 clarifies that local adapters/tools can be sandboxed but remote inference cannot be enclosed by a local container; approve wording and assurance labels before managed cloud adapters.

## Evidence-dependent technical choices
- **SQLite driver/profile:** benchmark mattn/go-sqlite3 and modernc.org/sqlite first on target workloads; ncruces is a secondary portability candidate. Verify FTS5, ingest/query, concurrency, memory, build, backup/restore, CGO and target Linux distribution.
- **SQLite durability tuning:** measure WAL suitability, FULL/NORMAL trade-off, busy timeout, checkpoint policy and crash recovery on target storage.
- **Sandbox backend:** G1 tests rootless Podman and Bubblewrap on target hardware; VM backend only if required by risk/compatibility.
- **Native app isolation:** measure each installed application/version and launch packaging method.
- **Hardware profile:** index, FTS5, scan, conversion, multi-agent and local-model workloads.
- **GUI toolkit:** defer to M7.
- **Large binary retention:** preserve revision metadata; decide snapshots after size/backup measurements.
- **Local model:** include only if capability/performance is practical.
- **Git credential broker:** choose host integration without reusable credentials in agent environments.
- **External research:** choose browser/search adapters only after data-egress and Gateway contracts are defined.

## Owner approvals still required
Approve final interface schemas, conversation lifecycle, backup policy, multi-file asset boundaries, external publication destinations/recipients, project manifest serialization and any proposed relaxation of sandbox/network defaults.

Do not block M0/M1 specification on GUI toolkit or local model preference.
