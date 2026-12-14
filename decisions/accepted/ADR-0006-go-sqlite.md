# ADR-0006: Go core and SQLite persistence

**Status:** Accepted

**Decision:** Go is selected for core implementation. SQLite is selected as embedded database technology, with FTS5 as initial full-text search target.

**Open evidence:** Go driver is not finalized. Benchmark maintained candidates on target hardware. Validate WAL, coordinated single-writer design, concurrent readers, crash recovery, backups/restoration, migrations and query performance.

**Consequence:** Database access is behind Knowledge API; agents and tools do not access SQLite directly.
