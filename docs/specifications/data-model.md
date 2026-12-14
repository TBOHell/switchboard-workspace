# Logical data model

**Status:** Conceptual model; exact tables, identifiers, serialization and migrations remain to be designed.

## Entities
- **Project:** identity, purpose, instructions, status, authority declarations, repositories, asset references, policies, decisions, questions, routes, handoffs.
- **Repository:** Git identity, clone/worktrees, remotes, branch policy, upstream, last fetch, status and permissions.
- **Asset:** canonical logical ID, display metadata, type, management mode, associations and status.
- **AssetRevision:** asset ID, sequence/identifier, fingerprint, size, timestamp, source/processing status and retention state; Git assets also reference repository/path/commit.
- **AssetLocation:** asset ID, path/URI, location type, current/historical state, access mode and observed dates.
- **Source:** stable source identity, canonical identity, origin group and lifecycle state.
- **SourceVersion:** immutable version/fingerprint of a Source, exact locator, captured/published times, freshness and access class.
- **KnowledgeItem:** extracted claim, proposed interpretation, relationship, verification or decision with state and provenance.
- **ResearchPackage:** question, scope, sources, evidence, conflicts, findings, conclusions, role/adapter, context version and review disposition.
- **AgentRole:** identity, instructions, required capabilities, output contract and policy.
- **AgentAdapter:** provider/runtime identity, version, capability declarations, execution mode and conformance.
- **AgentSession:** project, task, role, adapter, context versions, sandbox, permissions, resources, lifecycle state, outputs and stop reason.
- **Sandbox:** backend/version, profile, path grants, network policy, resource limits, enforcement state and lifecycle.
- **Tool:** identity, publisher, version, capabilities, dependencies, execution mode, grants, enforcement and lifecycle.
- **AgentDirectorProjection:** ID/version, allowlisted sources, revisions, exclusion policy, timestamps, approver and freshness.
- **Submission:** origin, task/project/source version, output type, staged artifacts, checks, review, approval and disposition.
- **Conversation:** session/source, message sequence, speaker, timestamp, provider, retention/deletion state and dependent knowledge.
- **AuditEvent:** actor, operation, target, safe parameter summary, authorization decision, mechanism, result, timestamp and correlation ID. Exclude secrets and unnecessary sensitive payloads.

## Cross-cutting rules
Stable IDs; exact source/version locators; history-preserving decisions; separate source/extraction/interpretation/verification/decision; freshness and invalidation; no credentials in project data; no assumption that identical content means identical asset.
