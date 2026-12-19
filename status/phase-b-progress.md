# Phase B progress

> Current priority is integrated Cycles 0–5 under ADR-0030–0040. The active milestone below is historical.

**Authorized:** 2026-12-14 by owner  
**Completed milestone:** M0 — Foundations (implementation/test acceptance)  
**Active milestone:** M1 — Agent Operations foundations  
**Active branch:** `impl/m1-agent-operations`  
**M0 implementation branch:** `impl/m0-foundations`  
**Phase A baseline:** `2bc3847da2890c36f94d785e1f7bacb92204a257`

## M0 completion record

M0.1–M0.6 implementation/test acceptance is complete.

Implemented:
- Go module and `sb check` command.
- Switchboard home resolution from `SWITCHBOARD_HOME`, `XDG_STATE_HOME`, or the user state directory.
- Private home initialization with root/child symlink rejection, current-user ownership checks, protected-path rejection and refusal to reuse an existing permissive root.
- Same-directory atomic record replacement with file and parent-directory sync; parent ownership, type and private-mode checks.
- Append-only JSONL idempotency journal with Linux `flock`, no-follow opens, owner/private-parent checks, strict SHA-256 digest validation, explicit pending-to-completed state transitions, complete-line validation, parent sync after file creation and durable append.
- Journal tests for idempotency, request conflicts, concurrent duplicate requests within one process and across eight OS processes, invalid digests, malformed records, incomplete final append rejection, private-parent enforcement and symlinked parent/lock/journal path refusal.
- Linux single-instance Core lock using non-blocking `flock`, no-follow lock-file opens, owner checks and private runtime-directory validation.
- Local Unix-domain health IPC with protocol versioning, peer UID verification, restrictive socket permissions, bounded request line, unsupported-version and oversized-request rejection, safe socket cleanup and verified stale-socket recovery after instance-lock acquisition.
- CLI commands: `sb check`, `sb serve`, and `sb status`.
- Explicit-input backup bundle creation with versioned manifest, SHA-256 integrity checks, bounded record sizes, no-follow source opens and safe destination-parent validation.
- Restore to a new private recovery directory, with full payload validation, file and directory syncs before publication, no-follow regular-file bundle opens and no overwrite/merge behavior.
- Test-only mixed-authority fixture for Git source, referenced non-Git asset, project decision record and rebuildable derived index.

## M0 verification

