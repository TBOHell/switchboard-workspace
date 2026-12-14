# System architecture overview

**Status:** Adopted logical architecture. This does not mandate microservices.

## Logical architecture
```mermaid
flowchart TB
 H[Human interfaces: Application / Workspace / CLI] --> API[Shared Core Interfaces]
 LA[Managed agent adapters] --> API
 EA[External Agent Director readers] --> AD[Curated read-only projection]
 AD --> SI[Submission intake]
 SI --> API
 subgraph LC[Local Core]
  API --> PJ[Projects and Authority]
  API --> RM[Repository Manager]
  API --> LIB[Library and Asset Registry]
  API --> WS[Workshop]
  API --> KE[Knowledge Engine]
  API --> AO[Agent Operations]
  API --> SM[Sandbox Manager]
  API --> TC[Tool Chest]
  API --> SR[Staging and Review]
  AO --> SM
  AO --> RM
  AO --> KE
  AO --> TC
  WS --> LIB
  KE --> LIB
  KE --> DB[(SQLite / derived indexes)]
  SR --> RM
  SR --> LIB
  SR --> KE
  AO --> AD
 end
 RM -. authorized remote operations .-> GW[Network Gateway]
 SM -. approved egress .-> GW
 GW --> EXT[Approved external destinations]
```

## Local Core
- **Projects and Authority:** project definitions, instructions, context and source-of-authority declarations.
- **Repository Manager:** Git repositories, remotes, refs, branches/worktrees, fetch and controlled integration.
- **Library/Asset Registry:** canonical asset identity, locations, revision metadata and project associations.
- **Workshop:** native applications, editing sessions, stable-save detection and Live asset coordination.
- **Knowledge Engine:** cataloguing, extraction, classification, indexing, cross-references, recall, archive and provenance.
- **Agent Operations:** roles, instructions, task context, session lifecycle, adapters, handoffs and Agent Director generation.
- **Sandbox Manager:** isolated execution, filesystem/network/resource controls and cleanup.
- **Tool Chest:** native apps, editors, processors, utilities and agent tools.
- **Staging and Review:** validation, comparison, approval and acceptance into authoritative locations.

## Network Gateway
The Gateway is a boundary for approved network-enabled components. It handles policy, destination control, credential mediation, data-flow constraints and activity records. It is not required for local work. If a component cannot be technically constrained, the product discloses that fact rather than claiming enforcement.

## Agent-agnostic model
A role describes work (Researcher, Developer, Designer, Analyst). An adapter connects a provider/runtime (Claude Code, local model, other supported runtime). A session is bounded by project, task, role, adapter, permissions, sandbox and resource limits. No provider is privileged.

## External agents
An Agent Director-only reader is Switchboard-aware, not fully managed. A controlled adapter is required for managed lifecycle and sandbox guarantees.

## Persistence
SQLite is the selected embedded database; FTS5 is the initial full-text search target. Database access is behind the Knowledge API. Original material may remain in Git, declared project records or Library-managed/referenced locations. Derivatives identify their source version. Non-rebuildable proposals and research packages need backup/restore.

## Trust boundaries
Host/sandbox; Local Core/Gateway; managed/external agent; agent/tool; source/derived knowledge; Proposed/Verified/Decided; authority/staging; local repository/remote.

## Initial process shape
Prefer a modular Go application with explicit package boundaries and one Local Core process initially. Split into separate services only when a measured operational need justifies it.
