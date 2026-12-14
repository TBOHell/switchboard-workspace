# M0 backup bundle format

**Status:** M0 implementation baseline; version 1 is an internal record-backup format, not a general project-asset backup product.

## Purpose and boundary
The M0 backup package snapshots an explicit allowlist of small Switchboard record files. It does not recursively discover files, copy arbitrary project assets, back up Git repositories, or select a cloud destination. Callers must explicitly provide each source path and its archive-relative path.

Original drawings, CAD files, media, repositories and other user assets are out of scope for this initial format. The backup system must not infer that a Git remote is a complete backup.

## Container
- gzip-compressed TAR stream.
- First TAR entry is `manifest.json`.
- Remaining entries are regular files only.
- Archive paths are relative, canonical, slash-separated paths.
- Absolute paths, parent traversal, backslashes, duplicate paths, links and special TAR entries are rejected.
- Version 1 limits: 16 MiB per file, 64 MiB total payload, 1 MiB manifest.

## Manifest
The version 1 manifest contains:
- `version`: integer format version.
- `created_at`: UTC timestamp.
- `files`: ordered entries containing `path`, `size` and lowercase SHA-256 digest.

The digest verifies content integrity; it is not asset identity or provenance.

## Create behavior
- Inputs are an explicit list; every source must be a regular non-symlink file.
- Linux `O_NOFOLLOW` is used when opening sources to reduce symlink substitution risk.
- Destination is create-only; existing paths are rejected.
- Destination parent must be a real directory owned by the current user and not group/world-writable. Bundle is written with mode 0600, synced, closed and followed by a parent-directory sync.
- Failed creation removes the incomplete destination when possible.

## Restore behavior
- Manifest must be first and supported.
- Every payload entry must match the manifest path, size and SHA-256.
- Missing, duplicate, unexpected, non-regular or unsafe entries fail the restore.
- Recovery parent must be a real directory owned by the current user and not group/world-writable. Payload is written into a private staging directory beneath it.
- Files and the staging directory tree are synced before the staging directory is renamed to a new recovery destination.
- An existing destination is never merged with or overwritten.
- A failed validation leaves no recovery destination; the private staging directory is removed.

## Security and operational limits
- This format is not encrypted. Backup storage must be access-controlled by the operating system and selected by the owner.
- The current implementation is Linux-first.
- This does not yet implement backup scheduling, retention, incremental snapshots, large-file chunking, remote destinations, database online backup, restore preview UI or a full recovery drill.
- SQLite live database files must use an appropriate SQLite online backup/snapshot procedure when database backup is implemented; do not add an actively changing database file to this generic record snapshot.
- Restore is always to a separate recovery area. Replacing authoritative files remains a separate, explicit, reviewed operation.
