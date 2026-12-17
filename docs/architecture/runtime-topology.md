# Local Core runtime topology

**Status:** Proposed runtime shape for Phase A review; exact daemon/UI process arrangement remains open.


## Integrated V1 runtime

One Local Core supports early graphical interface and later workspace profiles through authorized interfaces. Bounded local model adapter and resource-aware stewardship yield to foreground work. Model failure affects inference, not existing authorized knowledge or recovery. Known-good installation and experimental data/builds are separate and independently recoverable. Process layout thresholds and runtime remain open.

## 1. Initial topology
Start as a modular Go Local Core with explicit package/service boundaries. Keep it in one trusted host process initially unless target-machine testing establishes a need for process separation. Application, CLI, Workspace and managed adapters call the same versioned Core API. Avoid microservices and distributed state in the first release.

Candidate processes:
- **Core host:** owns project registry, policy, repository operations, Library, Knowledge Engine, session orchestration, staging and audit.
- **Presentation clients:** Application, Workspace and CLI; no independent business logic or direct DB access.
- **Managed local adapter process:** one per agent session or bounded session group, launched in Sandbox Manager. Local model inference executes inside the sandbox.
- **Remote adapter connector:** local connector process/session boundary is sandboxed and mediated; provider inference is external and is never represented as running inside the local sandbox.
- **Tool/processor process:** launched under Tool Chest/processor contract and per-tool grants.
- **Gateway process:** separate optional network boundary; local Core does not depend on it.

## 2. Local communication
Use local IPC only for initial core/client communication. Unix domain sockets are the leading Linux candidate. Socket permissions alone are not complete authorization: every request must identify a trusted client/session capability and be authorized by Core. Avoid exposing the Core API on TCP by default.

Managed sandboxes must not receive the unrestricted Core socket. Provide a session-scoped broker/proxy exposing only authorized API operations. Do not mount SQLite or broad host runtime sockets into a sandbox. IPC endpoint identity, peer credentials, request authentication, protocol versioning and revocation are Phase A contract work.

## 3. Process lifecycle
Core startup:
1. Resolve configured Switchboard home and verify ownership/permissions.
2. Acquire single-instance lock.
3. Load and validate configuration/schema version.
4. Initialize local IPC endpoint with restrictive permissions.
5. Open persistence and verify migrations/integrity without destructive repair.
6. Recover operation journal and mark interrupted sessions.
7. Reconcile project/repository/asset observations on demand or scheduled policy.
8. Expose health state and accept requests.

Core shutdown:
1. Stop accepting new work.
2. Signal active sessions according to shutdown policy.
3. Capture output and operation state.
4. Flush durable records and close database.
5. Remove IPC endpoint and release lock.
6. Preserve recoverable scratch if cleanup is incomplete.

Startup must not automatically fetch, publish, update tools, or run external network operations unless a specific configured policy says so and the Gateway authorizes them. Project entry may trigger a separately authorized fetch-on-entry.

## 4. Switchboard home versus project data
Switchboard home stores application configuration, database, local indexes/derivatives, tool/adapter registry, session records, staging, audit and backup manifests. It is not automatically the location of every original project file.

Project originals may remain in existing folders, Git clones or explicitly managed Library roots. A project manifest declares authority and references. Do not silently move projects into the Switchboard home.

The exact directory layout and portability/relocation behavior remain open.

## 5. Offline and Gateway behavior
If Gateway is absent, Core remains available. Network-dependent operations return Unavailable with a clear reason and remain retryable. Core does not block startup while waiting for Gateway. Headless mode starts local services only and opens no TCP listener unless an owner-configured future feature explicitly requires one.

## 6. Multiple instances
One Core instance owns a Switchboard home. Multiple presentation clients may connect. A second Core instance targeting the same home must fail safely or use the existing instance. Separate homes are separate authorities and must not silently merge.

## 7. Acceptance
Test single-instance locking, crash startup recovery, restrictive socket permissions, peer/session authorization, sandbox socket denial, no TCP listener by default, multiple UI clients, Gateway absence, clean shutdown and interrupted shutdown. Verify remote adapters do not expose remote inference as locally sandboxed.
