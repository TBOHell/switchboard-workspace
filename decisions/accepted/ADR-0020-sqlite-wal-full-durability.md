# ADR-0020: Use WAL and FULL durability for authoritative SQLite data

**Status:** Accepted by the owner on 2026-12-17 as the provisional baseline, subject to Latitude 7420 storage tests.
**Related:** ADR-0006; SQLite storage and implementation profile.

## Context
Switchboard needs concurrent read access for UI/agents while preserving reliable writes to project/knowledge state. SQLite WAL permits readers alongside one writer, but it does not support network filesystems and checkpoint progress can be delayed by long readers.

## Decision
Use WAL on a supported local filesystem, one coordinated writer queue and bounded concurrent readers. Use `synchronous=FULL` for authoritative records initially. Keep read transactions short, monitor WAL growth/checkpoint state and use SQLite-aware online backup. Read back PRAGMA values after configuration.

## Alternatives
- DELETE journal: simpler compatibility but may block readers during writes.
- WAL + NORMAL: higher throughput in some workloads, but a recent commit may be lost on power loss/system crash.
- Multiple writers: not supported by SQLite; serialize through Local Core.

## Consequences
Stronger durability may cost write throughput. The target filesystem and driver must pass tests. No WAL database on network shares.

## Remaining gates
Verify the actual filesystem, locking, recovery, backup and restore behavior on the Latitude 7420. This decision does not select a driver, authorize migration 1, set performance thresholds or relax durability for derived data.
