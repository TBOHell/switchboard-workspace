# Workshop and Live Files specification

**Status:** Adopted direction.

## Purpose
Workshop coordinates active work in native applications and tracks stable saved changes. It integrates specialist applications; it does not replace them.

## Integration levels
- **Launch:** start native app with file/URI.
- **Connected:** exchange supported commands/events/session state.
- **Embedded:** present editor/viewer inside Switchboard.

Declare only tested integration behavior.

## Responsibilities
Open project assets, launch approved apps, track editing sessions, warn about conflicting editors when detectable, monitor Live locations, detect stable saves, coordinate queues, stage agent-produced assets and expose errors.

For package boundaries and multi-file consistency, follow the [multi-file asset model](multi-file-asset-model.md).

## Live workflow
1. User opens Live asset from Switchboard.
2. Workshop launches native application.
3. User edits and saves original.
4. Floor Watch detects file activity.
5. Stability logic waits for write/rename completion and measured quiet period.
6. Asset Registry records revision.
7. **Revision Registration** updates asset/project state.
8. Knowledge Engine **Understanding** refreshes previews, metadata, extracted content and indexes in background.
9. UI exposes state/errors.

Revision Registration is local asset bookkeeping, not Git/network synchronization. Neither queue pushes to remotes.

## Stability and conflict behavior
- Initial quiet period is a starting measurement, not universal.
- Test application-specific save, atomic rename, temp files, autosave and multi-file project formats.
- If stability cannot be determined, defer processing and report uncertainty.
- Never process partial files as stable.
- Define project-level snapshot boundary for multi-file designs.
- If two editors hold one file, warn and apply project conflict policy.

## Acceptance
Rapid-save drills produce correct revisions, no partial file is processed, wake/resume triggers reconciliation, queues remain separate, and source files are untouched by monitoring/understanding.
