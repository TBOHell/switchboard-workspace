# Multi-file asset and package snapshot model

**Status:** Proposed M2/M4 contract; application-specific grouping remains configurable.

## 1. Purpose
Some design assets are one file; others are a logical package of mutually dependent files. Examples include CAD assemblies, projects with linked textures/references, video/editing projects, and applications that save a document plus sidecars. Switchboard must not split a package into unrelated assets by default, or merge an entire folder into one asset by assumption.

## 2. Identity model
A logical package is one Asset ID with immutable Asset Revisions. Each revision contains a member manifest:
- Relative member path within the declared package root.
- Member role (primary, dependency, sidecar, preview, metadata or other declared role).
- Required/optional flag.
- Size and content digest for captured members.
- Optional file/application metadata.

A member may also be registered as an independently addressable Asset and linked to the package through a typed relationship. Membership does not transfer ownership or imply that the child file is exclusively owned by the package.

Single-file assets are represented as packages with one required member. Git-backed packages use repository ID, commit ID and relative paths as source authority; they do not duplicate Git history.

## 3. Package boundary
The boundary must come from an explicit source:
1. User-defined package root and membership rules.
2. Tool/application integration declaring a supported package format and tested member discovery.
3. An explicitly approved import operation.

Do not group files by common filename prefix, directory proximity or recent timestamps alone. The package root may contain excluded files; only manifest-listed members belong to the revision.

## 4. Stable snapshot
A package revision is complete only when its declared save boundary is satisfied:
- Wait for application-specific save-completion or quiet-period criteria.
- Discover the candidate member set.
- Check required members exist and remain accessible.
- Capture member metadata and digests into a temporary snapshot manifest.
- Recheck membership and each member's metadata/digest after capture.
- Reject the candidate if a member changed, appeared, disappeared or became inaccessible during capture.
- Commit the manifest and revision atomically to Switchboard metadata only after all checks pass.

If the application cannot expose a consistent package snapshot, record an Incomplete observation with missing/unstable members. Do not register it as a complete revision, enqueue full Understanding or imply recoverability.

## 5. Change behavior
- Any required member change creates a new package revision.
- Optional member changes also create a new revision when the package policy tracks them.
- Removed members are represented as removed in the new manifest; prior revisions remain immutable.
- Missing required members produce an incomplete revision candidate and a warning.
- Independent child assets may also get their own revisions; package revision references exact child revision IDs where registered.
- External dependencies are references, not silently copied. Their authority, identity and freshness are separately tracked.

## 6. Live workflow
Workshop observes the package root. Floor Watch events are hints only. The application profile describes expected member set, temp-file patterns, atomic rename behavior, sidecars, save markers and completion confidence. Revision Registration commits an immutable package manifest. Knowledge Engine Understanding processes only the stable captured package version, never a changing live directory.

## 7. Recovery and history
A captured package revision has a manifest digest and member digests. A failed capture retains diagnostic metadata but does not replace the prior complete revision. Backups declare whether they contain all required members or only manifest references. Restore verification checks required members before marking a package revision present.

## 8. Acceptance
Fixtures cover a single-file asset, directory package, multi-file save, sidecar creation, linked dependency, optional member, missing required member, member mutation during capture, member added during capture, atomic rename, interrupted capture and restore with a missing member. Incomplete observations are never presented as complete revisions.
