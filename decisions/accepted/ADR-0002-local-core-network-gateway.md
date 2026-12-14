# ADR-0002: Local Core and Network Gateway separation

**Status:** Accepted

**Decision:** Switchboard has a Local Core that operates independently of a separate Network Gateway. The Gateway controls explicitly approved network-enabled components and is never a dependency of local functionality.

**Consequence:** Network loss may stop external research, remote Git operations, cloud agents and updates, but must not disable local project work, local agents, Library or Knowledge Engine.
