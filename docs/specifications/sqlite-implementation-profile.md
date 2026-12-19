# SQLite implementation profile — proposed baseline

**Status:** ADR-0020 establishes the durability baseline. Tuning values and the driver remain subject to target verification.

## 1. Storage model
- One application-managed database per Switchboard home initially.
- Database stored on local filesystem, not on a network share or removable volume by default.
- Originals and large binary assets remain in declared project/Library locations.
- SQLite stores structured metadata and durable lifecycle records; large derived payloads live in a managed content area referenced by digest.
- FTS5 is the baseline full-text index; embeddings are optional derived indexes.

## 2. IDs and timestamps
[ADR-0041](../../decisions/accepted/ADR-0041-internal-identifiers-and-time.md) specifies UUIDv7 identities as 16-byte BLOBs and UTC Unix microseconds as INTEGER. Keep existing external encodings and source date precision. Use explicit sequence values when order matters. See [migration 1](sqlite-migration-001.md).

## 3. Connection and integrity baseline
- Enable and verify `foreign_keys=ON` on every connection.
- Enable and verify `trusted_schema=OFF` where supported by selected SQLite build/driver.
- Use prepared statements and bounded query parameters.
- Use a bounded connection pool with one coordinated writer and limited readers.
- Set a measured busy timeout; do not allow unbounded lock waits.
- Apply defensive database configuration when exposed by selected driver/build.
- Read back critical PRAGMA values after setting them. SQLite silently ignores unknown PRAGMA names, so issuing a setting is not proof it took effect.
- Treat corruption, schema mismatch and constraint errors as explicit failures; do not silently recreate database.

## 4. Journal and durability baseline
ADR-0020 selects WAL for local concurrent readers with a serialized writer. It permits readers and a writer to proceed concurrently, but still only one writer exists. All processes using a WAL database must be on the same host; WAL is not supported over a network filesystem. Validate the target filesystem's locking/shared-memory behavior.

**Accepted provisional durability default** `synchronous=FULL` for the authoritative database until target benchmarks show an unacceptable cost. In WAL mode, FULL adds a sync after each commit and relies on the storage stack to honor synchronization requests. NORMAL remains consistent but a recently committed transaction may be lost after power loss/system crash. A separate rebuildable derivative store may use weaker durability if it can be recreated and its source metadata is durable. Any relaxation requires measured justification and explicit documentation.

Checkpoint policy, WAL size thresholds, busy timeout and auto-checkpoint behavior are measured tuning values, not hard-coded assumptions. Long-lived readers can prevent checkpoints from completing and allow WAL growth; keep read transactions short and monitor WAL/checkpoint health. Backup uses SQLite-aware online backup/snapshot APIs, not a blind copy of an active database.

## 5. FTS5 profile
Start with FTS5's `unicode61` tokenizer. Its default tokenization recognizes Unicode letters/numbers and removes diacritics from Latin script characters; this is not equivalent to universal language-aware stemming. Do not enable English-only Porter stemming as a universal default. Test Unicode, accented Latin, CJK, mixed technical identifiers, paths and CAD terminology on a representative corpus.

Store source ID, source version, chunk ID, locator and access scope alongside each indexed chunk. Evaluate chunk sizes against PDF page locators, Markdown headings, source boundaries and long documents. Never combine text from different sources into one chunk. Exact phrase, prefix and metadata filters should be supported before semantic search is added.

## 6. Performance workload
Benchmark on target Linux hardware with representative mixed project corpus:
- Cold startup and warm query latency.
- Source registration and metadata lookup.
- Batch ingest/extraction metadata writes.
- FTS indexing and query latency at several corpus sizes.
- Concurrent reader latency while one writer commits.
- WAL growth/checkpoint pause and long-reader impact.
- Crash recovery and online backup/restore.
- Memory and storage footprint.
- Rebuild time for indexes.
- Large project count and large asset count.

Report p50/p95/p99 where useful, not only average throughput. Record hardware, OS/kernel, filesystem, driver/SQLite versions, pragmas, dataset and repeat count.

## 7. Driver selection
See the [Go SQLite driver evaluation](sqlite-driver-evaluation.md). Benchmark mattn/go-sqlite3 and modernc.org/sqlite first on target hardware. No driver is selected until correctness, durability, backup, concurrency and build requirements pass.

## 8. Acceptance
Selected driver supports FTS5 and target distribution; foreign keys and defensive settings are verified; PRAGMA values are read back; writer contention is bounded; long-reader/WAL growth behavior is tested; crash/restore tests pass; FTS rebuild is equivalent; performance meets owner-approved target budgets; no benchmark result is generalized beyond tested hardware.

## 9. December 17 development trials

[ADR-0020](../../decisions/accepted/ADR-0020-sqlite-wal-full-durability.md) covers the concurrency and durability baseline. The following settings are trial inputs only. The two-reader fixture uses a 100 ms busy timeout. It opens a private existing database, runs quick and foreign-key checks and verifies the settings of all three pinned connections. Each reader uses query-only mode. Blocking work must use a cancelable context. A callback must release rows and transactions before returning and must never pass a connection to an agent.

Use `scripts/verify-library-drivers.sh` for three correctness runs with each disposable driver module. The optional `--race` mode enables CGO for both candidates to run Go's race detector. The ordinary modernc run exercises the no-CGO build. Use `--workload` for development timings. The designated hardware run is `scripts/verify-library-drivers.sh --latitude DIRECTORY`, with an existing local directory on the intended installation filesystem. Keep the host idle for timing runs. Both candidate builds need Go 1.26 or later for the combined suite and the native build requires a C compiler. No production driver is linked.

### Representation comparison

The synthetic fixture uses 10,000 deterministic UUIDv7-shaped keys, one project link per key, two primary keys, a foreign key and UTC integer microseconds. It checks 500 indexed lookups per layout. Logical size is SQLite page size times page count. This excludes the WAL, indexes outside the fixture, original assets and derived content.

| Key layout | Logical bytes on Galileo |
| --- | ---: |
| Hyphenated UUID text | 2,011,136 |
| 16-byte BLOB | 1,159,168 |

Both candidate drivers produced the same sizes across three runs each. Binary keys reduced this fixture by 42.4%. Lookup latency ranges overlapped. The owner accepted the binary layout under ADR-0041. Repeat this comparison on the Latitude for performance evidence.
