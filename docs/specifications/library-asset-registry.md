# Library and Asset Registry specification

**Status:** Adopted direction; persistence schema remains open.


## Managed asset environment (ADR-0031)

Managed storage is the everyday non-Git intake target. Transfer from mounted drives/folders through explicit import/migration: verify bytes, register identity/revision and scope, preserve recovery, remove original copies only after safe explicit authorization. Retain Referenced mode and ordinary filesystem fallback; Git never acquires competing authority. Separate paths, asset IDs, tags, persistent concepts, relations and overlapping user-defined views. Register immediately; progressive enrichment follows.

## Purpose
Catalog non-Git assets and provide stable logical identity, revision metadata, location history, tags and project associations. Git-managed files can be catalogued by reference, but Git remains revision authority for tracked content.

## Entities
- **Asset:** logical work item with stable generated ID.
- **Revision:** saved state or Git-referenced source version.
- **Location:** current or historical file/object location.
- **Project association:** relationship between project and canonical asset ID.
- **Derivative:** preview, thumbnail, extracted text or other output tied to a source revision.

Asset identity is never derived from path, filename, timestamp or content hash. A hash is matching evidence, not identity.

## Canonical identity
Asset Registry owns one canonical asset record. Multiple projects reference the same ID; they do not create duplicate identities.

## Matching rules
- Same stable path, changed content: same asset, new revision.
- Unknown path matching latest revision of missing asset: possible move; confirm per policy.
- Unknown path matching an asset that still exists: new copied asset linked to source revision.
- Hash matching an older revision: revert at known location or copy elsewhere.
- Unknown file while prior asset is missing: candidate association requiring confirmation; never auto-merge identity.
- Two identical files discovered independently: two assets unless identity established separately.
- Symlink: additional location/reference to target, not a second asset.
- Multiple plausible matches: ask; never guess.
- Disappearance: mark missing; do not infer deletion.
- Empty/tiny files: avoid uninformative hash matching.
- Sandbox work folders (`~/Switchboard/work`): never scanned or catalogued; they hold per-session scratch and overlay changes, not assets. Session results reach originals only through the apply path, as new revisions of the existing asset (owner, 2026-12-15; see ADR-0028).

## Management modes
- Referenced: track existing path.
- Managed: store original under approved Switchboard storage.
- Live: monitor stable saves and register revisions. Live layers on Referenced or Managed.
- While a sandbox session's overlay sits on an original, that original must not change: Live monitoring pauses for it, or the session is refused (ADR-0028).

## Revisions
Record asset ID, sequence/identifier, fingerprint where applicable, size, timestamp, source location and processing status. Large-binary snapshot retention is configurable and remains open. Git-native content references repository/path/commit; Registry does not duplicate Git history.

## Safety
Never silently relocate, overwrite or delete originals. xattrs/tags are hints only. Stable-save detection must avoid half-written files. Deleting project association checks all other associations and requires approval where source deletion is involved.

## Acceptance
One asset is shared across projects with one ID; moves/copies/replacements/reversions/missing/ambiguous cases follow rules; rebuild reproduces equivalent identity/association results; project association deletion does not delete shared asset.
