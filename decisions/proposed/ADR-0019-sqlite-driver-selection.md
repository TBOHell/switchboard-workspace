# ADR-0019: Select Go SQLite driver after target benchmark

**Status:** Proposed — evidence gate, no driver selected  
**Related:** ADR-0006; SQLite storage/profile/driver evaluation.

## Context
SQLite is accepted and FTS5 is the initial full-text search target. Go driver choice affects performance, build complexity, portability, lock behavior and backup APIs.

## Proposal
Benchmark `mattn/go-sqlite3` and `modernc.org/sqlite` first on target Linux hardware. Treat mattn as native-C performance candidate and modernc as CGo-free portability candidate. Keep ncruces as secondary fallback only if first two do not satisfy a deployment requirement. Do not add a higher-level wrapper without a demonstrated need.

## Required gate
Run the same representative corpus and transaction workload with exact versions and settings. Test FTS5, foreign keys, WAL, FULL durability, concurrent readers/serialized writer, cancellation, busy handling, checkpoint behavior, crash recovery, online backup/restore, binary size, build pipeline and memory/CPU. Any correctness/durability failure disqualifies a candidate regardless of speed.

## Consequences
No driver dependency is locked before benchmark evidence. Build pipeline must support the selected model. A new accepted ADR records final choice and measured environment.

## Decision request
Approve the benchmark shortlist and defer final selection until G1/M3 target testing.
