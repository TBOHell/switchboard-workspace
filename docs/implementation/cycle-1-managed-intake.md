# First managed import — managed storage

The [Library](../specifications/library-asset-registry.md) calls for explicit managed transfer and ordinary filesystem recovery. The following choices are proposed for the first text-only slice. [ADR-0043](../../decisions/accepted/ADR-0043-managed-library-storage.md) accepts the ordinary-file storage approach. Transaction details remain under evaluation.

## Owner experience

Choose a dedicated local Library folder outside the application home, experimental work, Git repositories and existing project roots. Keep documents as regular files. The first import accepts one bounded UTF-8 plain text or Markdown file. Show the source, destination, project, size and any authorized duplicate matches before copying. Keep the source untouched. A separate read consent under ADR-0042 controls retrieval.

If an authorized asset has matching bytes, offer to inspect it, cancel, or confirm a distinct copy. A matching hash never joins projects, transfers rights or replaces the existing asset. Suppress all hints about inaccessible copies. Repeating the same confirmed request should return its original result.

## Proposed recovery contract

1. Bind an operation ID to the exact project, source evidence, destination and confirmation. Revalidate source and destination authority before writing. Reserve a new asset ID. Use a per-asset directory with the original safe basename. Reject aliases, overlapping roots, special files and existing destinations.
2. Journal intent. Copy into private staging on the same filesystem with exclusive creation. Verify length, SHA-256 and unchanged source evidence. Sync file and directory. Recheck permissions and use a publication operation that cannot replace an existing file.
3. Register the verified copy with its identity and provenance. Mark complete only after the durable record and final file agree. Build derivatives separately. Failed indexing must leave the verified document available for independent recovery.
4. After interruption, reconcile journal, file and catalog in a read-only review. Withhold incomplete entries from normal search. Present conflicts for explicit resolution. Never delete an original, silently finish a partial copy or replace a conflicting file.

Exact manifest extension, permission operations, journal representation and migration remain separate review items. Backup cadence, encryption and retention remain under ADR-0022 review. Before live use, test disk exhaustion, source replacement, authorization loss, cancellation, collisions, reboot between each step and restore into an empty independent home.

## December 18 implementation trial

The disposable controller uses a private ordinary directory with one UUID-named folder per asset. A private journal records the operation digest, intent and receipt. A completed request must agree with registry and file evidence to replay. Read-only review can distinguish verified, staged, published without registration and registered without receipt. Ambiguous evidence stays blocked. The trial uses synthetic authority and no production daemon endpoint.

## One-time owner import permission

For an explicitly selected file, permit Core to read that file only to build the preview. After the owner confirms, allow one operation to re-read the pinned source, create and verify a new staged and final copy at the shown destination, and register that new asset in the chosen project. Bind approval to the project, source version, digest, destination, reserved identity and duplicate choice. A changed preview requires new confirmation. No source mutation, existing-file replacement, broad folder access, agent access, retained read grant or indexing rights follow. Keep ADR-0042 separate for subsequent retrieval. The owner accepted this permission under [ADR-0044](../../decisions/accepted/ADR-0044-one-time-managed-import.md).
