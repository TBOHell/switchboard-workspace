# ADR-0015: Single Authority, Multiple Interfaces

**Status:** Accepted

## Decision
Within a Switchboard home, there is one authoritative Local Core and one authoritative Knowledge Store for the records they own. Application, Workspace, CLI, agent adapters and tools are interfaces to that same core; they do not create competing authorities or independent business rules.

Project originals are not forced into one physical folder. Each project declares authority per information type: Git repository for Git-tracked source, declared project records for instructions/decisions, Asset Library locations for non-Git assets, and Knowledge Engine for derived understanding/provenance.

## Consequences
- UI/CLI/agent views share the same core operations, permissions and state.
- Separate homes are separate authorities; they do not silently merge.
- Git clones/remotes and backups are explicit version-control/recovery mechanisms, not accidental competing Switchboard homes.
- Knowledge Engine references and understands originals; it does not replace them.
- A generated projection is never a new authority.
