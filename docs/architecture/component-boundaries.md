# Component boundaries and responsibilities

| Component | Owns | Does not own |
|---|---|---|
| Projects and Authority | Project identity, instructions, context, authority declarations | Original content of every referenced file |
| Repository Manager | Git remotes, branches, worktrees, fetch and authorized Git operations | Non-Git asset revision history |
| Library/Asset Registry | Canonical asset ID, locations, revision metadata, project associations | Git commit history or knowledge conclusions |
| Workshop | Native-app sessions, stable-save detection and editing coordination | Replacing specialist apps or silently altering content |
| Knowledge Engine | Source catalog, processor scheduling, extraction runs, classification, indexes, references, provenance and recall | Ownership of originals, executable tool installation or unilateral project decisions |
| Agent Operations | Roles, tasks, instructions, context, lifecycle, adapters, handoffs and Agent Director generation | OS isolation enforcement itself |
| Sandbox Manager | Execution isolation, path/network/resource grants, cleanup, enforcement evidence | Choosing goals or accepting agent output |
| Tool Chest | Native apps, executable processor packages, tool contracts, installation/configuration lifecycle and capability declarations | Automatic permission grants or Knowledge Engine provenance/indexing |
| Network Gateway | Approved network routes, credential mediation, activity records | Local Core operation |
| Staging and Review | Pending outputs, validation, approval and acceptance | Unilateral approval of its own content |


## Unified knowledge foundations

Registry owns durable asset/source identity; Engine/Store owns persistent concepts, tags-linked association, relationship, evidence and context structures; Librarian enriches/maintains via authorized API and replaceable local inference. Engine performs deterministic traversal and reuse. Share existing Core authority, security, context and recovery. No per-model, per-agent or GUI authority.

## Boundary rules
- Components expose narrow, versioned interfaces.
- No agent or tool reaches into another component's private store.
- Agents use Knowledge API, not SQLite files or sockets directly.
- Tool installation does not authorize access.
- Repository Manager handles Git; Library handles non-Git assets.
- Knowledge derivatives identify source revision/commit.
- Knowledge Engine owns processor semantics/provenance; Tool Chest supplies executable packages; Sandbox Manager enforces execution.
- Agent Operations resolves authority; Sandbox Manager enforces it where proven.
- Gateway is not a dependency for local work.
- Staging/Review separates agent output from accepted authority.

## Initial decomposition
Begin with modular Go packages and shared Local Core interfaces. CLI, UI, adapters and tools call core services; they do not duplicate business logic. Do not split into microservices without measured need.
