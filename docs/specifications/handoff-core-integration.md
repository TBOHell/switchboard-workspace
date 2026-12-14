# Core handoff orchestration boundary — proposed contract

**Status:** Approved architecture boundary. This document does not approve a transport, authentication mechanism, persistence backend, or public API.

## Purpose

Connect the M1.7 provider-neutral handoff lifecycle to the Local Core without moving identity, project authority, session ownership, or staging authority into Agent Operations.

The Core is the trusted orchestration boundary. Agent Operations remains the domain lifecycle implementation. The Core resolves trusted caller identity and canonical records, assembles continuation context, and invokes the domain service.

## Responsibilities

### Core owns

- Authenticated caller identity and caller-to-session association.
- Canonical managed-session lookup and terminal-state verification.
- Recipient resolution and eligibility checks.
- Construction of a fresh Continue Entry Pack from current project context.
- Reviewer identity resolution.
- Wiring the Agent Operations lifecycle service to the Staging submission verifier.
- Mapping domain errors to stable Core operation results.
- Request deadlines, cancellation, idempotency and audit integration when those contracts are adopted.

### Agent Operations owns

- Handoff 0.1 validation and digest calculation.
- Immutable publication record semantics.
- Recipient-bound receipt transitions.
- New Requested session record semantics.
- Staged-artifact review record semantics.
- Provider-neutral lifecycle errors and store interface.

### Staging owns

- Immutable submission lookup and candidate-byte/digest verification.
- Submission project/task/actor identity.
- Candidate validation and eventual authority-specific apply workflows.

Staging review approval is not apply. The Core must not bypass Staging or write authoritative project sources as part of handoff review.

## Required service ports

The orchestration service should depend on narrow interfaces rather than concrete storage or transport implementations:

- **AuthenticatedPrincipalSource:** returns the principal established by the trusted IPC/authentication layer. It must not accept an actor ID copied from an agent request as proof of identity.
- **ManagedSessionRepository:** resolves canonical session state by session ID and verifies project/task ownership.
- **RecipientDirectory:** resolves a requested recipient selector to a canonical recipient identity and rejects unknown or ineligible recipients.
- **ContinueEntryPackFactory:** builds a new Continue Entry Pack from current project instructions, source versions, accepted decisions, relevant handoffs and repository observations. It must explicitly bind the handoff being continued and provide retry-stable output for the same handoff until continuation registration is reconciled.
- **HandoffLifecycleStore:** persists or stores lifecycle records behind the existing Agent Operations interface. The in-memory implementation remains development-only until a persistence contract is approved.
- **StagedSubmissionVerifier:** uses the existing Staging adapter to verify the immutable submission's project, task, actor, ID and exact candidate digest.
- **ContinuationSessionIDSource:** returns the same new session ID for retries of one handoff.
- **Clock:** provides Core-controlled UTC timestamps for deterministic tests and to prevent caller-supplied timestamp backdating.

These are logical ports, not a mandate to create separate processes or services.

## Operations

### Publish

1. Resolve the authenticated sender principal.
2. Resolve the sender's managed session from trusted Core session state.
3. Require that the sender session is terminal and that project/task match the handoff.
4. Resolve the intended recipient through RecipientDirectory.
5. Verify the handoff actor/session binding against the authenticated sender.
6. Call Agent Operations Publish.
7. Return the immutable handoff ID and digest.

The caller must not be able to publish on behalf of another session by supplying a different sender ID.

### Acknowledge receipt

1. Resolve the authenticated receiver principal.
2. Load the handoff through the lifecycle service.
3. Require exact recipient identity and digest match.
4. Record received or declined receipt.
5. Return the stored acknowledgement.

Receipt is not artifact approval or acceptance of work.

### Continue

1. Resolve the authenticated receiver principal.
2. Require a received acknowledgement for the exact handoff digest.
3. Ask ContinueEntryPackFactory to assemble current context for the same project/task and explicit handoff.
4. Validate source freshness and the Entry Pack.
5. Allocate a new session ID through Core.
6. Create a new Requested session through Agent Operations.
7. Return the session record and Entry Pack reference.

Continuation does not resume the sender session, launch an adapter, create a sandbox, or grant permissions. Those are later lifecycle operations.

### Review a staged artifact

1. Resolve the authenticated reviewer principal and required review capability.
2. Verify that the handoff links the exact staging submission ID and candidate digest.
3. Re-read the immutable submission through Staging.
4. Record the reviewer disposition through Agent Operations.
5. Return the review record.

An approved disposition means ready for a separate authority-specific apply operation. It does not apply, commit, push, merge, or verify the resulting source state.

## Security and failure rules

- Identity comes from the trusted Core authentication layer, never an agent-supplied identity field.
- Every operation is project/task scoped and rechecks canonical records at the point of use.
- Missing identity, missing permission, stale source context, mismatched project/task/actor/digest, or unknown recipient fails closed.
- A retry with the same immutable operation identity returns the original result; contradictory reuse returns a conflict.
- Cancellation and request deadlines are passed through to storage and Staging calls.
- No operation treats a lost IPC connection as proof that a mutation failed; the caller must query by operation/handoff identity before retrying.
- Lifecycle changes and consequential review decisions must be auditable, but audit schema/retention/redaction remain governed by the separate Observability/Audit contract.
- The Core must not expose the unrestricted service directly to managed agents. Agents use only session-scoped broker operations.

## Explicitly out of scope

- Selecting or implementing Unix-socket/NDJSON transport.
- Selecting SO_PEERCRED, capability tokens, or a final authentication composition.
- Selecting SQLite schema, migrations, durability, retention or audit storage.
- Launching adapters or creating sandboxes.
- Granting permissions from a handoff or review.
- Applying staged candidates to Git, project records, Library assets or Knowledge records.
- Agent Director publication or external/cloud handoff transport.

These remain governed by their existing open decisions and specifications.

## Acceptance tests

- A caller cannot publish for a different sender session.
- A caller cannot acknowledge as another recipient.
- A caller cannot continue a handoff addressed to another principal.
- Continuation always creates a new Requested session and never reuses the sender session.
- The continuation Entry Pack is built from current context and carries the exact handoff reference.
- A stale or mismatched source context blocks continuation or later apply.
- A caller cannot review as another reviewer or bypass required review capability.
- Review requires a verified immutable staging submission and exact candidate digest.
- Review approval does not invoke any apply, Git, Library or Knowledge mutation.
- Same-operation retries are idempotent; contradictory retries conflict.
- Cancellation, timeout, unavailable dependencies and Core restart are handled without claiming an unverified mutation outcome.

## Approval and implementation boundary

The owner approved the Core orchestration boundary and the in-process service with injected ports. Implementation must continue to preserve these constraints:

1. Core owns trusted identity, canonical session/recipient/reviewer resolution and continuation context assembly.
2. Agent Operations remains provider-neutral and owns lifecycle transitions.
3. Staging verifies immutable submissions; review approval never applies changes.
4. Durable storage remains blocked until ADR-0020 and the related schema/audit contracts are resolved.
5. IPC transport and authentication composition remain separate decisions.

The Core implementation must use idempotent continuation session registration. The session ID and continuation Entry Pack must be stable across retries for one handoff so an interrupted request can reconcile without creating a competing session.
