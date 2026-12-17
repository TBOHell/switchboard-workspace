# System architecture overview

**Status:** Adopted logical architecture. This does not mandate microservices.  
**Product priority:** The Knowledge Engine/Store and Local AI Librarian are the product core under [ADR-0030](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md).


## Integrated architecture standard

[Foundational principles](../vision/foundational-principles.md) and ADR-0030–0040 govern this architecture. The Local Core shares stable asset/concept identities, source-version records, authority, permissions, provenance, relationships and contextual memory across all components. Separate managed physical storage from intellectual organization; Library/Asset Registry owns asset identity and source location, user views and tags link to the persistent Engine/Store concept and evidence structure. The Librarian builds and maintains that scaffolding via a replaceable local-inference contract, while the Engine traverses and reuses it conventionally and discovers connections with selective local inference. Both maintenance and exploration are required. Full operation requires a compatible local model, but existing authorized knowledge/search/recovery remain accessible in visibly degraded mode. UI and authorized automation use the same Core; progressively disclose detail, not hidden authority. Reuse existing verified Core/project/context/security infrastructure, not parallel stores.

## Logical architecture

```mermaid
flowchart TB
 H[Human interfaces: Application / Workspace / CLI] --> API[Shared Core Interfaces]
 LA[Managed local adapters and local connectors] --> SB[Session-scoped broker]
 SB --> API
 EA[External Agent Director readers] --> AD[Curated read-only projection]
 AD --> SI[Submission intake]
 SI --> API
 subgraph LC[Local Core]
  API --> KAPI[Knowledge API]
  API --> LBR[Local AI Librarian: replaceable local model]
  LBR --> KAPI
  KAPI --> KE[Knowledge Engine]
  API --> PJ[Projects and Authority]
  API --> RM[Repository Manager]
  API --> LIB[Library and Asset Registry]
  API --> WS[Workshop]
  API --> AO[Agent Operations]
  API --> SM[Sandbox Manager]
  API --> TC[Tool Chest]
  API --> SR[Staging and Review]
  KE --> KS[Knowledge Store]
  KE --> DB[(SQLite / derived indexes)]
  AO --> SM
  AO --> RM
  AO --> KAPI
  AO --> TC
  WS --> LIB
  KE --> LIB
  SR --> RM
  SR --> LIB
  SR --> KE
  AO --> AD
 end
 RM -. authorized remote operations .-> GW[Network Gateway]
 AD -. approved remote publication .-> GW
 SI -. approved remote submission .-> GW
 SB -. approved remote inference/data egress .-> GW
 SM -. approved tool egress .-> GW
 GW --> EXT[Approved external destinations]
```

## Local Core

- **Projects and Authority:** project definitions, instructions, context and source-of-authority declarations.
- **Repository Manager:** Git repositories, remotes, refs, branches/worktrees, fetch and controlled integration.
- **Library/Asset Registry:** canonical asset identity, locations, revision metadata and project associations.
- **Knowledge Engine:** acquisition, cataloguing, classification, extraction, indexing, cross-references, recall, archive, freshness and provenance.
- **Knowledge Store:** durable source references, extracted material, interpretations, relationships, decisions, reviews, history and provenance.
- **Knowledge API:** authorization-aware operations for source registration/inspection, search/recall, bounded excerpts, proposals, review/decision transitions and provenance tracing.
- **Local AI Librarian:** first-class local intelligence using a local model and the Knowledge API to answer project questions, assemble context, surface gaps/conflicts and perform bounded maintenance and autonomous exploration. Core duties do not depend on the Network Gateway.
- **Workshop:** native applications, editing sessions, stable-save detection and Live asset coordination.
- **Agent Operations:** roles, instructions, task context, session lifecycle, adapters, handoffs and Agent Director generation.
- **Sandbox Manager:** local isolated execution, filesystem/network/resource controls and cleanup, based on proven host mechanisms.
- **Tool Chest:** native apps, editors, processors, utilities and agent tools.
- **Staging and Review:** validation, comparison, approval and acceptance into authoritative locations.

The Library/Asset Registry identifies and tracks originals. The Knowledge Engine creates and maintains derived understanding. The Knowledge Store persists that understanding. The Librarian helps the user and performs bounded maintenance through the Knowledge API. These responsibilities are related but not interchangeable.

## Network Gateway

The Gateway is a boundary for approved network-enabled components. It handles policy, destination control, credential mediation, data-flow constraints and activity records. It is not required for local work, knowledge retrieval, or core Librarian duties. If a component cannot be technically constrained, the product discloses that fact rather than claiming enforcement.

## Agent-agnostic model

A role describes work (Researcher, Developer, Designer, Analyst). An adapter connects a provider/runtime (Claude Code, local model, other supported runtime). A session is bounded by project, task, role, adapter, permissions, local sandbox boundary and resource limits. No provider is privileged.

For local runtimes, the model/agent process and tools execute inside the local sandbox. For remote providers, inference runs outside the Local Core's OS sandbox; only the local connector, workspace, tools, credentials and egress boundary are controlled. Remote execution is explicitly labelled and must not be described as locally sandboxed.

The Local AI Librarian is a first-class Core service, not merely another optional remote agent. It uses local inference and a bounded permission profile to access knowledge through the Knowledge API. The model process may be started on demand or during suitable idle periods; availability does not require an inference process to remain resident continuously. Optional remote assistance, if later approved, is separately labelled and is not a dependency for core Librarian workflows.

## External agents

An Agent Director-only reader is Switchboard-aware, not fully managed. A controlled adapter is required for managed lifecycle and local enforcement of connector/tool execution. Remote model inference remains external even when the local connector is managed.

## Persistence

SQLite is the selected embedded database; FTS5 is the initial full-text search target. Database access is behind the Knowledge API. Original material may remain in Git, declared project records or Library-managed/referenced locations. Derivatives identify their source version. Non-rebuildable proposals, Research Packages, reviews and decisions need backup/restore.

## Trust boundaries

Host/sandbox; Local Core/Gateway; managed/external agent; local connector/remote inference; agent/tool; source/derived knowledge; Proposed/Verified/Decided; authority/staging; local repository/remote; Librarian/Knowledge API/Knowledge Store.

## Initial process shape

The proposed initial topology is one modular Go Local Core with explicit package boundaries, local IPC clients, the Knowledge Engine/Store and Librarian service, and per-session sandboxed local adapter/tool processes. Local Librarian inference must use the supported local runtime boundary and Knowledge API; exact process placement and resource scheduling remain subject to target-hardware evaluation and local API security review. Remote provider connectors are separately mediated. Avoid microservices until measured operational need justifies them.
