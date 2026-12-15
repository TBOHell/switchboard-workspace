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
- **ManagedSessionRepository:** resolves canonical session state by session ID and verifies project/task ownership. It atomically reserves a globally unique continuation session ID for one owner/handoff pair before the lifecycle transition, then idempotently promotes that reservation to the Requested session.
- **RecipientDirectory:** resolves a requested recipient selector to a canonical recipient identity using the handoff's exact project and task, and rejects unknown, ineligible, or self recipients.
- **ContinueEntryPackFactory:** builds a new Continue Entry Pack from current project instructions, source versions, accepted decisions, relevant handoffs and repository observations. The pack must have no stale references and must bind the exact published handoff ID and digest. Once continuation is recorded, retries must use the stored Entry Pack rather than rebuild context.
- **HandoffLifecycleStore:** persists or stores lifecycle records behind the existing Agent Operations interface. The in-memory implementation remains development-only until a persistence contract is approved.
- **StagedSubmissionVerifier:** uses the existing Staging adapter to verify the immutable submission's project, task, actor, ID and exact candidate digest.
- **ContinuationSessionIDSource:** returns the same new session ID for retries of one handoff.
- **Clock:** provides Core-controlled UTC timestamps for deterministic tests and to prevent caller-supplied timestamp backdating. Core and the lifecycle service must use the same injected clock.

These are logical ports, not a mandate to create separate processes or services.

## Operations

### Publish

1. Resolve the authenticated sender principal.
2. Resolve the sender's managed session from trusted Core session state.
3. Require that the sender session is terminal and that project/task match the handoff.
4. Resolve the intended recipient through RecipientDirectory with the exact project/task context; reject the sender as its own recipient.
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
3. Ask ContinueEntryPackFactory to assemble current context for the same project/task and explicit handoff; the handoff reference must carry the exact published handoff digest.
4. Validate the Entry Pack and reject it if any source reference is stale.
5. Allocate a new session ID through Core.
6. Atomically reserve that ID through ManagedSessionRepository for the exact owner/handoff pair; reject existing or conflicting reservations before committing the lifecycle transition.
7. Create a new Requested session through Agent Operations, persisting the exact Entry Pack with the continuation record.
8. Register the Requested session using that stored session and pack, promoting its reservation.
9. If registration fails, a retry must reconcile from the stored session and exact Entry Pack; it must not rebuild context or allocate a new continuation identity.

Continuation does not resume the sender session, launch an adapter, create a sandbox, or grant permissions. Those are later lifecycle operations.

### Review a staged artifact

Review disposition is first-writer-wins per immutable staging submission ID. Exact same-review retries are idempotent; contradictory or different-reviewer retries conflict. There is no supersede path. A declined receipt blocks continuation only; it does not block a separate, project-authorized artifact review. Review remains separate from receipt and continuation.

1. Resolve the authenticated reviewer principal.
2. Reject the handoff actor/sender from reviewing their own submission.
3. Resolve review authority through the ADR-0025 default-deny PermissionGrant resolver using the exact active reviewer session, project, handoff resource ID and `handoff.review` operation. Wildcards and broad capability lists do not grant review authority.
4. Verify that the handoff links the exact staging submission ID and candidate digest.
5. Re-read the immutable submission through Staging.
6. Record the reviewer disposition through Agent Operations.
7. Return the review record.

An approved disposition means ready for a separate authority-specific apply operation. It does not apply, commit, push, merge, or verify the resulting source state.

## Security and failure rules

- Identity comes from the trusted Core authentication layer, never an agent-supplied identity field.
- Every operation is project/task scoped and rechecks canonical records at the point of use.
- Missing identity, missing permission, stale source context, mismatched project/task/actor/digest, self-review, or unknown/ineligible recipient fails closed.
- Review authority is an exact session/project/resource/operation grant: resource kind `handoff`, resource ID equal to the handoff ID, operation `handoff.review`. The wildcard resource and operation forms are invalid.
- A continuation record stores the exact Entry Pack used to create its Requested session. Once that transition exists, the only retry path is registration reconciliation from the stored record.
- A later apply operation must compare the Staging submission's recorded base digest to the current target base atomically at apply time. Review approval alone does not establish that the base is still current.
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
- The continuation Entry Pack is built from current context, has no stale references and carries the exact handoff ID and digest.
- A stale or mismatched source context blocks continuation.
- A failed session registration can be retried from the stored continuation session and exact stored Entry Pack without rebuilding or changing its digest.
- A continuation session ID collision is detected before the lifecycle transition is committed.
- A caller cannot review as another reviewer, review their own work, use a grant from another project/session/handoff, or bypass required review authorization.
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

The Core implementation must use idempotent continuation session registration. The exact session ID and full continuation Entry Pack are stored with the lifecycle record; an interrupted request reconciles from those stored values without creating a competing session or rebuilding potentially different context.

Review policy is explicit: each immutable staging submission ID receives at most one review disposition (first-writer-wins). An exact retry by the same reviewer with the same disposition is idempotent; a different reviewer or disposition conflicts. There is no supersede operation. A new review decision requires a new staging submission ID. Receipt disposition is independent from artifact review: a declined receipt blocks continuation, but does not prevent an independently authorized reviewer from reviewing the linked staged artifact. This preserves the separation between receipt, artifact review and continuation.
