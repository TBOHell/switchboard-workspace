# Product requirements

**Status:** Phase A baseline extended by owner-approved ADR-0030–0040; verification is in docs/testing and integrated roadmap. IDs below are requirements, not proof of implementation.

## Projects and authority
- FR-001: A project declares purpose, instructions, records, repositories, assets and management policies.
- FR-002: A project may combine multiple Git repositories and non-Git assets.
- FR-003: Authority is declared per repository/information type; no universal storage location is assumed.
- FR-004: Multiple projects can reference one canonical asset ID.
- FR-005: Project context and decisions remain inspectable/exportable where practical.

## Git
- FR-010: Inspect local repository identity, remotes, branches, tracking, commit and working-tree state.
- FR-011: On entry, fetch remote references when project policy and network permission allow; report ahead/behind/diverged, fetch time and remote-only commit summary where history permits.
- FR-012: Fetch never merges, rebases, pushes, resets, checks out or overwrites working files.
- FR-013: Push, merge, rebase, branch deletion and protected integration require separate permissions and applicable approval.
- FR-014: Support multiple remotes and project-specific branch policies.
- FR-015: Agent tasks can use separate branches/worktrees.

## Library and Workshop
- FR-020: Asset Registry assigns stable identity independent of path/hash.
- FR-021: Asset identity, revision and location are separate.
- FR-022: Assets support Referenced, Managed and Live policies.
- FR-023: Workshop launches supported native apps and tracks sessions.
- FR-024: Stable saves are detected before revision registration and understanding refresh.
- FR-025: Original files are protected from silent rewrite/deletion.
- FR-026: Multi-file design packages use explicit asset boundaries and immutable member manifests; incomplete or unstable captures are never presented as complete revisions.

## Knowledge Engine
- FR-030: Catalog, index, preserve provenance and maintain relationships.
- FR-031: Recall returns source references.
- FR-032: States are Extracted, Proposed, Verified and Decided; confidence is separate.
- FR-033: Repetition from one origin is not independent evidence.
- FR-034: Agents use Knowledge API, not direct database access.
- FR-035: Rebuildable indexes regenerate from source records; non-rebuildable material is backed up.
- FR-036: Untrusted processors execute in a bounded environment with declared format/resource limits.

## Agents
- FR-040: Roles and adapters are separate.
- FR-041: Every managed session follows the common Agent Session Lifecycle.
- FR-042: Every managed session has a scoped local enforcement boundary by default, including read-only sessions. Local runtimes/tools execute inside it; remote inference is externally hosted and never described as locally sandboxed.
- FR-043: File, tool, network, repository and resource permissions are independently evaluated.
- FR-044: Agent output enters staging/review before acceptance.
- FR-045: Handoffs capture work, evidence, context versions, repository state, sandbox details and next action.
- FR-046: Provider identity grants no additional authority.
- FR-047: Agent Director-only external readers are labelled Switchboard-aware/unmanaged.
- FR-048: Delegated agents inherit no more authority than their parent and use isolated workspaces.

## Researcher and Agent Director
- FR-050: Researcher investigates questions and submits sourced Research Packages.
- FR-051: Packages preserve source identity/version, exact evidence locators, publication/retrieval dates, claims, uncertainty, conflicts and attribution.
- FR-052: Researcher cannot silently promote knowledge to Verified or Decided.
- FR-053: Agent Director is a curated, read-only, versioned projection.
- FR-054: Publication is explicit and reviewable.
- FR-055: External submissions are checked for freshness and reviewed.

## Security and operation
- FR-060: Approved network operations use Gateway where technically enforceable.
- FR-061: Unisolatable components are labelled uncontrolled/partly controlled.
- FR-062: Credentials are not exposed to agents or stored in public repository.
- FR-063: Important state changes are observable and recoverable.
- FR-064: Local Core works without external services.
- FR-065: Conversation capture, retention and deletion are visible and governed.
- FR-066: Permission grants are independent, deny-wins, and constrained by the intersection of policy and actual enforcement; human approval is separately bound to the exact operation.
- FR-067: Tool installation grants no implicit permissions; updates disclose executable/capability/permission changes and require reapproval for expanded authority.
- FR-068: Remote provider inference is disclosed as external execution; local connector, workspace, tools and egress controls are reported separately.
- FR-069: Repository entry explains local/remote divergence with commit and changed-path summaries where history permits.

## Integrated knowledge-first V1
- FR-070: Explicit safe managed intake from mounted or ordinary storage, immediate registration and deterministic search; no silent source relocation/deletion; physical-folder fallback remains available.
- FR-071: Persistent concept IDs and aliases distinct from assets/tags, source-linked typed relationships and overlapping user-defined intellectual organization independent of paths.
- FR-072: Progressive interpretation, classification and concept discovery with reusable durable results; usage/rejection evidence separate from confidence, verification and authority.
- FR-073: Full functionality requires a compatible local Librarian; replacement preserves knowledge/identity/history; existing deterministic search, access and recovery remain functional in visibly degraded inference mode.
- FR-074: Continuous bounded event-driven maintenance and autonomous exploration, maintenance prioritized over discretionary exploration; both required.
- FR-075: Authorized meaningful conversation, decisions, reasoning, experience and working methods become source-linked shared contextual memory with correction/deletion propagation. No indiscriminate monitoring or implicit preference authority.
- FR-076: Grounded local assistance and context assembly preserve source/version/locator, freshness, access and evidence state; refuse unsupported answers.
- FR-077: User can work through minimal windowed UI from the first useful cycle; progressive disclosure of evidence, controls and diagnostics; supported open/edit/save and revision refresh.
- FR-078: Shared Local Core across Application, Workspace, eventual primary graphical Linux environment and authorized programmatic/headless interfaces; no duplicate authority.
- FR-079: Known-good installation independent of experimental builds, external recovery and real Switchboard project usage with Git-native authority.

## Non-functional
- NFR-001: Local Core startup/operation does not require internet.
- NFR-002: Writes are crash-safe.
- NFR-003: Derived claims and interpretations preserve provenance.
- NFR-004: Concurrent reads and coordinated writes maintain consistency.
- NFR-005: Resource controls prevent workload starvation.
- NFR-006: Interfaces are versioned and adapter conformance testable.
- NFR-007: Security claims match verified OS enforcement.
- NFR-008: Backups are restore-tested.
- NFR-009: CLI and presentation profiles use shared core operations.
- NFR-010: Status distinguishes current/stale/unavailable, proposed/verified/decided and enforced/declared-only.
- NFR-011: Machine-readable contracts are schema-validated with positive and negative fixtures.
- NFR-012: Conventional deterministic software performs reliable operations; selective inference outputs retain reusable provenance.
- NFR-013: Background workload is interruptible/recoverable and yields to foreground work; measured on Latitude 7420 CPU-first baseline.
- NFR-014: Ordinary project work does not require administration of databases, storage directories, task queues or inference processes; complexity remains accessible and authority transparent.
