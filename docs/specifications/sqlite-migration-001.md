# Migration 1 — referenced asset registrations

**Status** Implemented on the M2 task branch. Production startup does not create or convert a database. The Go driver and target storage still require validation.

## Scope

The [embedded DDL](../../internal/sqlitestore/001_library.sql) creates the migration ledger, a typed append-only registration history and two indexes. Each entry records a position, event UUID, asset UUID, project, previous revision sequence, location, content observation and event checksum. Moves and copies carry explicit source evidence. The position is a compare-and-swap counter. It never substitutes for asset identity. Replay rebuilds project associations, locations, copies and revision histories. The checksum detects accidental changes and does not authenticate a malicious writer or detect a removed suffix by itself.

The registration history does not contain original file bytes. The earlier disposable JSON trial database is not an upgrade source. The asset registry does not duplicate Git history.

## Preconditions and transaction

Core must hold exclusive ownership of the database lifecycle. Use a private directory on supported local storage. Explicit creation reserves a new 0600 file exclusively. Existing files, aliases and unexpected SQLite sidecars block creation. Ordinary open requires an existing, initialized file. Neither path may silently replace or repair an original.

Configure and verify the writer before schema setup. Migration 1 requires an empty schema at version zero with no application ID. One immediate transaction installs the DDL, records its SHA-256 and application time, sets user_version to 1 and verifies the complete schema and integrity checks before committing. A second invocation verifies the original migration record unchanged. Once released, preserve the embedded SQL byte for byte. Future changes need a new migration.

## Failure and recovery

On error, roll back the transaction. An interrupted commit can leave the caller uncertain. Stop writers and retain the database and all sidecars together. Never overwrite the original, remove sidecars or rerun initialization over a failed file. Inspect a preserved copy using SQLite recovery and verify the expected version, checksum, schema, integrity and complete registry replay. A committed valid database can reopen. An empty or inconsistent database remains unavailable. Reinitializing at a new location or restoring a verified snapshot requires explicit recovery authorization.

Use a separate private destination for snapshot and restore drills. Verify replay on the restored copy before considering it a recovery source. Filesystem changes outside the database remain separate operations requiring staging evidence and reconciliation.
