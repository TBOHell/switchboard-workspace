# SQLite implementation profile — proposed baseline

**Status:** Technical recommendation for benchmark/review. SQLite is accepted; none of the tuning values below are yet verified on target hardware.

## 1. Storage model
- One application-managed database per Switchboard home initially.
- Database stored on local filesystem, not on a network share or removable volume by default.
- Originals and large binary assets remain in declared project/Library locations.
- SQLite stores structured metadata and durable lifecycle records; large derived payloads live in a managed content area referenced by digest.
- FTS5 is the baseline full-text index; embeddings are optional derived indexes.

## 2. IDs and timestamps
**Proposed:** UUIDv7 text IDs for durable entities and event IDs. They are opaque, globally unique enough for local/offline creation and roughly time-sortable. Do not parse business meaning from them. If storage/index benchmarks show a material penalty, compare 16-byte BLOB UUID representation before finalizing.

**Proposed:** UTC Unix microseconds as SQLite INTEGER for event/time ordering. Convert to RFC 3339 UTC at API/export boundaries. Do not mix local wall-clock strings and UTC values in persistence. Preserve original source publication dates separately from retrieval/capture timestamps; a date-only source date should not be coerced to a false time.

These are proposals; migration 1 must not be written until ID/time representation is approved.

## 3. Connection and integrity baseline
- Enable and verify `foreign_keys=ON` on every connection.
- Enable and verify `trusted_schema=OFF` where supported by selected SQLite build/driver.
- Use prepared statements and bounded query parameters.
- Use a bounded connection pool with one coordinated writer and limited readers.
- Set a measured busy timeout; do not allow unbounded lock waits.
- Apply defensive database configuration when exposed by selected driver/build.
- Read back critical PRAGMA values after setting them. SQLite silently ignores unknown PRAGMA names, so issuing a setting is not proof it took effect.
- Treat corruption, schema mismatch and constraint errors as explicit failures; do not silently recreate database.

## 4. Journal and durability candidate
WAL is the leading candidate for local concurrent readers with a serialized writer. It permits readers and a writer to proceed concurrently, but still only one writer exists. All processes using a WAL database must be on the same host; WAL is not supported over a network filesystem. Validate the target filesystem's locking/shared-memory behavior.

**Proposed durability default:** `synchronous=FULL` for the authoritative database until target benchmarks show an unacceptable cost. In WAL mode, FULL adds a sync after each commit and provides ACID durability across power loss. NORMAL remains consistent but a recently committed transaction may be lost after power loss/system crash. A separate rebuildable derivative store may use weaker durability if it can be recreated and its source metadata is durable. Any relaxation requires measured justification and explicit documentation.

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
