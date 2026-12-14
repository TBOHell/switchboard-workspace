# ADR-0007: Agent-agnostic core

**Status:** Accepted

**Decision:** Switchboard defines a provider-independent operating contract. Roles (Researcher, Developer, Designer, Analyst) are separate from adapters (Claude Code, local runtimes, other providers). No provider is privileged.

**Consequence:** Different adapters receive equivalent policy, authority, sandbox and handoff requirements. Claude Code is one adapter/example, not the architecture.
