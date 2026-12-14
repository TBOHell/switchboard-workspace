# Testing strategy

## Purpose
Prove behavior, recoverability, security boundaries and human-operability. A configuration setting or successful happy-path run is not proof.

## Test groups

### 1. Core correctness
Pure unit tests, contract tests, golden fixtures, state-machine transition tests, parser/schema validation, migration tests, deterministic rebuild checks, idempotency tests, Markdown link validation and requirements traceability validation.

### 2. Reliability and recovery
Fault injection at every durable transition; process termination; power-loss simulation where practical; database lock/contention; disk full; permission denied; malformed/corrupt input; partial writes; interrupted Git/asset operations; backup restore; migration interruption; cleanup failure.

### 3. Security
Sandbox escape/path traversal/symlink races; filesystem boundary; process/IPC exposure; network DNS/raw socket/IPv4/IPv6/proxy/LAN bypass; credential leakage; prompt injection; tool supply-chain/update abuse; cross-project and cross-agent access; approval replay/tampering; stale approval; malicious archive/parser payloads; resource exhaustion.

### 4. Agent Operations
Two distinct adapters against same role/task fixture; equivalent permission/context; lifecycle transitions; cancellation and timeout; interrupted recovery; handoff completeness; session isolation; concurrent agent worktrees; adapter capability misreporting; untrusted output. Use the [adapter conformance suite](adapter-conformance.md).

### 5. Data governance
Source-to-claim provenance; independence groups; stale invalidation; Extracted/Proposed/Verified/Decided transitions; conversation deletion impact; backup expiry; Agent Director exclusion/publication; staging approval binding; retention and restore. Use the [data lifecycle deletion drills](data-lifecycle-drills.md).

### 6. Human operation
Task-based usability tests: enter project, understand Git state, distinguish fetch from merge, approve exact change, inspect provenance, resolve ambiguous asset match, understand sandbox status, recover failed operation, review external publication and identify what remains unverified. Test status vocabulary against the [status model](../specifications/status-model.md).

## Test fixture policy
Fixtures use synthetic projects, files, conversations, repositories and agent outputs. No credentials, personal information or private user project content. Include representative large files, malformed files, unicode paths, spaces, symlinks, nested roots, case sensitivity and platform differences.

## Required test record
Every test result records test ID/version, code/spec commit, environment (OS/kernel/hardware/runtime), fixture version, command, result, logs/artifact references, limitations and reviewer. A pass on one machine does not prove all supported platforms.

## Acceptance semantics
- Pass: assertion executed and passed in declared environment.
- Fail: assertion executed and failed.
- Blocked: could not run due to missing prerequisite.
- Not tested: no evidence.
- Not applicable: reason recorded.
Do not report Blocked/Not tested as Pass.

## Test gates
- Security controls require adversarial bypass evidence.
- Durability claims require fault/recovery evidence.
- Performance claims require reproducible target hardware benchmarks.
- Provider independence requires at least two materially different adapters.
- Offline claims require network physically/logically disconnected test, not just DNS failure.
- Restore claims require actual restore into a clean recovery area.
- Native app isolation is recorded per application/build using the [native application matrix](native-app-matrix-template.md).
- Machine-readable contracts pass schema validation with positive and negative fixtures.
- Documentation links and requirement-to-test traceability pass automated validation.
