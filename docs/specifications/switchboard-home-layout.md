# Switchboard home layout

**Status:** Proposed logical layout; exact filesystem paths and portability rules remain open.


## Managed storage and recovery

Normal intellectual views replace physical-folder navigation; preserve ordinary filesystem access for native applications and independent repair, explicit managed transfer, stable ID/path mapping. Layout/schema open. Keep working and experimental homes/data separate; restore independently of Switchboard.

## Purpose
Define what belongs to Switchboard's own home and what remains in project-controlled locations.

## Logical areas
- **config/** — user/system settings and non-secret policy references.
- **database/** — SQLite database and SQLite-managed sidecars.
- **projects/** — one registry entry per logical project, including its machine-readable manifest and pointers to authoritative project records/repositories/assets.
- **indexes/** — rebuildable FTS/embedding/search artifacts.
- **derived/** — previews, thumbnails, extracted text and other versioned derivatives.
- **registry/** — installed tool/adapter metadata and integration manifests.
- **sessions/** — session metadata, checkpoints and recoverable runtime state.
- **staging/** — immutable pending submissions and apply journals.
- **audit/** — activity events and archived audit segments.
- **backups/** — only when user explicitly configures this home as a backup destination.
- **logs/** — operational logs with redaction/retention policy.

Do not store originals here unless the user chooses Managed Library storage. Do not store credentials in ordinary config, logs, prompts or session folders.

## Project data
Projects remain at declared locations. Git clones, design folders and existing assets are referenced or explicitly managed. The home registry declares authority and links; it does not imply relocation. A logical project can span several repositories and non-Git roots without creating competing manifest authorities inside each repository.

## Portability
A home relocation operation must stop Core, verify database closure, capture a manifest/checksums, move/copy configured areas, reopen and validate, then update location references. A copied home is not automatically a second writable authority; duplicate-home detection and restore/clone semantics require specification.

## Permissions
Home and sensitive subdirectories are user-owned and restrictive. Sandbox access is per-session bind/mount grant, never inherited wholesale from the host home. The database and audit data are not exposed directly to adapters/tools.

## Acceptance
Home layout can be relocated/restored without moving referenced project originals; sandbox receives only granted subpaths; secrets are absent from config/logs; duplicate home is detected and handled safely.
