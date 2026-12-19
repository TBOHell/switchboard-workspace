# Deployment and presentation profiles

**Status:** Adopted product direction.

All profiles share the same Local Core, data contracts, authority model, permissions and agent lifecycle.


## One Core, multiple interfaces (ADR-0037)

Deliver minimal windowed Application with first useful knowledge cycle, dependable V1 on laptop, then full-screen Workspace and eventually primary graphical working environment over Linux (Arch/Ubuntu candidates). No custom compositor/display server assumption. Authorized Headless remains local. Knowledge, capability, authority and context persist across interfaces; structure, theme and visual assets never change Core behavior.

## Application
Primary profile: normal windowed Linux desktop application. Presents Projects, Repository Manager status, Library, Workshop, Knowledge Engine, review queue, agent sessions and settings. UI calls core interfaces and does not duplicate business rules.

## Workspace
Full-screen project-oriented environment over the same core services. Navigation and presentation can differ, but authority and permissions do not.

## Headless
Local services without GUI. Useful for local automation or a machine hosting local core functions. It does not automatically open a network listener, expose remote control, or implement remote work. Local IPC and explicitly configured local access only.

## Cross-profile requirements
- Same core operations and authorization rules.
- No separate data authority per profile.
- Presentation behavior such as window layout/drag-and-drop need not have CLI equivalents.
- Offline and recovery tests apply to all relevant profiles.
