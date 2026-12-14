# Agent Operations specification

**Status:** Adopted agent-agnostic architecture.

## Purpose
Coordinate agent identity, roles, instructions, project context, task authority, lifecycle, adapter communication, handoffs and Agent Director publication. Agent Operations does not itself enforce OS isolation or grant authority based on provider identity.

## Role, adapter and session
- **Role:** work configuration/instructions (Researcher, Developer, Designer, Analyst).
- **Adapter:** provider/runtime integration (Claude Code, local model, other supported runtime).
- **Session:** bounded execution with project, task, role, adapter, permissions, local sandbox boundary, resources and stop conditions.

A role may use multiple compatible adapters; one adapter may support multiple roles. Capability compatibility is tested. A provider name never determines role authority.

## Project-aware entry
Every managed session follows the [Project Entry and Context Assembly Protocol](project-entry-context.md). It resolves project instructions, start/current-state card, newer handoffs, task routes, accepted decisions and open questions before loading task-specific sources. It loads minimum sufficient context and records source versions in an immutable Entry Pack. This preserves structured project-aware work rather than becoming generic agent chat.

## Common Agent Session Lifecycle
1. **Enter:** identify adapter/runtime, project and task; load instruction hierarchy and minimum context.
2. **Resolve authority:** determine role, capability, project policy, independent permissions, resource budget and stop rules.
3. **Inspect repository:** inspect local Git state and fetch authorized refs without integration.
4. **Isolate:** create a new approved local sandbox boundary for this session, including read-only managed sessions. A local runtime executes inside it. A remote provider's inference is outside local OS isolation; only the local connector, tools, workspace, credentials and egress are controlled. A continuation creates a new session; it does not silently resume an old sandbox.
5. **Prepare:** provide task, context, repository state, tools, boundaries, budget, stop rules and output contract.
6. **Execute:** work only within granted workspace/actions.
7. **Verify:** run task, repository, offline and permission checks; record missing checks.
8. **Record:** stage output; preserve source and context provenance.
9. **Handoff:** capture state, evidence, open questions and next action.
10. **Exit:** stop/cancel, record final state, revoke temporary access, capture outputs, then clean disposable resources.

## Capability level
Read-only, Writer and Workshop may describe broad capability. They do not replace specific grants. Read-only managed sessions still have a local sandbox boundary.

## Permissions
File, tool, network, repository and resource permissions are independently evaluated and enforced by Sandbox Manager, Tool Chest, Gateway and Repository Manager.

## Handoff
Capture objective, project, task, role, adapter, instruction/context versions, repository start/end state, branch/commit/worktree, changed files, sandbox profile, permissions, tools, network activity, tests/evidence, questions and next action. Handoff is a continuation aid, not authority or a replacement for source records.

## External-aware agents
An Agent Director-only agent is Switchboard-aware but unmanaged; its permissions are not technically enforced locally. A controlled adapter/interface is required for managed guarantees.

## Stop conditions
Stop on owner decision, missing permission, ambiguous repository state, unresolved required test failure, safety boundary, adapter failure, resource/session budget exhaustion or user cancellation.


## Initial implementation boundary

The `internal/agentops` package provides provider-independent role/adapter descriptors, Entry Pack construction, handoff validation and a session lifecycle guard. It consumes a resolved ProjectSnapshot supplied by a future registry provider. It does not choose or parse the canonical Project Manifest, persist project records, launch providers, grant permissions or enforce sandboxing. Capability declarations and Entry Pack digests are descriptive/integrity aids, not authority or signatures. Remote inference remains labelled external to the local OS boundary.


## Initial implementation status

The active branch now contains a provider-independent `internal/agentops` package for role/adapter descriptors, Entry Pack construction, strict handoff decoding and session-state transitions. The `internal/projectrecords` package adds explicit-path record snapshots and create-only staged updates. Both are foundations, not a completed Agent Operations service.

