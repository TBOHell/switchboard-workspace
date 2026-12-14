# Component boundaries and responsibilities

| Component | Owns | Does not own |
|---|---|---|
| Projects and Authority | Project identity, instructions, context, authority declarations | Original content of every referenced file |
| Repository Manager | Git remotes, branches, worktrees, fetch and authorized Git operations | Non-Git asset revision history |
| Library/Asset Registry | Canonical asset ID, locations, revision metadata, project associations | Git commit history or knowledge conclusions |
| Workshop | Native-app sessions, stable-save detection and editing coordination | Replacing specialist apps or silently altering content |
| Knowledge Engine | Catalog, extraction, classification, indexes, references, provenance | Ownership of originals or unilateral project decisions |
| Agent Operations | Roles, tasks, instructions, context, lifecycle, adapters, handoffs, publication | OS isolation enforcement itself |
| Sandbox Manager | Execution isolation, path/network/resource grants, cleanup, enforcement evidence | Choosing goals or accepting agent output |
| Tool Chest | Tool catalog, contracts, install/configuration lifecycle, capability declarations | Automatic permission grants |
| Network Gateway | Approved network routes, credential mediation, activity records | Local Core operation |
| Staging and Review | Pending outputs, validation, approval and acceptance | Unilateral approval of its own content |

## Boundary rules
- Components expose narrow, versioned interfaces.
- No agent or tool reaches into another component's private store.
- Agents use Knowledge API, not SQLite files or sockets directly.
- Tool installation does not authorize access.
- Repository Manager handles Git; Library handles non-Git assets.
- Knowledge derivatives identify source revision/commit.
- Agent Operations resolves authority; Sandbox Manager enforces it where proven.
- Gateway is not a dependency for local work.
- Staging/Review separates agent output from accepted authority.

## Initial decomposition
Begin with modular Go packages and shared Local Core interfaces. CLI, UI, adapters and tools call core services; they do not duplicate business logic. Do not split into microservices without measured need.
