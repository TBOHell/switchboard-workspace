# Go SQLite driver evaluation

**Status:** Evidence-informed shortlist; no driver selected. SQLite itself is accepted.

## 1. Decision criteria
For Switchboard, the driver must support the chosen SQLite version and FTS5; work with Go's `database/sql` or a clearly justified lower-level API; provide reliable cancellation/error propagation; support online backup or expose the underlying API needed; build reproducibly for target Linux; behave correctly under the one-writer/bounded-reader model; and have an acceptable maintenance/security history.

Do not choose from a single microbenchmark. The target hardware, filesystem, build pipeline and exact workload decide.

## 2. Candidates

| Driver | Execution model | Strengths | Costs/risks | Initial assessment |
|---|---|---|---|---|
| `mattn/go-sqlite3` | CGO binding to native SQLite | Mature ecosystem; native SQLite performance; FTS5 can be enabled with `sqlite_fts5` build tag | Requires CGO/C compiler in build pipeline; cross-compilation and packaging need deliberate setup | **Primary performance candidate** |
| `modernc.org/sqlite` | CGo-free transpiled SQLite | No C toolchain; broad Go target support; FTS5 capability must be verified in built artifact; Linux OFD-lock option | CPU-bound work can be slower than native C; Linux OFD locking is opt-in and process-wide; locking behavior needs careful testing | **Primary portability candidate** |
| `ncruces/go-sqlite3` | SQLite compiled to WASM and executed through wazero | CGo-free; broad portability; active development | WASM runtime/dispatch and memory overhead; FTS5 is a separate extension module in recent releases; extra runtime complexity | **Secondary fallback candidate** |

A separate package, `gosqlite.org`, presents a higher-level stack built around modernc and adds FTS/vector features. It is not in the first benchmark set because it adds abstraction and scope before Switchboard needs those features. Revisit only if it provides a concrete capability the base drivers do not.

## 3. Evidence and limits
- The modernc package documentation describes a CGo-free port, reports CPU-bound work slower than native C, and documents optional Linux Open File Description (OFD) locking. OFD locking is off by default, process-wide, must be enabled before opening the first database connection, and covers database-file locks; WAL shared-memory coordination remains POSIX.
- The mattn package documentation exposes FTS5 through the `sqlite_fts5` build tag.
- A third-party Go benchmark on Debian 12.13 / Intel i7-1165G7 / 32 GB RAM, using a 1M-row FTS dataset, reported warm FTS query times of 5.3 ms for mattn, 9.6 ms for modernc and 11.7 ms for ncruces. The author reports only two runs and explicitly notes the methodology is not highly scientific. Treat this as a hypothesis for the local benchmark, not a performance guarantee.
- SQLite's own documentation states WAL allows readers and a writer to proceed concurrently but still permits only one writer. WAL requires processes to be on the same host and does not work over a network filesystem.

## 4. Recommendation
Benchmark **mattn and modernc first** on the target Linux laptop. Start with mattn as the likely performance winner if the build pipeline can reliably provide CGO. Keep modernc as the portability/no-CGO alternative and test Linux OFD locking if any other process could open/close the database file. Do not add ncruces unless the first two fail a real deployment requirement.

The Local Core should own the database in one process and expose it through IPC/API; no CLI, agent or plugin opens the SQLite file directly. This sharply reduces cross-process lock complexity regardless of driver.

## 5. Benchmark protocol
Use the same Go version, schema, SQLite feature set, PRAGMAs, corpus, SQL statements and target machine for each candidate. Record exact module version and SQLite runtime version.

Measure:
- FTS5 availability and tokenizer behavior.
- Cold/warm metadata lookup and FTS query latency (p50/p95/p99).
- Source registration and batch ingestion throughput.
- One writer with bounded concurrent readers.
- Cancellation, lock contention and busy-timeout behavior.
- WAL growth/checkpoint pauses and long-reader impact.
- Online backup, restore, integrity check and crash recovery.
- Binary size, build time, CGO/toolchain burden and memory.
- CPU load during indexing and recall.

Run repeated trials, separate cold/warm caches, and include a representative mixed corpus. A driver passes only if it passes the full durability/concurrency suite; speed cannot compensate for correctness failure.

## 6. Provisional decision gate
Choose the fastest candidate that passes all correctness, durability, backup, concurrency and target-build requirements. Record benchmark evidence and exact environment in a new ADR before locking the dependency. Do not finalize the driver in Phase A based solely on this document.

## Sources
- SQLite WAL: https://www.sqlite.org/wal.html
- SQLite synchronous pragma: https://www.sqlite.org/pragma.html
- SQLite online backup: https://www.sqlite.org/backup.html
- SQLite FTS5: https://www.sqlite.org/fts5.html
- mattn/go-sqlite3 FTS5 build tags: https://pkg.go.dev/github.com/mattn/go-sqlite3
- modernc.org/sqlite platform, performance and OFD-lock documentation: https://pkg.go.dev/modernc.org/sqlite
- ncruces/go-sqlite3 releases and extension changes: https://github.com/ncruces/go-sqlite3/releases
- Third-party Go driver benchmark (indicative only): https://github.com/cvilsmeier/go-sqlite-bench
