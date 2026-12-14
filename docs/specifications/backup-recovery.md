# Backup and recovery specification

**Status:** Recovery is a foundational requirement; exact scope/destination/retention remains project-configured and open.

## Purpose
Recover declared authoritative project material and non-rebuildable records after loss, corruption, mistaken operation or device failure.

## Distinguish backup from Git remote
A Git remote supports version-control collaboration; it is not a complete backup of a mixed project. A backup may need to include non-Git originals, ignored/untracked files, project records, proposals, Research Packages, conversations under retention policy, local configuration and database records that cannot be rebuilt.

## Backup manifest
Record backup ID/time, source project IDs, repositories/commits, asset IDs/locations/revision coverage, project record versions, non-rebuildable knowledge records, database snapshot method, excluded items/reasons, integrity checks, destination and retention policy. Do not include secrets in manifests.

## Consistency
- Use SQLite-supported online backup/snapshot procedures for live databases; do not assume copying an active database file is safe.
- Capture project records and asset snapshots at a consistent point or record their versions.
- For Git, preserve repository data/remotes as configured; separately capture untracked/non-Git content where required.
- Verify checksums and manifest contents.
- Encrypt backups when they contain private project material; manage keys outside agent environments.

## Restore workflow
1. Select backup and target.
2. Validate manifest and integrity.
3. Preview affected projects/locations.
4. Restore into a separate recovery area first.
5. Verify repositories, records, assets and database.
6. Compare authority/version and detect conflicts.
7. Obtain approval before replacing any live authoritative material.
8. Record restore event and outcome.

## Acceptance
Restore drill recovers a mixed project; no restore silently overwrites current originals; partial/corrupt backup is detected; proposals/research packages covered by policy are recovered; restore evidence is retained.
