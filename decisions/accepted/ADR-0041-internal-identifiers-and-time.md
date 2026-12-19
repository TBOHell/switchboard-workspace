# ADR-0041 — UUIDv7 binary keys and UTC microseconds

**Status** Accepted by the owner on 2026-12-17.

## Decision

Use UUIDv7 for new internal entity and event identities. Store UUIDs as 16-byte SQLite BLOBs in UUID byte order. Use readable text at interface and export boundaries. Preserve existing project identifiers, externally assigned identifiers and the manifest's 32-digit lowercase hexadecimal asset encoding. Never regenerate an identity during replay or derive one from a path or content.

Use signed SQLite INTEGER values for UTC Unix microseconds for recorded instants. Preserve source date precision and exact file change metadata separately. A date-only source cannot establish an instant. Use explicit per-asset revision sequences and ledger positions for ordering, including simultaneous observations and clock changes.

## Evidence and consequences

The [development comparison](../../docs/specifications/sqlite-implementation-profile.md) measured 42.4% fewer logical bytes in a key-heavy synthetic fixture using BLOBs. That result applies to the fixture. Repeat the workload on the Latitude 7420. The UUID timestamp can reveal approximate creation time. IDs convey no authorization and should never be used as credentials.

This decision authorizes the representation for migration 1. Selecting a production driver, converting existing storage and enabling it in Core remain separate steps.