Project record roots and source paths are declared by the caller. The loader does not discover or scan project files; it rejects traversal, symlinks, non-regular files and stale expected content versions. Candidate changes are staged separately and never applied to authoritative sources. No manifest format was selected, no permissions are granted by a role or Entry Pack, and no adapter process or sandbox is launched by these packages.


## Project-record and staging implementation notes

The record loader returns a content-based `sha256:<digest>` version for the exact byte snapshot it read. This is not a Git commit or replacement revision identifier; Repository Manager remains responsible for Git revision authority. Explicitly declared roots and paths are read only. Batch reads preserve the caller's declared order and fail closed without returning a partial set.

Staged updates bind a proposed candidate to an exact base content version/digest. They are stored separately under the private Switchboard staging root. The staging package does not approve, authorize or apply a candidate to the source project. Any later apply must recheck the base version and route through the authority-specific manager and review controls.


## Project context provider

The initial `internal/projectcontext` resolver loads one explicit source set through `LoadDeclared`, preserves declared instruction order, binds typed records, and validates handoff project/record identity. It emits a `ProjectSnapshot` for Entry Pack construction, but its declaration remains in-memory input rather than the canonical Project Manifest. A provider-supplied authority revision is distinct from the content digest read from the file; the resolver does not independently validate Git or asset authority state.


## Session-scoped permission resolution\n\nThe approved security basis is recorded in [ADR-0025](../../decisions/accepted/ADR-0025-session-scoped-permissions.md).

The initial `internal/agentops` resolver uses default-deny authorization. A grant must exactly match a managed session, project, resource kind and resource ID, and operation. Wildcards are rejected. File, asset, knowledge, tool, network and Git operations are distinct; Git inspect, fetch, branch creation, commit and push are separately named. Terminal sessions are denied. Role, adapter and requested capability metadata do not participate in authorization.

This is a pure domain decision function, not a security boundary by itself. Durable approvals, approver authentication, audit storage, expiry defaults, revocation, Gateway integration and enforcement at the relevant subsystem boundaries remain open.


## Handoff lifecycle and receipt

A handoff is an immutable continuation snapshot, not an authority source. Publication binds it to the terminal sender session, project/task and intended recipient identity. The recipient's receipt acknowledgement is bound to the immutable handoff digest. Receipt may be received or declined; contradictory replays are rejected and identical retries are idempotent.

A received handoff can seed a **new Requested session** only through the continuation service. Continuation validates a Continue Entry Pack for the same project, task and handoff, and creates a distinct session ID. It does not resume the sender session, launch an adapter or grant permissions.

Changed artifacts are separate from receipt. A staged artifact uses the reference `staging:submission:<submission-id>` and exact candidate digest. The Staging verifier checks the immutable submission's project, task, actor and candidate digest before a separate reviewer disposition is recorded. Reviewer approval means ready for a later authority-specific apply operation; it does not apply or verify the change.

The first lifecycle store is an in-memory prototype behind an interface. Durable handoff/review persistence, authenticated reviewer identity, durable audit, apply handlers and revocation/recovery behavior remain open.


## M1.7 handoff lifecycle implementation boundary

The initial lifecycle service is provider-neutral and keeps four actions separate:

1. **Publish:** a terminal sender session publishes an immutable Handoff 0.1 snapshot bound to its project/task, sender session and intended recipient.
2. **Acknowledge:** only the intended recipient may record received or declined receipt for the exact handoff digest. Identical receipt retries are idempotent; contradictory receipts conflict.
3. **Continue:** received receipt is required. The Core supplies a validated Continue Entry Pack with the same project/task/handoff and a new session ID. A new Requested session record is created; the prior session is not resumed and no adapter is launched.
4. **Review staged artifacts:** changed artifacts link to a private staging submission using `staging:submission:<id>` plus candidate digest. The verifier checks project/task/actor/submission/digest before review. An approved review is not applied or verified.

The first store is in-memory behind `HandoffLifecycleStore`; it is a replaceable domain prototype, not durable storage. Receiver/reviewer identity is trusted Core input, not authenticated by this package. No wire protocol, adapter launcher, permission grant, apply handler or durable audit is implemented.
