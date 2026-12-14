# Testing and verification strategy

**Status:** Adopted testing direction; test harness and detailed cases are implemented milestone by milestone.

## Principles
Tests demonstrate behavior, not only documentation. Run on actual target hardware/OS. Record environment, evidence and limitations. Never claim enforcement based only on configuration. Important state transitions must be observable and recoverable. Start each test family when functionality exists and retain it as regression. Test safe failure and offline operation.

## Six test groups

### A. Core correctness
1. Golden behavior/deterministic outputs.
2. Authority and rebuild integrity.
3. Cross-system consistency and freshness.
4. Adapter contract conformance.
5. Git workflow correctness.
6. Research provenance and knowledge-state integrity.
7. Agent Director content/version correctness.

### B. Reliability and recovery
8. Fault injection/crash recovery.
9. Offline operability.
10. Backup and restore.
11. Resource exhaustion/graceful degradation.
12. Upgrade/migration compatibility.
13. Session cleanup and resumability.

### C. Security
14. Permission enforcement.
15. Sandbox isolation and escape attempts.
16. Network bypass prevention.
17. Adversarial agent security: direct/indirect prompt injection, malicious content, memory poisoning, data exfiltration, tool misuse and cross-agent manipulation.
18. Approval integrity/replay prevention.
19. Tool/dependency integrity and permission expansion.
20. Auditability and privacy/log protection.

### D. Agent operations
21. Cross-agent handoffs and multi-agent coordination.
22. Concurrency/resource contention.
23. Agent Director aware-vs-managed boundary.
24. Conversation capture/lifecycle behavior.

### E. Data governance
25. Data lifecycle/deletion propagation.
26. Provenance, retention and unsupported-claim handling.
27. Source-version freshness/stale-result disclosure.

### F. Human operation
28. Operator acceptance and comprehensible status.
29. Review/approval clarity and recoverability.
30. Usability across Application, Workspace and Headless where applicable.

## Evidence record
Each result includes test ID, version/commit, environment, fixture/input, expected/actual behavior, logs/artifacts, pass/fail/blocked status and known limitations. Security evidence records the mechanism tested.

## Offline definition
Local Core capabilities remain operational without network: project access, local Git inspection/authorized commits, Library, Workshop with installed apps, Knowledge Engine, local tools/agents, history, handoffs and staging. Remote fetch/push, cloud agents, external research, downloads and updates may be unavailable but fail gracefully.

## Performance
Set targets after workload characterization. Benchmark repository sizes, asset counts, concurrent knowledge readers, serialized writes, FTS5 queries, rebuilds, ingestion, conversions and local agents on target hardware.

## Database validation
Test FTS5 correctness, WAL behavior, one-writer coordination, bounded readers, busy handling, crash consistency, backup/restore, migrations, query performance and Go driver comparison.
