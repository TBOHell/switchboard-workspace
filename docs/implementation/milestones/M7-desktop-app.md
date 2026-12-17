# M7 — Desktop app and profiles

**Depends on:** M1-M6  
**Goal:** deliver Application and Workspace profiles and Headless presentation of the same core.

## Scope
- Select GUI toolkit after interaction/platform evaluation.
- Application profile: projects, Local AI Librarian, source-backed recall, Library, project knowledge, freshness/conflict views, review queue, Workshop, Repository Manager status, agent sessions, settings and observable status dimensions.
- Workspace profile: same capabilities in a full-screen project-oriented environment.
- Headless profile: local core services only; no implicit network listener.
- Shared Core interfaces; presentation-only behavior such as layout/navigation/drag-drop need not be duplicated in CLI.
- Show authority, freshness, knowledge state, session state, permission, enforcement, submission and backup status as separate dimensions.
- Accessibility, keyboard navigation and understandable approval/diff flows.

## Acceptance
- Core operations equivalent across CLI and GUI.
- Application/Workspace share permissions and authority.
- Headless opens no unintended network listener.
- All profiles pass offline/recovery checks.
- Task-based tests show the Librarian and core knowledge workflows are understandable, status/approval flows are not conflated, and ordinary project work does not feel like database or server administration.
