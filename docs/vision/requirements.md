# Product requirements

**Status:** Phase A baseline; detailed acceptance tests are in `docs/testing/` and milestone specifications.

## Projects and authority
- FR-001: A project declares purpose, instructions, records, repositories, assets and management policies.
- FR-002: A project may combine multiple Git repositories and non-Git assets.
- FR-003: Authority is declared per repository/information type; no universal storage location is assumed.
- FR-004: Multiple projects can reference one canonical asset ID.
- FR-005: Project context and decisions remain inspectable/exportable where practical.

## Git
- FR-010: Inspect local repository identity, remotes, branches, tracking, commit and working-tree state.
- FR-011: On entry, fetch remote references when project policy and network permission allow; report ahead/behind/diverged.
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
- FR-042: Every managed session executes in a scoped isolated environment by default, including read-only sessions.
- FR-043: File, tool, network, repository and resource permissions are independently evaluated.
- FR-044: Agent output enters staging/review before acceptance.
- FR-045: Handoffs capture work, evidence, context versions, repository state, sandbox details and next action.
- FR-046: Provider identity grants no additional authority.
- FR-047: Agent Director-only external readers are labelled Switchboard-aware/unmanaged.
- FR-048: Delegated agents inherit no more authority than their parent and use isolated workspaces.

## Researcher and Agent Director
- FR-050: Researcher investigates questions and submits sourced Research Packages.
- FR-051: Packages preserve sources, dates, claims, uncertainty, conflicts and attribution.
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
