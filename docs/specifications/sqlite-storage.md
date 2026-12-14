# SQLite storage and transaction specification

**Status:** Proposed technical baseline for Phase A review. SQLite is accepted; driver and tuning remain evidence-dependent.

## 1. Responsibilities and boundaries
SQLite is the Local Core's durable structured metadata store. It stores project/asset/source/knowledge/session/policy/audit references and lifecycle state. It is not the canonical owner of external originals, Git object history, or arbitrary binary project files.

The Knowledge Engine exposes the Knowledge API. Other Local Core components use narrow internal repositories/services; agents and third-party tools never open the database file directly.

## 2. Database layout
Initial deployment uses one application-managed database per Switchboard home unless testing demonstrates a need to split. The database contains:
- Schema and migration ledger.
- Project and authority declarations.
- Repository registrations and observations.
- Asset, revision, location and project association records.
- Source records, extraction runs and derived knowledge.
- Claims, relationships, evidence links and decision records.
- Agent roles, adapters, sessions, sandboxes and permission decisions.
- Submissions, reviews and approval records.
- Conversation metadata and message records subject to retention policy.
- Audit events and outbox/job records.

Large extracted text, previews, embeddings and other derived payloads may live in a managed content area referenced by stable IDs/checksums. The database records source version, storage location, processor version and rebuildability. Originals remain at their declared authority.

## 3. Required integrity rules
- Enable foreign-key enforcement on every connection and verify it at startup.
- Use unique constraints for stable IDs and natural uniqueness scopes.
- Use foreign keys for relationships that must not orphan.
- Use explicit status/state constraints; unknown states fail closed.
- Store timestamps in one documented UTC representation; display local time only in UI.
- Store sizes as integers and hashes with algorithm labels.
- Distinguish nullable/unknown from empty/false.
- Never use path, hash, title or timestamp as a primary identity.
- Preserve historical records for decisions, approvals and source versions; corrections append or supersede rather than silently overwrite.
- Apply schema migrations transactionally and record migration ID, checksum and application time.

## 4. Transaction model
- A user-visible operation that changes authoritative metadata is one transaction or a recoverable multi-step operation with journal/outbox.
- Filesystem changes and database commits are not one atomic transaction. Use explicit operation records: Prepared -> Applied -> Verified -> Completed, with failure/recovery states.
- Do not hold a write transaction while calling an agent, external process, network service or slow parser.
- Keep write transactions short. Parse/compute outside transaction; commit validated results in bounded batches.
- Use idempotency keys for retried commands that can create side effects.
- Use compare-and-swap/version checks when applying a result based on previously read state.
- Do not treat a timeout as proof that an operation failed; inspect operation journal before retry.

## 5. Concurrency
Initial design: one coordinated writer queue per database, bounded concurrent readers. WAL is the candidate journal mode, subject to filesystem/platform validation. All writers go through the Local Core coordinator; do not rely on each component independently retrying lock errors.

Define a bounded busy timeout and bounded retry with jitter for transient lock contention. Surface persistent contention as an observable error. Do not retry constraint, corruption or malformed-data errors as if they were transient.

WAL is not suitable for every network filesystem or removable/shared volume. The supported database location is local storage unless a tested deployment contract says otherwise. Backups must use SQLite-aware snapshot/backup procedures.

## 6. Durability and recovery
Benchmark and document journal mode, synchronous setting, checkpoint policy and filesystem assumptions. Prefer durability over throughput for authoritative decisions, approvals and source records. Derived indexes may be rebuilt but must not compromise source metadata durability.

Startup performs integrity/version checks and reports recovery needs. It must not silently delete, recreate or “repair” a damaged database. Recovery creates a preserved copy, reports findings, and requires an explicit restore/rebuild path.

## 7. Indexing
- FTS5 is the initial full-text search target.
- Every indexed document/chunk maps to source ID, source version, locator, extraction run and access scope.
- Updates replace only derived index rows for the relevant source version; historical source/provenance remains.
- Search filters authorization/project scope before exposing excerpts.
- FTS rebuild is deterministic for a fixed corpus, tokenizer/configuration and processor version; ranking order may be versioned separately.
- Embeddings are optional derived indexes, never the only retrieval path or sole record of knowledge.

## 8. Driver evaluation
Benchmark at least two maintained Go SQLite driver candidates where feasible. Compare:
- FTS5 availability/build flags and portability.
- Query/ingest throughput on representative corpus.
- Concurrent reader/writer behavior and lock handling.
- Context cancellation and error reporting.
- Cross-compilation and target Linux compatibility.
- CGO/toolchain burden, binary size and distribution.
- Backup API support, extensions, maintenance and security history.

Record versions, hardware, OS/kernel, test corpus, commands, repeated runs and results. Do not select solely from synthetic microbenchmarks.

## 9. Acceptance
- Migrations are repeatable, checksummed and transactional.
- Foreign-key enforcement is verified per connection.
- Concurrent readers and serialized writes preserve invariants.
- Crash/fault injection yields recoverable states.
- Backup/restore passes with live database activity.
- FTS rebuild returns equivalent source-backed records.
- No agent/tool can read or mutate SQLite outside authorized API.
