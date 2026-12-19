# ADR-0037: One Core, Multiple Interfaces

**Status:** Accepted owner direction, 2026-12-17. Foundational principle extending Single Authority, Multiple Interfaces.

## Principle

Switchboard's knowledge, capabilities, authority and working continuity remain independent of any particular graphical interface.

Windowed applications, integrated workspaces, primary desktop environments and authorized programmatic interfaces operate through the same underlying Local Core.

Changing the interface must not fragment knowledge, alter its authority or require rebuilding the user's working environment.

## Delivery implications

Evolve from windowed Linux application to integrated full-screen workspace to primary graphical working environment over Linux. Preserve shared core capabilities, project authority, access policy, knowledge and continuity across interfaces, including authorized headless access. Keep interface structure, theme and assets separate from core behavior. Do not assume a custom compositor, display server or built-in remote access. Exact GUI and desktop integration technology remain open. This is not implementation evidence.
