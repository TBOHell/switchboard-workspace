# SQLite storage and transaction specification

**Status:** SQLite and the provisional ADR-0020 durability baseline are accepted. Driver, tuning and schema remain open.

## 1. Responsibilities and boundaries
SQLite is the Local Core's durable structured metadata store. It stores project/asset/source/knowledge/session/policy/audit references and lifecycle state. It is not the canonical owner of external originals, Git object history, or arbitrary binary project files.

The Knowledge Engine exposes the Knowledge API. Other Local Core components use narrow internal repositories/services; agents and third-party tools never open the database file directly.

## 2. Database layout
Initial deployment uses one application-managed database per Switchboard home unless testing demonstrates a need to split. The database contains schema/migrations; project and authority declarations; repository registrations/observations; assets/revisions/locations/associations; source records/extraction runs/knowledge; claims/relationships/evidence/decisions; agent roles/adapters/sessions/sandboxes/permissions; submissions/reviews/approvals; conversation metadata/messages under retention policy; audit events and outbox/job records.

Large extracted text, previews, embeddings and other derived payloads may live in a managed content area referenced by stable IDs/checksums. Originals remain at their declared authority.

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
- Read back critical PRAGMA values after setting them; unknown PRAGMA names may be silently ignored.

## 4. Transaction model
A user-visible operation that changes authoritative metadata is one transaction or a recoverable multi-step operation with journal/outbox. Filesystem changes and database commits are not one atomic transaction. Use explicit operation records: Prepared -> Applied -> Verified -> Completed, with failure/recovery states.

Use idempotency keys for retried side effects and compare-and-swap/version checks for results based on previously read state. Do not hold a write transaction while calling agents, external processes, network services or slow parsers. Parse/compute outside transaction; commit validated results in bounded batches. A timeout is not proof that an operation failed; inspect the journal before retry.

## 5. Concurrency
Initial design: one coordinated writer queue per database, bounded concurrent readers. WAL is the accepted journal mode, subject to filesystem/platform validation. WAL permits readers alongside a writer but still has one writer; all processes must be on the same host and the database must not reside on a network filesystem. All writers go through the Local Core coordinator; do not rely on each component independently retrying lock errors.

Define a bounded busy timeout and bounded retry for transient lock contention. Surface persistent contention as an observable error. Do not retry constraint, corruption or malformed-data errors as transient errors. Keep read transactions short to avoid checkpoint starvation/WAL growth.

## 6. Durability and recovery
Benchmark and document journal mode, synchronous setting, checkpoint policy and filesystem assumptions. ADR-0020 sets FULL synchronous durability for authoritative records until target benchmarks justify a change. In WAL mode, NORMAL can lose the latest committed transaction after power loss even though database consistency is preserved. Derived indexes may be rebuilt but must not compromise source metadata durability.

Startup performs integrity/version checks and reports recovery needs. It must not silently delete, recreate or “repair” a damaged database. Recovery creates a preserved copy, reports findings, and requires an explicit restore/rebuild path.

## 7. Indexing
FTS5 is the initial full-text search target. Every indexed document/chunk maps to source ID, source version, locator, extraction run and access scope. Updates replace only derived index rows for the relevant source version; historical source/provenance remains.

Start with the documented Unicode61 tokenizer and test multilingual/technical corpora. FTS rebuild is deterministic for a fixed corpus, tokenizer/configuration and processor version; ranking order may be versioned separately. Embeddings are optional derived indexes, never the only retrieval path or sole record of knowledge.

## 8. Driver evaluation
Benchmark maintained Go SQLite driver candidates on target hardware. Compare FTS5 availability/build flags, target compatibility, query/ingest, concurrent reader/writer behavior, cancellation/error reporting, CGO/toolchain burden, binary size, backup API, maintenance and security history. See the [driver evaluation](sqlite-driver-evaluation.md) for the current shortlist and evidence.

Record versions, hardware, OS/kernel, test corpus, commands, repeated runs and results. Do not select solely from synthetic microbenchmarks.

## 9. Detailed proposed profile
See the [SQLite implementation profile](sqlite-implementation-profile.md) for the accepted ID and time representation, PRAGMA candidates, FTS tokenizer and target benchmark workload. See [migration 1](sqlite-migration-001.md) for the initial registration history.

## 10. Acceptance
Migrations are repeatable/checksummed/transactional; foreign-key enforcement is verified per connection; concurrent readers and serialized writes preserve invariants; crash/fault injection yields recoverable states; backup/restore passes; FTS rebuild returns equivalent source-backed records; no agent/tool can read or mutate SQLite outside authorized API.