- GitHub Actions run [49389543037](https://github.com/TBOHell/switchboard-workspace/actions/runs/49389543037) passed. The workflow formatted Go sources and committed the formatting-only change as `7139816` before running the integrated verifier.
- CI passed race-enabled Go tests, `go vet`, build, home initialization, Core startup/status/shutdown, forced termination and stale-socket recovery.
- Local `scripts/verify.sh` passed against a reconstructed working tree matching the M0 implementation.
- Local `scripts/verify-offline.sh` passed using an unprivileged Linux user+network namespace, a temporary Go cache and disabled Go module fetching.
- The hosted CI runner cannot create an unprivileged network namespace; its offline step reports a skip notice. This is not recorded as a CI offline pass.
- Target-filesystem crash/power-loss and target-storage restore drills remain environment-specific release gates.

## M1.1 — Read-only Repository Inspector

Initial implementation added on `impl/m1-agent-operations`:
- Resolves a working-tree root and reports HEAD, branch/detached state, upstream and remote names without exposing remote URLs.
- Reports staged, unstaged, untracked, conflicted and changed-path state, including names with spaces/newlines.
- Detects merge/rebase/cherry-pick/revert/bisect operation markers.
- Reports ahead/behind/equal/diverged only against existing remote-tracking refs and labels the comparison as cached.
- Does not fetch, contact remotes, mutate refs, modify working files or refresh the Git index. It strips inherited Git path/config/credential/trace overrides and bounds captured Git output.
- Uses local bare-remote fixtures to prove inspection does not fetch; tests cover clean/unborn/dirty/detached/conflicted/diverged states.

**Verification:** GitHub Actions run [49391369542](https://github.com/TBOHell/switchboard-workspace/actions/runs/49391369542) passed on commit `6085068ea0293dbed8be069c40918fa2a06c2630`. Local `go test -race ./internal/repository`, `go test -race ./...`, `go vet ./...`, `scripts/verify.sh`, and `scripts/verify-offline.sh` passed. The hosted CI offline step is skipped because that runner cannot create an unprivileged network namespace; the local offline verifier passed.

M1.1 is implemented and verified. M1.2 — explicit-path project record loading and staging — is the next slice. It will not select or serialize the canonical Project Manifest format.

## M1 decisions and constraints

- Project Manifest serialization remains open under ADR-0018; no canonical format has been selected by implementation.
- Fetch-on-entry remains disabled in this slice. Remote fetch must be authorized through Gateway with controlled remote-tracking refspecs.
- The inspector does not enumerate remote URLs or credentials. Commit summaries, fetch timestamps, task worktrees and Gateway-backed fetch remain deferred.
- Permission selector syntax and approval UX remain proposed; implementation must not silently finalize them.

## Next tasks
1. Implement M1.2 explicit-path project record loading and staged updates without choosing manifest serialization.
2. Build the Entry Pack and context resolver on top of explicit source versions.
3. Implement permission resolution only against approved semantics; preserve deny-by-default and exact-target approvals.


## M1.2 — Agent Operations domain foundation (initial slice)

Added the `internal/agentops` domain package:
- Provider-independent role and adapter descriptors, with supported task types, roles, capability levels and conformance state represented separately.
- Explicit local/remote execution labels. Local execution requires a session-scoped sandbox boundary; a declared requirement is not enforcement. Remote inference remains labelled `remote_external`.
- Deterministic Entry Pack construction from a resolved `ProjectSnapshot`, without choosing a manifest serialization or loading paths directly.
- Entry Pack captures project/task/role/adapter identity, route and next step, instruction order, start-card Built From stamps, applicable accepted decisions/questions, route-required sources, relevant handoffs, repository observations, stale source references and explicit permission/sandbox limitations.
- Newer handoffs are included only when relevant to the current task or explicitly superseding the start-card source. Continuation requires an explicit handoff ID for the same task.
- Handoff 0.1 decoding checks required fields, array types, size, unknown fields, trailing JSON and semantic consistency.
- Session state transitions cover requested/resolved/prepared/running/waiting and terminal states; interrupted sessions cannot resume.

**Verification status:** new M1.2 code and tests are staged in the next branch commit; the M1.2 CI result is pending. The code is a domain foundation only: no project record provider, staged file writer, manifest parser, permission grant, adapter launch, sandbox enforcement or durable session store exists yet.


## M1.2 — Explicit project record loading and staging

Implemented on the active branch:
- `internal/projectrecords` pins explicitly registered roots and loads caller-declared relative paths only; it does not scan or infer file locations. `LoadDeclared` preserves order, rejects duplicate IDs and fails closed without returning partial batches.
- Linux no-follow `openat` traversal rejects symlinked path components, traversal, non-canonical paths and non-regular files.
- Root ownership and group/world write checks; per-record 1 MiB limit; content SHA-256 versioning and expected-version stale detection.
- `StageUpdate` revalidates the exact source base digest/version and creates a separate, private, create-only submission with candidate bytes and manifest. It syncs candidate, manifest and containing directories.
- `ReadSubmission` verifies manifest framing, candidate size/digest, submission-directory ownership and private file permissions. No apply path is present; original source files are never modified.
- Unit tests cover nested explicit reads, unsafe paths, symlinks/FIFOs, root checks, size limits, stale versions, cancellation/close, no-op rejection, stale staging, authoritative-source preservation and candidate tamper detection.

The initial `internal/agentops` domain package also passed GitHub Actions run [49392445044](https://github.com/TBOHell/switchboard-workspace/actions/runs/49392445044) on commit `5a458bc455fcb88337d5cd99553e423cecb27751`. This included role/adapter separation, deterministic Entry Pack generation, relevant handoff selection, strict handoff decoding and session lifecycle tests.

**Current gate:** the latest project-record loader/staging code is committed to the branch but its GitHub Actions result is pending. No M1.2 end-to-end CI success is claimed yet. The loader and stager are not wired to a canonical project manifest; ADR-0018 remains open. Staged candidates are not approved or applied.


**M1.2 hardening follow-up:** batch reads now return no partial snapshot when any declared source is missing/stale, and staged-submission reads reject ownership/permission drift. This follow-up is committed; its CI result is pending.


## M1.3 — Project context provider

Initial `internal/projectcontext` resolver implementation added:
- Explicit in-memory provider declaration; no canonical manifest serialization/path is selected.
- Loads the declared source set through the project-record loader as one all-or-nothing batch.
- Preserves instruction order and binds the start card, routes and handoffs to explicit source IDs. Duplicate, unbound or multiply bound sources are rejected.
- Strictly decodes handoffs and verifies handoff project/record identity.
- Carries provider-supplied authority revisions separately from the loader's byte SHA-256 digest.
- Returns the `agentops.ProjectSnapshot`, ordered loaded records and raw contents keyed by source ID.

**Verification status:** M1.3 code and tests are committed; integrated CI is pending. The resolver does not parse a manifest, infer paths, assign permissions, launch adapters or enforce a sandbox.


## M1.5 — Provider-neutral adapter/session envelope

Initial internal domain types added in `internal/agentops/runtime_contract.go`:
- Session input binds session, project, task, Entry Pack ID/digest, role/version, adapter/version and requested capability level.
- Requested capability is descriptive only; the envelope does not grant permissions or establish a sandbox.
- Runtime events bind to the same session/adapter identity and use a strictly increasing sequence guard. Event categories and bodies are internal domain fields, not a wire format.
- Runtime output proposals can reference only staged submission IDs and candidate digests; they cannot name arbitrary file paths.
- Runtime results have bounded terminal outcomes and structured failure records.
- Checkpoint references are bound to the session, adapter and Entry Pack digest; raw checkpoint state, credentials and provider secrets are not placed in the shared envelope.
- Checkpoint event cursor must match the last accepted event sequence.

**Verification status:** adapter/session envelope and tests are committed; integrated CI is pending. Transport serialization, Unix IPC, provider process launch, capability request schema, permission grants, checkpoint persistence and sandbox enforcement remain unimplemented.


## M1.4 — Session-scoped permission resolver

Owner approval recorded 2026-12-14 for a default-deny model: grants are scoped to a specific managed session, project/resource target and operation. Writes, Git mutations and network access require explicit operation-level authorization. Roles, adapters and requested capability levels do not grant authority.

Initial pure resolver added in `internal/agentops/permissions.go`:
- Empty grant sets deny; exact session/project/resource/operation match is required.
- Wildcard resource IDs and operation patterns are rejected.
- Session terminal states deny authorization; future and expired grants do not match.
- Duplicate or malformed grants fail closed.
- File, asset, knowledge, tool, network and Git operations are separate; Git inspect/fetch/branch/commit/push are distinct operations.
- The decision returns allow/deny, reason, matched grant ID and evaluated scope/time.

**Boundary:** this resolver does not persist approvals, authenticate approvers, create an audit log, launch or sandbox agents, or enforce decisions. Expiry defaults, revocation, approval reuse, precise operation/resource taxonomy, Gateway coupling and enforcement integrations remain provisional/open. See [M1.4 implementation notes](../docs/implementation/milestones/M1.4-permission-resolver.md) and [Agent Operations specification](../docs/specifications/agent-operations.md).


**M1.4 verification:** GitHub Actions run [49404449830](https://github.com/TBOHell/switchboard-workspace/actions/runs/49404449830) passed the integrated Go suite and M0 verification. It includes the M1.4 resolver tests, M1.3 project-context tests, and M1.2 project-record/staging tests. The hosted offline-isolation check was skipped because the runner cannot create an unprivileged network namespace; local offline verification remains a separate requirement.


## M1.4 — Grant-store boundary and guarded execution prototype

Added after the initial pure resolver:
- `PermissionGrantStore` interface for listing, adding and revoking exact session/project-scoped grants.
- Mutex-protected in-memory implementation with deterministic listing, duplicate-ID rejection, exact-scope revocation and subsequent-check revocation behavior. This is a prototype only; it loses grants on process exit.
- `PermissionAuthorizer` obtains grants using trusted Core session identity and overwrites the caller-provided evaluation time with the Core-side clock to prevent timestamp backdating.
- `Execute` blocks denied requests before invoking the operation callback and propagates operation errors.
- Additional tests cover store scope/order, duplicate/invalid grants, denied callback suppression, exact-grant execution, revocation, cancelled contexts and concurrent access.

**Security boundary:** these are in-process authorization primitives, not an end-to-end enforcement claim. Every subsystem handler must adopt the gate and derive the resource from trusted canonical authority data. Revocation stops future checks but does not cancel in-flight work or close already-issued handles. Durable storage, approver authentication, audit persistence, revocation notification/handle closure and Gateway/Sandbox/Repository/Tool Chest integration remain open.


**M1.4 grant-store/guarded-execution verification:** GitHub Actions run [49409707350](https://github.com/TBOHell/switchboard-workspace/actions/runs/49409707350) passed all Go package tests and integrated M0 checks, including the in-memory grant store and authorizer tests. The hosted offline-isolation check was skipped because the runner cannot create an unprivileged network namespace.


## M1.5 — Adapter session envelope hardening

The internal Go envelope now:
- Rejects non-canonical session/adapter identity fields.
- Parses media types instead of accepting any string containing a slash; bounds media-type length.
- Bounds output proposal count, artifact-kind/summary metadata, failure code and failure message.
- Treats completed/failed events as terminal; later events are rejected.
- Requires the terminal RuntimeResult outcome to agree with a previously accepted terminal event and accepts only one terminal result.
- Rejects checkpoint timestamps outside the session/result interval.

No wire format, transport, event retry protocol, adapter launcher, permission request vocabulary or checkpoint persistence was added. Those remain separate contract/runtime decisions.


**M1.5 verification:** GitHub Actions run [49410349081](https://github.com/TBOHell/switchboard-workspace/actions/runs/49410349081) passed all Go package tests and integrated M0 checks with the terminal-event, bounded-metadata and media-type validation changes. The hosted offline-isolation step was skipped because the runner cannot create an unprivileged network namespace.


**M1.5 verification:** GitHub Actions run [49410701840](https://github.com/TBOHell/switchboard-workspace/actions/runs/49410701840) passed all Go package tests and integrated M0 checks, including terminal-result chronology and explicit checkpoint-cursor coverage. Hosted offline isolation was skipped because the runner cannot create an unprivileged network namespace.


## M1.6 — Configuration-bound task worktrees

Owner approval recorded 2026-12-14: creation and removal use separate operations (`git.worktree.create`, `git.worktree.remove`). Each grant binds to the exact registered repository and a SHA-256 digest over the canonical absolute path, branch name and full base commit ID. Commit, push and integration permissions remain separate. Decision recorded in ADR-0026.

Initial `internal/repository` implementation:
- Core-provided repository registration binds project/repository identity, canonical root and approved worktree root.
- Preparation resolves a full immutable base commit and creates the configuration digest without mutation.
- Creation passes through the permission authorizer and requires the exact create grant; it creates a separate branch-backed worktree and verifies the resulting base and branch.
- Git hooks are disabled; configured checkout smudge/process filters cause a preflight denial before mutation, and recursive submodule updates are disabled. This avoids executing a repo-defined filter or leaving a partial checkout.
- Removal requires a separate digest-bound grant, verifies the registered worktree path/branch and base ancestry, refuses dirty/conflicted/active worktrees, and never uses force or deletes the branch.
- Tests cover exact grants, digest mismatch, source-worktree preservation, hook suppression, dirty removal refusal, descriptor tampering and branch retention.

**Boundary:** approval and task descriptor storage are still process-local/provided by Core. The manager is not an OS sandbox, cross-process repository lock, or a durable worktree registry. Host mount enforcement and external Git process coordination require further integration/evidence.


**M1.6 integrated verification:** GitHub Actions run [49418698569](https://github.com/TBOHell/switchboard-workspace/actions/runs/49418698569) passed the complete Go package test suite and integrated M0 checks, including the new worktree create/remove authorization and repository fixtures. The hosted offline-isolation step was skipped because the runner cannot create an unprivileged network namespace.


**M1.6 integrated verification:** GitHub Actions run [49419674941](https://github.com/TBOHell/switchboard-workspace/actions/runs/49419674941) passed the complete Go package test suite and integrated M0 checks, including repository worktree tests. The tests include exact configuration binding, cross-project rejection, source-worktree preservation, clean-only removal, branch retention, current-user ownership/non-writable roots, hook suppression and checkout-filter preflight denial before filesystem mutation. Hosted offline isolation was skipped because the runner cannot create an unprivileged network namespace.


## M1.7 — Handoff lifecycle and review prototype

Initial provider-neutral lifecycle added in `internal/agentops/handoff_lifecycle.go`:
- Publication requires a terminal sender session, exact matching project/task, managed-agent sender session binding, intended recipient identity and an immutable Handoff 0.1 digest.
- Receipt acknowledgement is bound to the exact intended recipient and handoff digest. Received/declined dispositions are supported; identical retries are idempotent and contradictory replay conflicts.
- Continuation requires a received acknowledgement and a validated Continue Entry Pack with the same project/task and exact handoff reference. It creates a new `Requested` session ID, never resumes the sender session, and grants no permission or adapter execution.
- Staged artifact review is independent from receipt and continuation. A handoff references a staged candidate as `staging:submission:<id>` plus digest. The Staging verifier checks immutable submission project/task/actor/ID/digest before a reviewer disposition is recorded.
- Review approval means ready for a separate apply step only; it does not apply or verify changes.
- Tests cover publication identity/state, recipient binding, digest mismatch, acknowledgement replay/conflict, declined continuation, new-session continuation, task/session/handoff substitution, staged submission verification and review/receipt separation.

**Boundary:** `InMemoryHandoffLifecycleStore` is a replaceable prototype, not durable persistence. Receiver and reviewer identities must be supplied by trusted Core authentication, which this package does not implement. No apply handler, adapter launch, permission grant, wire transport or cross-process persistence is added.


**M1.7 integrated verification:** GitHub Actions run [49421668851](https://github.com/TBOHell/switchboard-workspace/actions/runs/49421668851) passed the complete Go package suite and integrated M0 checks, including handoff lifecycle, staging verifier, and existing project-record/repository tests. Hosted offline isolation was skipped because the runner cannot create an unprivileged network namespace.


## M1.7 — Core handoff boundary hardening

PR [#4](https://github.com/TBOHell/switchboard-workspace/pull/4) adds the trusted Core orchestration boundary and addresses two independent read-only audits of PR #3:
- Continuation retries reconcile from the stored Requested session and exact Entry Pack; stale context and handoff digest mismatch block continuation.
- Session IDs are atomically reserved before the lifecycle transition.
- Review uses exact ADR-0025 session/project/handoff/operation grants; wildcard authority and sender self-review are rejected.
- Recipient lookup is project/task scoped and disallows self-recipient selection.
- Core reads through the lifecycle service; lifecycle clock injection and canonical UTC handoff digest behavior are covered.
- Core and lifecycle regression tests cover retries, stale context, authorization scope, self-review, session collision, receipt/review separation, contradictory retries and Staging deadline propagation.
- ADR-0027 records immutable first-writer-wins review disposition per submission ID. Declined receipt blocks continuation but not independent authorized artifact review.
- Future apply must atomically revalidate BaseDigest against the current target base; no apply path is implemented.

**Verification on `56777a7c9aed5491c4ae126bc721e72b4592c0c5`:** [Phase B integrated verification](https://github.com/TBOHell/switchboard-workspace/actions/runs/49429512770) and [Phase A schema/traceability validation](https://github.com/TBOHell/switchboard-workspace/actions/runs/49429520447) passed. CI ran the race-enabled Go suite with cgo and a C compiler available. Hosted offline-isolation verification was skipped because the runner cannot create an unprivileged network namespace; no host-level sandbox enforcement is claimed.

The lifecycle store remains in-memory and non-durable. IPC transport/authentication, apply, adapter launch and sandbox enforcement remain out of scope. See [M1.7 Core hardening handoff](../handoffs/M1.7-core-boundary-hardening-2026-12-14.md).


## M1.7 integration and G1 preparation — 2026-12-14

PR [#4 — Harden Core handoff authorization and continuation recovery](https://github.com/TBOHell/switchboard-workspace/pull/4) was merged by owner authorization into `impl/m1-agent-operations` as squash commit `7a03b9e79c55139e0b2e06d43a5a7edea48d5915`. The merge did not target `main`. The Phase B integrated verification and Phase A schema/traceability validation both passed on the PR head; hosted offline-isolation verification remained skipped because the runner cannot create an unprivileged network namespace.

G1 preparation adds a read-only target-host inventory helper at `scripts/g1-inventory.sh`, with usage and evidence limits in [G1 environment inventory](../docs/implementation/g1-environment-inventory.md). CI checks the script's Bash syntax. This is environment collection only: it does not create namespaces, run containers, probe isolation, or select a sandbox backend. Target-host G1 evidence has not yet been collected.

The local API/transport baseline and ADR-0023 sandbox evaluation order remain owner-review items. No implementation choice is inferred from this preparation work.

Target-host inventory was captured on the owner-confirmed Switchboard host (Steam Deck, SteamOS 3.9.8, Desktop Mode windowed use) and retained at [evidence/g1/g1-inventory-steamdeck-2026-12-14.txt](../evidence/g1/g1-inventory-steamdeck-2026-12-14.txt). It is presence/configuration data only; the G1 feasibility drills have not been run.

G1 feasibility drills were run on the target host and are recorded in [G1 feasibility results](../docs/implementation/g1-feasibility-results.md), with raw evidence in [evidence/g1/g1-drills-steamdeck-2026-12-14.txt](../evidence/g1/g1-drills-steamdeck-2026-12-14.txt). Each capability is classified separately; there is no single overall rating. Known bypasses and untested items are disclosed. The Gateway-exit acceptance check could not be run because no Gateway exists yet. No backend has been selected, and ADR-0023 remains Proposed until the owner reviews it.

G1 follow-up drills on the same host, recorded in [evidence/g1/g1-followup-seccomp-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup-seccomp-steamdeck-2026-12-14.txt), showed that a launcher-supplied seccomp filter is applied under bwrap (Seccomp=2) and blocks every targeted call while common tooling keeps working. They also showed that Podman's default profile is weaker and that Podman rejects a userns sysctl. A `/dev/null` mask over `/proc/sysrq-trigger` works in both. The filter's limits (deny list, io_uring not blocked) are disclosed in the results document. No backend has been selected.

G1 second follow-up drills, recorded in [evidence/g1/g1-followup2-io-uring-allowlist-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup2-io-uring-allowlist-steamdeck-2026-12-14.txt), tested io_uring and an allow-list seccomp policy derived from Podman's default profile. The allow list blocks every targeted call, including io_uring, under bwrap and as a custom Podman profile; with it Podman also denies nested user namespaces. Common tooling kept working under every profile. Whether to deny io_uring and which filter to adopt are owner decisions. No backend has been selected.

G1 third follow-up drill, recorded in [evidence/g1/g1-followup3-workloads-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup3-workloads-steamdeck-2026-12-14.txt), ran real workloads under every filter in bwrap and Podman: Node.js, npm offline, git, ripgrep, and Go vet/build/test of this repository. Everything passed under all six profiles. Node.js opens an io_uring instance by default, including under the first deny-list filter, and falls back cleanly when io_uring is denied. Podman needs an explicit `mode=1777` on its `/tmp` tmpfs for a non-root user. No backend has been selected.

G1 fourth follow-up drill, recorded in [evidence/g1/g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt), ran the trimmed allow list from the [call-by-call review](../docs/implementation/g1-seccomp-allowlist-review.md) under bwrap. The trimmed list removes 9 calls, returns EPERM for the TIOCSTI and TIOCLINUX ioctls, and limits `socket` families. Every workload still passed. The review found two filter-building pitfalls. First, libseccomp silently drops a conditional rule for a call that also has an unconditional rule. Second, int-typed arguments need 32-bit masked compares: Podman's default netlink rule can be bypassed with high bits set. The trimmed filter fixes both, and the drill verified the fixes. The owner chose Bubblewrap with a systemd user scope and blocking io_uring in conversation. This is recorded in ADR-0028.

On 2026-12-14 the owner accepted [ADR-0028](../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md), which supersedes ADR-0023, and signed off on all five allow-list review items. Acceptance records the decision only: the launcher, the filter builder and their regression drills are not implemented.

G1 fifth follow-up drill, recorded in [evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup5-rlimit-pins-sqlite-steamdeck-2026-12-14.txt), was the first launcher regression drill under the accepted ADR-0028 configuration. It used bwrap hardened, the trimmed filter and a systemd user scope, and added the RLIMIT pins. Without the pins, the host's inherited RLIMIT_NICE hard limit (28) let a sandboxed process reach nice -8. With hard-and-soft pins it could not, and real-time scheduling and large mlock were refused. All workloads and a SQLite WAL/FULL/FTS5 smoke workload passed with the pins and the filter. Remaining: regression drills for the other launcher duties, agent CLI runs, long sessions, restart recovery and the Gateway.

G1 sixth follow-up drill, recorded in [evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt](../evidence/g1/g1-followup6-launcher-duties-steamdeck-2026-12-14.txt), covered every other ADR-0028 launcher duty: fd hygiene, the seccomp filter, the io_uring and user-namespace blocks, the sysrq mask, the new session, the cleared environment, home and runtime-dir hiding, loopback-only networking, the RLIMIT pins, die-with-parent and the scope limits. Each ran fully configured and with that duty removed. 13 of 14 negative controls change their probe; `--cap-drop ALL` shows no difference for an unprivileged bwrap. bwrap passes inherited fds into the sandbox, so the launcher must close them itself. Remaining: porting these checks into the Go launcher's test suite, agent CLI runs, long sessions, restart recovery and the Gateway.

G1 seventh follow-up drill, recorded in [evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt](../evidence/g1/g1-followup7-agent-cli-limits-long-session-steamdeck-2026-12-15.txt), ran the installed agent CLI under the trimmed filter: it starts and stops at its auth check, with no SIGSYS. Each scope limit (memory, tasks, CPU, `RuntimeMaxSec`) is enforced against a no-scope control. A 20-minute session passed 1728 of 1728 checks with memory under 600 MiB. Scopes that end in oom-kill or timeout stay loaded until `reset-failed`, which the launcher must run. Remaining: the Go test-suite port, credentialed agent runs through the Gateway, restart recovery and the Gateway.

G1 eighth follow-up drill, recorded in [evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt](../evidence/g1/g1-followup8-krita-flatpak-steamdeck-2026-12-15.txt), ran the Krita Flatpak against the ADR-0028 launcher duties. Flatpak's own bwrap gives seccomp, no new privileges, zero capabilities and (with `--unshare=network`) loopback-only networking, but it allows io_uring, does not mask sysrq, does not start a new session, and moves the app into its own `app-flatpak-*.scope`, so the launcher's memory cap is not enforced. By default it also passes inherited fds and most of the host environment, and outlives its launcher. Outer-side fd closing, `--clear-env`, `--die-with-parent`, a stacked io_uring filter and a post-launch cap on the app scope (about 0.3 s after start) close most gaps. A headless export works only with the X11 socket. The owner then kept Flatpak GUI apps outside the agent sandbox, labelled Partly enforced. Remaining: the items above.

## Sandbox launcher, slice 1 — 2026-12-15

PR [#5](https://github.com/TBOHell/switchboard-workspace/pull/5) (G1 environment inventory, drills and seccomp policy) was merged by owner approval into `impl/m1-agent-operations` as `70742d7`; `main` was not touched.

The owner chose how the Go launcher gets its seccomp filter (option 2): the BPF compiled on the drill host is committed as `policy/seccomp/agent-x86_64.bpf` and embedded, so the launcher needs no cgo or libseccomp. CI checks the committed bytes (pinned digest, `test_policy.py` under the kernel, syscall number table) rather than producing them, because the hosted runner has a different libseccomp. Recorded in ADR-0028.

Branch `impl/sandbox-launcher` adds `internal/sandbox`: the filter loader with a strict classic-BPF decoder and behaviour checks, and the bwrap argument builder with its input refusals (home and its hidden entries, the runtime directory, `/run`, `/proc`, `/sys`, `/dev`, reserved destinations, credential-socket and `LD_*` variables). Its Go tests check the embedded filter's outcome for every policy name, every unnamed call number up to 1023, x32 and other architectures, and the argument rules across their value ranges. This is unit evidence only: nothing starts a process yet, so no host enforcement is claimed for the launcher. Remaining: the process start (scope, RLIMIT pins, fd hygiene, scope Result and `reset-failed`) and porting the launcher-duty drills as host tests. See [the sandbox launcher handoff](../handoffs/sandbox-launcher-2026-12-15.md).

## Sandbox launcher, slice 2 — 2026-12-15

The same branch adds `Launcher.Run` to `internal/sandbox`. It starts the sandbox through the chain used in the G1 drills: `systemd-run --user --scope` with `MemoryMax`, `MemorySwapMax=0`, `TasksMax`, `CPUQuota` and `RuntimeMaxSec`, then `prlimit` hard-and-soft pins (RTPRIO 0, NICE 0, MEMLOCK 64 KiB), then `env -i`, then bwrap. Before building the arguments it resolves symlinks in mount sources, the host home and the runtime directory, then repeats the argument checks on the resolved paths. It passes the filter on fd 3 from a sealed memfd and marks every other inherited fd close-on-exec. Afterwards it reads the scope's Result and runs `reset-failed` if the scope is still loaded.

Unit evidence: the exact command chain, each test-only option removing exactly one duty, limit and tool refusals, the environment passed to the host tools, the unit names, settling of the unit state, the memfd seals, the fd sweep, and symlink resolution (links to home, its hidden entries, the runtime directory, `/`, `/proc`) are tested without host tools.

Host evidence, on the drill host only: the opt-in host tests (`SWITCHBOARD_HOST_TESTS=1`) ran the test binary as a probe inside the sandbox. Recorded in [evidence/sandbox/launcher-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/launcher-host-tests-steamdeck-2026-12-15.txt). The full launch held every duty: only fds 0–2; the pins; session id 1; only the spec's variables plus bwrap's `PWD`; the sysrq mask; zero capabilities; io_uring ENOSYS; CLONE_NEWUSER EPERM; loopback only; home and runtime directory absent. Each of the 14 negative controls gave the expected change. Removing `--die-with-parent` left the sandbox running after its launcher was killed; with it, nothing survived. Removing the scope removed the cgroup limits. `RuntimeMaxSec` ended a run with Result `timeout`, `MemoryMax` ended one with `oom-kill`, and in both cases the scope was gone afterwards. Cancelling the context ended the sandbox. CI does not provide this evidence: the host tests skip there. Remaining: wiring the launcher to sessions and the Gateway, credentialed agent runs, restart recovery. See [the slice 2 handoff](../handoffs/sandbox-launcher-slice2-2026-12-15.md).

## Sandbox launcher, slice 3 — 2026-12-15

The same branch adds restart recovery. `Launcher.Run` now writes the launcher's owner into the scope Description as `switchboard-sandbox owner=<pid>:<start time>`; the start time is field 22 of `/proc/<pid>/stat`, so a reused pid does not count as the owner. `Launcher.Recover` lists `sb-sandbox-*.scope` units and, for each one whose owner no longer runs (or whose owner cannot be read), sends SIGKILL to every process in the scope and clears it with `reset-failed`. Scopes that have already ended are only cleared. Scopes whose owner still runs, in any process, are left alone. Nothing calls `Recover` yet; the session layer will call it at start-up.

Unit evidence: the owner marker round trip and strict parsing (no leading zeros, signs, zero values or trailing text), start-time parsing with spaces and parentheses in the command name, the start time matching `/proc/self/stat`, a reused pid or wrong start time reading as dead, the decision table, and unit-list filtering.

Host evidence, on the drill host only: recorded in [evidence/sandbox/recover-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/recover-host-tests-steamdeck-2026-12-15.txt). A launcher subprocess started a sandbox without `--die-with-parent` and the test process started one of its own. While both owners lived, `Recover` left both running. After the subprocess was killed its sandbox kept running; `Recover` then killed it (no processes left, unit not-found) and left the test process's sandbox running, and a second pass did not see the orphan. Negative control: the same recovery with the owner treated as dead killed a live sandbox. The whole host suite passed three times in a row with nothing left behind. A host reboot was not drilled. Remaining: wiring the launcher to sessions (per-profile limits and mounts, calling `Recover` at start-up) and the Gateway, credentialed agent runs. See [the slice 3 handoff](../handoffs/sandbox-launcher-slice3-2026-12-15.md).

## Sandbox launcher, slice 4 — 2026-12-15

The owner approved the session wiring ("aprove all"): the four profile settings, recovery on every start before any session with an audit line per cleanup, and the label rules. Recorded in ADR-0028 and the [Sandbox Manager specification](../docs/specifications/sandbox-manager.md).

The same branch adds `internal/sandbox/profile.go`. `Launcher.Startup` runs `Recover`, passes each cleanup to an audit callback, then runs a `/usr/bin/true` canary sandbox that must exit 0 with Result `success`; only then does it return a readiness token. `Launcher.RunProfile` refuses without a token from the same launcher setup, applies the profile's mounts, network and limits, makes the high-risk throwaway copy (permission bits only; symlinks, special files and size caps refuse the copy) and labels the run. bwrap gets `--share-net` only for the research profile.

Unit evidence: the profile table against the approved values, the network flag position, the label rules, every refusal before a process starts, `Startup` needing an audit callback and stopping when recovery fails, and the throwaway copy and its refusals.

Host evidence, on the drill host only: recorded in [evidence/sandbox/profile-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/profile-host-tests-steamdeck-2026-12-15.txt). Read-only and research could not write `/work` (EROFS); the standard profile, the control, wrote the original. High-risk wrote only the copy, and cleanup removed it. Only research saw more than loopback (labelled Partly enforced). `Startup` left a live owner's scope alone and killed and audited a dead owner's scope. The whole host suite passed three runs in a row with nothing left behind. Remaining: research DNS and certificates (no `/etc` in the sandbox), an audit-log writer, the Gateway, credentialed agent runs, a reboot drill. See [the slice 4 handoff](../handoffs/sandbox-launcher-slice4-2026-12-15.md).

## Sandbox hardening — 2026-12-15

Branch `impl/sandbox-hardening` (from `impl/m1-agent-operations`) addresses two independent reviews of the merged launcher.

- **Mount access is explicit.** `Mount.Access` is read-only or read-write; a mount with neither is refused. Before this, a mount with no flag was read-write.
- **The host comes from the operating system.** The launcher takes the home directory and runtime directory from the passwd entry and `/run/user/<uid>`. A request that names a different host is refused.
- **Mounts are pinned.** Each source is opened once with `O_PATH` and checked on the opened object. bwrap then gets the descriptor (`--bind-fd` / `--ro-bind-fd`), so a path swapped after the check no longer changes what is mounted.
- **Read-write mounts and the high-risk scratch folder must be inside the launcher's writable roots.** The scratch folder is checked before any copy is made.
- **More sources are refused, checked in both directions.** Added: `/etc`, `/var` (a home under `/var` is still allowed), `/root`, `/boot` and the X11/ICE socket folders.
- **Readiness covers the new settings.** It records the host and the roots, so changing either after `Startup` refuses the run.
- **The descriptor sweep is documented and tested.** Its effect on the whole process is now written down, and a new test checks that descriptors handed over deliberately still reach the child.

Unit tests cover each refusal, symlinks into refused paths and the symlink-swap case.

Host evidence, on the drill host only: [evidence/sandbox/hardening-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/hardening-host-tests-steamdeck-2026-12-15.txt). The whole host suite passed three runs in a row with descriptor mounts, including a single-file mount, and only fds 0–2 were open inside the sandbox.

Remaining: Core must call `Startup` and configure the writable roots. Owner questions are listed in [the hardening handoff](../handoffs/sandbox-hardening-2026-12-15.md).

## Profiles on copy-on-write overlays — 2026-12-15

Branch `impl/profile-overlays` (from `impl/launcher-overlays`). The owner approved switching the profiles ("your reccomedations keep working"). `RunProfile` now mounts the work folder as an overlay at `/work`: read-only, research and high-risk keep changes in RAM; standard sessions are refused with `ErrNoDiskWatcher` until the 2 GiB / 50 GiB disk watcher exists. The high-risk throwaway copy and its caps are removed.

**Security finding, fixed on this branch.** On `impl/launcher-overlays` (pushed) the overlay layers reached bwrap as `/proc/self/fd/N` paths. bwrap does not close those, so the sandboxed command inherited a directory handle on the original and could create files in it with `openat`, from a read-only profile. The fix also bind-mounts each layer descriptor under the overlay (`--ro-bind-fd FD DEST`), which bwrap closes after setup. No profile used overlays on `impl/launcher-overlays`, but a direct `Launcher.Run` with `Overlays` there is affected.

Unit evidence: the profile table (changes mode per profile), the standard refusal, the `--ro-bind-fd` lines before each overlay.

Host evidence, on the drill host only: [evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/profile-overlays-host-tests-steamdeck-2026-12-15.txt). Writes in read-only, research and high-risk sessions succeeded and the original stayed unwritten; standard was refused with nothing started; a 4 GiB RAM write ended with oom-kill and nothing on disk (256 MiB control passed); no descriptor above 2 reached the command, and with the fix removed (control) the probe wrote the original. The whole package passed three runs in a row with nothing left behind. See [the handoff](../handoffs/profile-overlays-2026-12-15.md).

## Per-session changes folders and cleanup — 2026-12-15

Branch `impl/profile-overlays`. Owner direction: "push and continue wokring" (next slice after the profile switch). New `internal/sandbox/session_folder.go`: `NewSessionFolder` makes `<work>/sessions/<id>/{changes,overlay}` (private, owner-checked, no symlinks), `SessionFolder.Overlay` gives the disk overlay for a session, `Lock` holds the session while it runs, and `RemoveSessionFolder` removes a finished session without following symlinks, including the kernel's mode-000 overlay folder. Nothing calls it yet; standard sessions stay refused until the disk watcher exists.

Unit evidence: layout and modes, refusals (relative, unclean, missing, symlinked or non-private work folder; symlinked, non-private or file `sessions`), bad ids, a symlinked session folder, removal leaving symlink targets and other sessions alone, read-only and mode-000 folders removed, lock blocking removal.

Host evidence, on the drill host only: [evidence/sandbox/session-folders-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/session-folders-host-tests-steamdeck-2026-12-15.txt). A real disk overlay through a session folder put the changes in its changes folder, left the original unwritten, left the kernel's folder at mode 000, and removal (refused while locked) then took the whole session. See [the handoff](../handoffs/session-folders-2026-12-15.md).

## Disk watcher (Partly enforced) — 2026-12-15

Branch `impl/profile-overlays`. Owner direction: "yes keep building" (a polling watcher, labelled Partly enforced, because a hard cap needs root). New `internal/sandbox/disk_watch.go`: `DiskLimits` (defaults 2 GiB per session, 50 GiB free floor, 2 s interval), `CheckFreeSpace`, and `DiskWatch` on a `Launch`. The launcher refuses to start a session that is already over a limit, checks again on every interval while it runs, pauses the scope (`systemctl --user freeze`) on the first breach and reports it once, and stops the scope after a paused run. Standard sessions do not use it yet and stay refused (`ErrNoDiskWatcher`).

Unit evidence: limit validation, the start check (cap, floor, unmeasurable folder), pause once, retry a failed pause, report a failed pause at the end, no report when quiet, free-space floor, usage counting (hard link once, symlinks not followed, unreadable changes folder fails, kernel's mode-000 overlay folder skipped).

Host evidence, on the drill host only: [evidence/sandbox/disk-watcher-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/disk-watcher-host-tests-steamdeck-2026-12-15.txt). With a 32 MiB test cap a 512 MiB writer was paused at 83 MiB (overshoot 51 MiB at a 50 ms interval), the scope was frozen, the folder did not grow while frozen, and the writer never finished; without a watcher the same writer wrote all 512 MiB. A free floor above the disk size refused the start with nothing run. See [the handoff](../handoffs/disk-watcher-2026-12-15.md).

## Standard sessions wired (Partly enforced) — 2026-12-15

Branch `impl/profile-overlays`. Owner direction: "keep building until you need my input". `ErrNoDiskWatcher` is gone: standard sessions now run. `Launcher.WorkFolder` names the Switchboard work folder (bound into the readiness token); without it the run is refused (`ErrNoWorkFolder`). `RunProfile` checks the free floor, makes and locks a session folder, mounts the work folder as a disk overlay with its changes there, and attaches the disk watcher. A breach pauses then ends the session and returns `ErrDiskLimit`; the changes are kept for review in `ProfileResult.Changes` either way, and a session that never started leaves nothing. Standard runs are labelled Partly enforced (polling). `prepare` now refuses an overlay whose changes or work folder overlaps the original.

Unit evidence: label reasons (polling; breach not paused), refusal without a work folder and after the work folder changes, overlap refusals in both directions.

Host evidence, on the drill host only: [evidence/sandbox/standard-sessions-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/standard-sessions-host-tests-steamdeck-2026-12-15.txt). A standard write landed in the session's changes folder and not in the original; a 512 MiB writer under a 32 MiB test cap was ended with `ErrDiskLimit` and its changes kept; a start below the floor was refused with no folder left. Test folders were on tmpfs (below the default floor), so the default floor and the home file system were not exercised. See [the handoff](../handoffs/standard-sessions-2026-12-15.md).

## Core starts the sandbox at serve — 2026-12-15

Branch `impl/profile-overlays`. Owner decisions 2026-12-15 (all three recommendations accepted): Core starts the sandbox at serve; after a disk breach the session ends and its changes are kept, with no resume; retention is 7 days, ask first. New `internal/core/sessions.go` (`linux && amd64`; other platforms get a stub that always reports blocked): `StartSessions` resolves the work folder, runs `home.EnsureWork` against the Switchboard home and the registered originals, builds the launcher with the work folder as its only writable root and as `WorkFolder`, then runs `Startup`. A refused work folder leaves sessions blocked but recovery still runs. `sb serve` calls it after the instance lock and prints `Agent sessions: ready (...)` or `Agent sessions: blocked: <reason>`; Core keeps listening either way. Serve passes no originals because there is no persistent registry yet.

Unit evidence: the ready case; blocked when the work folder is refused, unresolved, when startup fails, when both fail (both reasons reported), and when no launcher can be built (recovery cannot run). `go test ./...`, gofmt, `go vet ./...` and `GOARCH=arm64 go vet ./internal/... ./cmd/...` pass.

Host evidence, on the drill host only: [evidence/sandbox/core-sessions-host-tests-steamdeck-2026-12-15.txt](../evidence/sandbox/core-sessions-host-tests-steamdeck-2026-12-15.txt). `SWITCHBOARD_HOST_TESTS=1 go test -count=1 -v ./internal/sandbox/ ./internal/core/`: 351 PASS, 0 FAIL, 0 SKIP, no `sb-sandbox` units left. `TestHostStartSessions` with the real launcher: ready with a separate work folder; blocked, with the folder not created, when the work folder is inside the home or inside an original. `sb serve` smoke test with temp folders: ready and the work folder created mode 700; with the work folder inside the home, blocked and Core still listening.

Not built yet (approved order): 7-day retention with review states and a cleanup list; the lock that keeps an original from changing under a session; a persistent original registry rechecked against the work folder; sessions status in health and `sb status`, and the recovery audit sent to the journal; the Repository Manager commit path. See [the handoff](../handoffs/core-sessions-2026-12-15.md).

## Review corrections — 2026-12-15

Branch `impl/profile-overlays`. Owner direction: implement the independent review of c347fbe ("Implementation Priorities and Required Corrections"), revalidating each finding against the current code first. No new architecture; work stays inside Local Core, Agent Operations, Sandbox Manager, Repository Manager and Staging. Nothing is merged to `main`.

- **Protect originals (5e7c831).** `RecordLaunchBase` snapshots the originals at launch; Seal and Apply check against it, so an edit made after launch or after approval makes the apply stale. Apply holds an advisory per-originals lock (Switchboard only; other programs are handled by detection, not prevented), re-checks under the lock and at each swap (`renameat2` exchange/noreplace), restores on mismatch, and logs and syncs every step. `RecoverApply` classifies an interrupted apply from the step log without writing; repeats replay the recorded result. Regression tests 1–6 and 10 (staging), each with a negative control.
- **Descriptors (6d0d052).** The launcher no longer marks its own descriptors close-on-exec; a marker child closes everything above the handed-over files and execs the chain. Unit tests: a control child inherits a leaked pipe, the closer child does not, the parent's flags are unchanged.
- **Registration check (6c5dbf0).** `Sessions.AdmitOriginal` re-runs `EnsureWork` for every new project; `home.CheckOriginal` refuses overlap with the Switchboard home; `repository.NewAdmittingRegistry` requires the check. Regression test 9 on real temp folders, with an accepted separate folder as the negative control.
- **Core run path (4988fd0).** `core.Runner` takes only a session ID, a target ID and a fixed profile; Core resolves everything else from its own records, checks an exact `sandbox.run` grant bound to the folder and profile, records the launch base, and only then calls `RunProfile`. A denied request never reaches the sandbox. Targets are held in memory only (no persistent registry yet).
- **Run records and restart recovery (af2bb5b).** A run is recorded before the launch base and the sandbox start; a run that cannot be recorded does not start. At startup, runs left preparing/running by a dead Core are marked abandoned and their changes kept; unrecorded session folders are reported; nothing is removed; reconcile is idempotent; a store failure blocks sessions. Regression test 7 and the reconcile half of 10. The file store under `staging/runs` is interim; the SQLite decision stays open.
- **Revocation while running.** `Runner` rechecks the session and the `sandbox.run` grant every second while the sandbox runs. If the grant is revoked, the session is gone, ended or has a different owner, or the check itself fails, the run is cancelled (scope stopped), the record ends with `ErrRunRevoked`, and a standard session's changes are kept for review and never applied by the stop. Regression test 8: six cases × two profiles, with "still granted" as the negative control; a mutation that disables the cancel makes every stop case fail.

Evidence kinds, kept separate:
- Unit: `go test ./...`, gofmt, `go vet ./...` and `GOARCH=arm64 go vet ./internal/... ./cmd/...` on the drill host.
- Race: on the drill host, inside the Freedesktop SDK flatpak (no C compiler on the host itself). Core, staging and journal pass with no DATA RACE reports. That run found a race in the revocation test fakes, fixed in 6bb30ae. In CI, the race step failed from 5e7c831 through cf9c057: `os.CopyFS` copies symlinks only from Go 1.25 and CI uses Go 1.23. Fixed in 9a009bf. CI run 49698545892 on 6bb30ae passed (format, seccomp-policy, go including the race step).
- Host: not rerun for these commits. The host-only suites from earlier sections still describe the sandbox; nothing here claims new host enforcement.

Owner decisions, approved 2026-12-15: keep the interim run-record file store under `staging/runs` behind `RunStore` until ADR-0019/0020 are decided; a persistent target registry stored as files in the project folder; the 1 s revocation recheck; a revoked run's changes kept for review, never applied or deleted.

## Target registry — 2026-12-15

Branch `impl/target-registry`, from `impl/profile-overlays` 4afdc3b. Nothing is merged to `main`.

- **Store.** `core.FileTargetStore` keeps one `projects/<project-id>/targets.json` per project (schema 1, mode 0600, private 0700 folders, atomic write). Reading refuses symlinks, non-regular files, files over 1 MiB, unknown fields, a mismatched project or schema, non-canonical IDs, relative or unclean paths, and duplicates. A bad record blocks agent sessions instead of being skipped.
- **Restore.** `core.OpenTargets` loads every stored target and checks it again (canonical path unchanged, then the session admission check). A target that fails is marked unavailable with the reason; `Resolve` refuses it with `ErrTargetUnavailable`; nothing is removed from the file. Registering the same path again re-admits it.
- **Recording.** `Register` writes the record before the target becomes usable; a target that cannot be recorded is not kept.
- **Status.** The health reply gains optional `sessions`, `sessions_reason` and `targets` fields (protocol version unchanged; an older Core omits them). `sb status` prints the session state and each target as ready or unavailable with its reason. `sb serve` prints unavailable targets at startup.
- **Test fix.** `TestRunStopsWhenPermissionRevoked` could hang under `-race`: the recheck already running could see the change and stop the watcher, so the next unbuffered tick had no receiver. The test now proves the first recheck finished before changing anything, and the last tick gives up once the run is stopped. Test-only; `Runner` is unchanged.
- **Not built.** There is no IPC or CLI command to register a target yet; targets come from the file or from `Register` in code.

Evidence kinds, kept separate:
- Unit: `go test ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `python3 tests/validate_docs.py`.
- Race: inside the Freedesktop SDK flatpak, `-race -count=3` on core, healthipc, cmd/sb, staging and journal; no DATA RACE reports, all pass.
- Host smoke: a real `sb serve` with a temporary `SWITCHBOARD_HOME` holding one existing and one missing target; serve reported the missing one as unavailable and `sb status` showed "1 ready, 1 unavailable". No new sandbox enforcement is claimed.

## Target commands — 2026-12-16

Branch `impl/target-commands`, from `impl/target-registry` d43d985. Nothing is merged to `main`.

Owner decision, 2026-12-16: targets are registered through Core, over the existing Core socket, and only for the owner's own user account (the same peer-credential check as health). Session agents never get this socket.

- **Request.** The Core socket accepts a `target.add` action with `request_id`, `idempotency_key`, `project`, `target` and `path`. All are required; IDs are limited to 128 bytes; unknown fields are refused for every action. Requests may now be up to 16 KiB. The reply echoes `request_id` and carries the added target. Health replies also echo `request_id` when one is sent. Protocol version unchanged.
- **Idempotency.** The key is required, following draft 0.1, but Core keeps no key table yet. A repeat is still safe: the same project, target and folder is a no-op, and another folder under that name is refused.
- **Core.** `sb serve` passes each add to `Targets.Register`: folder checks, then the record is written, then the target is usable. With no registry, every add is refused with the reason sessions are blocked.
- **CLI.** `sb target add <project> <target> <folder>` makes the folder absolute (without following symlinks, so Core refuses one rather than guessing) and prints the result. `sb target list` prints the targets from the health reply. Neither creates or changes the home. An older Core gets advice to restart it.
- **Not built.** No `target.remove`, no idempotency-key table, no session capabilities on this socket.

Evidence kinds, kept separate:
- Unit: `go test ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `python3 tests/validate_docs.py`. New tests cover the request checks, the round trip, a missing handler, an older Core, CLI usage and output, and a conflict.
- Race: inside the Freedesktop SDK flatpak, `-race -count=3` on healthipc, cmd/sb and core; no DATA RACE reports, all pass.
- Host smoke: a real `sb serve` with a temporary `SWITCHBOARD_HOME`. `sb target add` of a plain folder registered it (absolute and relative path); a second folder under the same name and a Git project were refused with exit 1; `sb target list` and `sb status` showed "1 ready, 0 unavailable"; `projects/demo/targets.json` was written with mode 0600. No new sandbox enforcement is claimed.

## Run command — 2026-12-16

Branch `impl/run-command`, from `impl/target-commands` cfd153f. Nothing is merged to `main`.

Owner decision, 2026-12-16: typing `sb run <project> <target> --profile <name> -- <command>` over the owner-only Core socket counts as approval for that one run. Core creates a session and a one-use grant for exactly that target and profile, in memory only and gone when Core restarts. The run record is still saved. The full approval process stays open.

- **Core.** `OwnerRuns.Run` (linux/amd64) requires an idempotency key (the last 1024 used keys are kept in memory and refused again), refuses when sessions are blocked, checks the profile, refuses a program that is not an absolute clean path before anything is recorded, resolves the target, then moves the lifecycle through resolved, prepared and running. It adds an in-memory session and an exact `sandbox.run` grant bound to the run configuration digest, runs through the existing `Runner` (1 s recheck, disk watcher), then revokes the grant and removes the session. Other platforms refuse with the sessions-blocked reason.
- **Socket.** New `run.start` action; output streams back as NDJSON frames (≤32 KiB base64 each) and ends with one result frame. Closing the connection cancels the run; Core still saves the record. `target.add` refuses `profile`/`command` fields. `Serve` now waits for open handlers before returning.
- **CLI.** `sb run` streams stdout/stderr, then prints the run ID, enforcement level with reasons, any disk-limit stop and where changes are kept for review (never applied). It says "the command did not start" when the sandbox never started. Exit code: the command's, 128+signal, 1 on refusal or failure, 2 for usage, 130 on Ctrl-C.
- **Not built.** Approval requests, reviewer UI, durable grants, other-user refusal test. Snapshot limits (100000 entries, 1 GiB) are interim.

Evidence kinds, kept separate:
- Unit: `go test ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `python3 tests/validate_docs.py`. New tests cover key reuse, refusals (blocked, unknown target or profile, relative program) leaving no state, grant revoked and session removed after the run, request checks, streaming, disconnect cancel, older Core, CLI parsing, exit codes and summary wording.
- Race: inside the Freedesktop SDK flatpak, `-race -count=3` on core, healthipc and cmd/sb; no DATA RACE reports, all pass (run twice, before and after the smoke fixes).
- Host smoke: a real `sb serve` with a temporary `SWITCHBOARD_HOME` and target folder. A standard run streamed stdout and stderr and exited 4, labelled partly-enforced (disk limits polled); the target file was unchanged and the changes were kept for review. A read-only run read the target and exited 0, enforced; its write did not reach the target. A self-sent TERM gave exit 143. A standard run on a disk below the 50 GiB floor was refused: "the command did not start", not-enforced, exit 1. Ctrl-C during a run gave exit 130, the sandboxed process was gone and the record was saved as ended. A relative program was refused before any record. Smoke found two bugs, both fixed with tests: a relative program was only refused by the launcher after a record existed, and a run that never started was summarised as "exit code 0".

## Review and apply — 2026-12-16

Branch `impl/review-apply`, from `impl/run-command` 7181ee9. Nothing is merged to `main`.

Owner decisions, 2026-12-16: `sb review <run-id>` shows a run's kept changes and a short digest; `sb apply <run-id> <digest>` over the owner-only Core socket is the approval of exactly that sealed submission, refused if the digest no longer matches. Plain-file targets only; Git targets are refused for now. The submission's actor is `run:<run-id>`, the reviewer `uid:<uid>`.

- **Staging.** `Inspect` seals a changes folder and also returns the originals that changed since the run (stale paths). `RecordedApply` reads an earlier apply of the same submission from the journal.
- **Core.** `Reviews.Review` and `Reviews.Apply` (linux/amd64). Apply checks the digest form (12 to 64 lowercase hex), seals the run's changes again, returns any recorded apply unchanged, refuses Git targets and stale originals, requires the typed digest to be a prefix of the full one, approves for one minute and calls the existing `staging.Apply` (journal, lock, evidence copies). Unknown runs, runs without kept changes and runs kept in another work folder are refused with the reason.
- **Socket.** New `run.review` and `run.apply` actions, 5 min deadline; other fields refused; an older Core is reported as needing a restart.
- **CLI.** `sb review` lists the changes, total, stale originals or Git refusal, and the exact `sb apply` command; an applied run shows the recorded outcome. `sb apply` prints changes written, stale and kept paths and the evidence folder; a repeat says nothing was written now.
- **Not built.** Git targets, interrupted-apply recovery in Core, partial acceptance, rejected-changes retention, reviewer other than the owner.

Evidence kinds, kept separate:
- Unit: `go test -count=1 ./...`, gofmt, `go vet ./...`, `GOARCH=arm64 go vet ./internal/... ./cmd/...`, `python3 tests/validate_docs.py`. New tests cover inspect stale paths, recorded apply (applied, stale, pending), Core review and apply (wrong, short and stale digests, Git refusal, replay, unknown run), socket validation (11 cases), round trip, outcome alongside an error, unavailable review, CLI usage, wording and a CLI-through-Core apply.
- Race: inside the Freedesktop SDK flatpak, `-race -count=3` on core, staging, healthipc and cmd/sb; no DATA RACE reports, all pass.
- Host smoke: a real `sb serve` with a temporary `SWITCHBOARD_HOME`, a target under `/tmp` and a temporary work folder. A standard run modified, deleted, added and renamed files; `sb review` listed all four, including the deletion from a real overlay. A wrong digest and a short digest were refused and the target was unchanged. The right digest applied 4 of 4 changes; evidence (step log, copies of replaced files) was written mode 0700/0600. A repeat apply wrote nothing and showed the recorded result; review then showed "Already applied". A second run, with a target file edited on the host afterwards, was shown as "Cannot apply: these originals changed" and apply was refused; the host edit stayed. Unknown and not-started runs were refused. Smoke found one wording issue, fixed with a test: an applied run was shown as "No changes kept".
- Placement note: a target or work folder inside a hidden home entry (such as `~/.cache`) is refused by the launcher, so smoke targets must live elsewhere.

## December 17 · M2 reference trials and shared asset review

The [M2 handoff](../handoffs/2026-12-17-m2-referenced-assets.md) tracks explicit non-Git text capture, identity, matching, moves and copies, package evidence, search, registry replay and isolated SQLite trials on impl/m2-referenced-assets. The Latitude 7420 is the confirmed target. Driver selection remains open.

The owner chose one review with separate checks per affected project. A configured Core review service exercises this path through staging for a whole submission modifying one shared text file. Tests supply policy decisions and temporary originals. Production startup still lacks an authoritative project policy source and durable registry. The standard service remains on its existing plain-file path. M2 remains open.

### December 17 · ADR-0018 accepted and manifest checks connected

The owner approved one strict JSON declaration in each private project registry folder. See the [manifest contract](../docs/interfaces/project-manifest.md) and [accepted decision](../decisions/accepted/ADR-0018-project-manifest-json.md). `sb check` validates declarations. Configured shared review exercises the real file-backed project policy and a temporary registry. Production `sb serve` guards declared asset roots against ordinary apply while durable registry integration is pending. Existing target-only projects retain ordinary review. No manifest migration ran.

### December 17 · ADR-0020 accepted provisionally

The owner approved [WAL with FULL synchronization](../decisions/accepted/ADR-0020-sqlite-wal-full-durability.md) on supported local storage. The isolated registry trials now use a single writer and bounded readers, per-connection configuration checks, passive checkpoints and SQLite snapshots with restore drills. The [implementation profile](../docs/specifications/sqlite-implementation-profile.md) records the ID encoding comparison. Production driver selection, migration 1 and Latitude durability evidence remain open.

## 2026-12-17 — Seven-part architecture review, V1 execution reset (documentation only)

Owner explicitly approved all proposed directions/principles and laptop self-hosting standard. ADR-0030–0040 now consolidated in [foundational principles](../docs/vision/foundational-principles.md), [integrated roadmap](../docs/implementation/roadmap.md), [task breakdown](../docs/implementation/milestone-task-breakdown.md), [acceptance matrix](../docs/testing/acceptance-matrix.md) and [handoff](../handoffs/2026-12-17-integrated-local-librarian.md). Preserve prior evidence; no code, implementation test, hardware installation or release claim. Next: Cycle 0 actual local branch/reuse inventory, target benchmark planning and first small integrated task. Docs branch base verified against remote impl/run-command at 7181ee98554335a96919744dff8c4e8a3a03f86f; check current local repo before task integration. C0–C5 delivery supersedes prior complete-subsystem sequencing. Main remains untouched.

## 2026-12-17 — Cycle 0 underway

[Foundation inventory and first slice](../handoffs/2026-12-17-cycle-0-foundations.md) reconciles ADR-0030–0040 with existing work. Local recovery and portable trial smoke passed on Galileo. Latitude evidence, storage and permission contract review, and integrated preview acceptance remain open.

Owner update — testing and implementation paused pending Latitude 7420 delivery. Resume directly on Ubuntu with KDE Plasma using the [workspace transfer and restart notes](../handoffs/2026-12-17-cycle-0-foundations.md#owner-update--resume-on-the-latitude).

## 2026-12-18 — Hardware-independent work resumed

Owner authorized continued preparation before delivery. [Internal reference search and inspection](../handoffs/2026-12-18-reference-retrieval.md) exercise a limited Cycle 1 path while Cycle 0 target gates remain open. Public retrieval permissions await owner review.

## 2026-12-18 — Combined read consent approved

[ADR-0042](../decisions/accepted/ADR-0042-reference-retrieval-permissions.md) resolves the preceding permission question. [Owner socket trial](../handoffs/2026-12-18-read-consent.md) exercises retrieval with server-supplied authority. Production activation remains pending trusted owner session and registry wiring.

## 2026-12-18 — Synthetic Library window and owner sessions

[Rehearsal and evidence](../handoffs/2026-12-18-owner-window.md) cover process-local consent, revocation, verified staged text, isolated FTS5 rebuilding and simulated Librarian checks. The [managed import proposal](../docs/implementation/cycle-1-managed-intake.md) awaits review. Real knowledge and Latitude trials remain separate.

## 2026-12-18 — Managed storage direction approved

[ADR-0043](../decisions/accepted/ADR-0043-managed-library-storage.md) resolves the storage approach. [Managed intake rehearsal](../handoffs/2026-12-18-managed-intake.md) adds verified no-replace copies, permission-filtered duplicate trials, journal review and a preview step. Real-file import permissions remain open.

## 2026-12-18 — One-time import approval and desktop rehearsal

[ADR-0044](../decisions/accepted/ADR-0044-one-time-managed-import.md) resolves one-time import consent. The [Galileo desktop shortcut](../handoffs/2026-12-18-desktop-preview.md) launches a temporary offline window with bundled project snapshots. It does not use a live Library.

## 2026-12-18 — Owner chooser and session switch

[Desktop preview update](../handoffs/2026-12-18-chooser.md) binds one-time confirmation to the selected source and current managed destination. The KDE preview remains temporary and limited to bundled documents. Persistent discovery and the Latitude gates remain open.

## 2026-12-18 — Independent Library recovery

[Recovery trial](../handoffs/2026-12-18-library-recovery.md) verifies four related artifacts in a separate process and adds the drill to the portable Latitude kit. Journal lookups leave missing files and permissions unchanged. Persistent discovery remains unapproved.

## 2026-12-18 — Persistent discovery approved

[ADR-0045](../decisions/accepted/ADR-0045-persistent-managed-discovery.md) resolves the previous discovery question. The [bundled KDE preview](../handoffs/2026-12-18-persistent-preview.md) remembers imported sample documents across restarts. Read consent remains session-specific. Real-file and Latitude gates remain open.

## 2026-12-18 — Saved document checks and interruption trials

[Document checks](../handoffs/2026-12-18-document-check.md) now distinguish changed and missing saved copies after read consent. The bundled preview pauses new imports on inconsistent evidence. The next authority decision concerns explicit registration of externally edited revisions.

## 2026-12-18 — External edit review

ADR-0046 implemented in Core and the bundled desktop rehearsal. Changed files can be reviewed and registered under the same asset. Earlier read sessions and revision-bound results lose validity. Reopen for fresh consent. See [revision handoff](../handoffs/2026-12-18-revision-review.md) for evidence and remaining limits.

## 2026-12-18 — Disaster recovery coverage

[ADR-0047](../decisions/accepted/ADR-0047-disaster-recovery-and-file-history.md) separates disaster snapshots from per-file version retention. Checked archives, independent recovery of two documents and a decision, and preview storage estimates are exercised on disposable data. See [coverage handoff](../handoffs/2026-12-18-coverage.md). Live backup and history remain unconfigured.

## 2026-12-18 — Independent key recovery rehearsal

[ADR-0048](../decisions/accepted/ADR-0048-external-recovery-media.md) selects an encrypted external SSD with a separately held recovery key. The disposable recovery test exercises authenticated archive encryption with a trial dependency and synthetic keys. See [encrypted recovery handoff](../handoffs/2026-12-18-encrypted-recovery.md). Real media, durable key custody and live backup remain unconfigured.

## 2026-12-18 — First Cycle 2 rehearsal

The bundled preview offers Concepts, Evidence and Compare under session-specific reads. Isolated relational prototypes and a fake passage selector exercise early C2.1–C2.5 work. See the [concept handoff](../handoffs/2026-12-18-concepts.md) and [persistence decision](../decisions/accepted/ADR-0049-concept-evidence.md). Cycle 1 deployment gates and the Cycle 2 local model demonstration remain open.

## 2026-12-18 — Opt-in concept retention and review

[ADR-0049](../decisions/accepted/ADR-0049-concept-evidence.md) accepted. The [Concept Lab handoff](../handoffs/2026-12-18-concept-lab.md) records isolated schema upgrade, snapshot recovery, revision-specific save, correction and forget testing. The existing desktop catalog remains unchanged.

## 2026-12-18 — Browser interface experiment

Owner direction is to make first use intuitive and keep interaction design open to experimentation. [Browser handoff](../handoffs/2026-12-18-library-browser.md) records the replaceable Concept Lab browser, read-only viewer and classic fallback. No toolkit, navigation model or taxonomy decision is implied.

## 2026-12-18 — Linked details and scoped search

The [browser actions handoff](../handoffs/2026-12-18-browser-actions.md) records clickable project, tag and location links, search fields and scopes, direct opening, new items, verified copy import and a stable navigation frame. The new operations are isolated Concept Lab features. The two-sentence AI details summary is recorded for future local-model work.

## 2026-12-18 — Desktop artwork and recovery

The [visual identity handoff](../handoffs/2026-12-18-visual-identity.md) covers the owner’s icon, shared serif theme, refreshed launchers, encrypted organization recovery tests and a prototype for cited highlights.

## 2026-12-18 — Cited reader excerpts

The [reader handoff](../handoffs/2026-12-18-reader-excerpts.md) covers the first two qualifying source sentences, clickable line numbers and freshness checks in Concept Lab.

## 2026-12-18 — Single-click Librarian summaries

The [preview summary handoff](../handoffs/2026-12-18-preview-summaries.md) describes owner-visible import summaries, revision binding, storage and recovery checks in the isolated Concept Lab.

## 2026-12-18 — Correct and hide preview summaries

The [summary controls handoff](../handoffs/2026-12-18-summary-controls.md) covers editing, reversible hiding, independent scrolling and recovery of owner wording in Concept Lab.

## 2026-12-18 — Interrupted summary recovery

The [summary retry handoff](../handoffs/2026-12-18-summary-retry.md) records first-save retries, preserving prior wording and visibility, damaged journal handling and the updated offline Latitude kit.

## 2026-12-18 — Topic search and adapter conformance

The [topic search handoff](../handoffs/2026-12-18-topic-search.md) records scoped alias and summary search, evidence navigation, cancellable foreground scans and a local selector trial with simulated runtimes. [ADR-0050](../decisions/accepted/ADR-0050-concept-lab-kate.md) awaits the owner's native launch decision.

## 2026-12-19 — Confirmed Kate editing in Concept Lab

[ADR-0050](../decisions/accepted/ADR-0050-concept-lab-kate.md) accepted. The [native editing handoff](../handoffs/2026-12-19-kate-launch.md) records the browser integration, real virtual-desktop saves, revision review and post-shutdown recovery checks. Only the tested host editor build is enabled.

## 2026-12-19 — Revision refresh and target trial preparation

The [refresh handoff](../handoffs/2026-12-19-refresh-and-trials.md) covers stale summary status, consent-based refresh, synthetic selector checks and six same-disk encrypted recovery rehearsals. Real Latitude model and independent external SSD trials remain open.

## 2026-12-19 — First real local selector

The [Qwen trial](../handoffs/2026-12-19-qwen-trial.md) exercised verified Qwen3-4B-Instruct-2507 Q4_K_M and llama.cpp on synthetic evidence on the Steam Deck. The final prompt passed four development cases after tuning. Independent quality checks and Latitude measurements remain open.

## 2026-12-19 — Ask Librarian in Concept Lab

The [disposable browser trial](../handoffs/2026-12-19-ask-librarian.md) adds opt-in local Qwen evidence selection, cited highlights, two-source questions, suggested tags and shared mentions. The reader verifies both revisions and reuses validated choices during the session. Independent quality and Latitude isolation checks remain open.

## 2026-12-19 — Questions beyond seed topics

[Keyword questions](../handoffs/2026-12-19-keyword-questions.md) extend the authorized Concept Lab reader to unclassified lines. Verified both deterministic and local Qwen paths, including repeated queries and second-source citation navigation. No additional persistent knowledge or permissions.

## 2026-12-19 — Reviewed highlights

[Reviewed highlights](../handoffs/2026-12-19-reviewed-highlights.md) let the reader edit and approve a single-document highlight as a searchable summary. The preview rechecks the source and prior summary before saving to existing revision history.
