# Open questions and evidence gates

This file tracks unresolved owner choices and evidence-dependent work only. Accepted direction is in the decision register. Detailed recommendations are in linked specifications and proposed ADRs. A draft contract is not an approved implementation contract.

## Owner decisions

1. **Project manifest — resolved.** [ADR-0018](../decisions/accepted/ADR-0018-project-manifest-json.md) accepted on 2026-12-17. Migration and compatibility remain open.
2. **SQLite durability — baseline resolved.** [ADR-0020](../decisions/accepted/ADR-0020-sqlite-wal-full-durability.md) was accepted on 2026-12-17 subject to target verification. See the evidence gates below.
3. **Conversation lifecycle — ADR-0021.** Approve visible managed-session capture by default, explicit import for external conversations, and the proposed deletion-impact/lineage/backup-expiry behavior.
4. **Backup policy — ADR-0022.** Choose destination(s), cadence, retention, encryption/key ownership, coverage, recovery point objective and recovery time objective. Cloud backup remains disabled by default.
5. **Sandbox backend — resolved.** ADR-0028 was accepted on 2026-12-14 and supersedes ADR-0023: bwrap with a systemd user scope, io_uring blocked, and the reviewed allow list with all sign-off items approved. Remaining work is evidence, listed below.
6. **Remote-provider boundary — ADR-0024.** Approve the assurance language: remote inference is outside local OS sandbox; local connector, workspace, tools, credentials and egress are locally mediated and reported separately.
7. **Draft 0.1 interface baseline.** Review local Unix-socket/NDJSON transport, typed permission targets, event delivery/backpressure and the proposed CLI command map.
8. **Agent-operated application instances — resolved.** ADR-0029 was accepted on 2026-12-15 with all proposal items and recommended directions: read-only mount of a system Flatpak app's files folder (no `flatpak run`), `--no-sandbox` for local pages labelled Partly enforced, open web after the Gateway, a Gateway browsing route type (docs only), narrow broker operations, a Tool Chest operator field, visible instances deferred.

## Evidence-dependent technical choices

- **SQLite driver:** benchmark mattn/go-sqlite3 and modernc.org/sqlite on the actual target Linux machine. ncruces remains a fallback candidate only if a portability requirement arises. Driver selection requires FTS5, integrity, concurrency, crash/restore, build and performance evidence.
- **SQLite tuning:** measure FULL/NORMAL trade-off, busy handling, WAL growth/checkpoints, filesystem locking and restore on target storage. Do not place WAL databases on network filesystems.
- **Sandbox backend:** G1 tested rootless Podman and Bubblewrap on the historical drill host (Steam Deck), not the approved Latitude 7420. Bubblewrap with a systemd user scope is accepted in [ADR-0028](../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md). Launcher-duty regression drills passed in the fifth (RLIMIT pins) and sixth (every other duty, with negative controls) follow-ups. The seventh follow-up showed the agent CLI starts under the filter, the scope limits are enforced, and a 20-minute session runs cleanly. The eighth follow-up tested the Krita Flatpak: its own sandbox escapes the launcher scope (memory cap not enforced) and allows io_uring; partial mitigations work. The owner kept Flatpak GUI apps outside the agent sandbox, labelled Partly enforced. Those checks are now ported into the Go launcher's host tests (`internal/sandbox`). Work folders will be copy-on-write overlays (RAM changes for read-only, research and high-risk; disk changes for standard; decided 2026-12-15, not built). The work folder is `~/Switchboard/work` with a 2 GiB per-session cap and a 50 GiB free-disk floor (owner, 2026-12-15). The Asset Registry spec now excludes it from cataloguing. The research profile's fixed read-only `/etc` list for DNS and certificates and the read-only Flatpak app-files mount for agent-operated apps were approved on 2026-12-15. Still needed: Core calling `Startup` and configuring writable roots, credentialed agent runs through the Gateway and host restart recovery. A VM alternative is considered only if risks remain uncontained.
- **Native application isolation:** test each actual application version and launch packaging separately; record filesystem/process/network/credential/resource enforcement. Krita 5.3.5 (Flatpak) was tested in the G1 eighth follow-up; FreeCAD and VS Code are not installed and untested.
- **Hardware profile:** benchmark source scanning, FTS5 indexing/query, package capture, conversion, concurrent agents and local model workloads.
- **Large-binary history:** decide which source revisions are snapshotted/backed up after storage and restore-cost measurements.
- **GUI toolkit:** evaluate in Cycle 0 for early minimal windowed GUI; compare Linux integration, accessibility, native launch/file dialogs, packaging and maintenance.

## Contract details still open while Phase B proceeds under explicit constraints

- **Typed run approval (interim, 2026-12-16):** `sb run` approves one run by typing it; the full approval process (approval requests, reviewer UI, durable grants) is still open. The run's change-snapshot limits (100000 entries, 1 GiB) and the in-memory set of the last 1024 used run keys are interim values to revisit with ADR-0019/0020 storage.
- **Run review and apply (interim, 2026-12-16):** `sb apply` writes a run's changes into plain-file targets only; Git targets wait for the Repository Manager commit path. A run's submission is revision 1 and is applied at most once: a recorded failed, stale or tampered outcome is final for that run (start a new run). Interrupted-apply recovery (`RecoverApply`) is not wired into Core yet. The review limits (100000 entries, 1 GiB per file and in total) are interim.
- **Research Package compatibility:** finalize package versioning, source identity/deduplication and import compatibility.
- **Agent Director targets:** choose distribution mechanism, audience/access control, retention and revocation expectations. Remote publication and remote submissions use Gateway after G2/G3.
- **Staging:** finalize validators and apply-handler contracts for each artifact type, partial acceptance, rejected-artifact retention and interrupted apply recovery. Sandbox work-folder submissions (staging-review-contract section 9) have a change-manifest reader and base check; owner decisions 2026-12-15: (a) the work folder is a separate setting, checked not to overlap Switchboard storage or any original; (b) whole-submission acceptance first; (c) Git projects apply as a commit on a task branch through the Repository Manager, changes under `.git` refused; (d) rejected changes folders kept 7 days, counted against the free-disk floor. Apply handlers, validators per artifact type and interrupted-apply recovery are still to build.
- **Relational schema:** complete remaining table definitions after migration 1. [ADR-0041](../decisions/accepted/ADR-0041-internal-identifiers-and-time.md) resolved ID and time encoding. Content-store layout, constraints and migration recovery also remain open.
- **Repository Manager:** finalize exact CLI/API names, worktree paths, credential brokerage and operation-specific approvals.
- **Permission policy:** finalize inheritance edge cases, remaining approval UX, multi-file selectors, single-use/reusable approval limits and revocation behavior (a running sandbox stops within one 1 s recheck and keeps its changes for review; owner approved 2026-12-15).
- **Tool package trust:** select signature envelope/trust-root management, key rotation/revocation and update verification. Digests are mandatory; signature validity does not mean code is safe.
- **Audit:** select retention, rotation, integrity evidence and privacy/redaction requirements.
- **Asset applications:** define package membership/save-completion profiles for actual CAD/design applications. A package cannot be complete without a stable member snapshot.
- **Conversation retention:** choose periods and backup expiry only after reviewing the deletion impact model.

## Phase A exit gate
Phase B was explicitly authorized by the owner on 2026-12-14. Remaining open decisions and evidence gates constrain only the capabilities that depend on them; they do not revoke Phase B authorization. Do not infer that a proposed contract is approved or that a passing unit test proves target-host enforcement.

## Integrated knowledge-first V1 — remaining design and evidence questions (ADR-0030–0040)

- **Local model/runtime:** benchmark candidate local models and runtimes on the actual target machine. Measure grounded answer quality, citation/locator fidelity, latency, memory, CPU/GPU use, sustained throughput, and interference with indexing/other Core work. Model size and quantization remain open until evidence is available.
- **Librarian operating policy:** define which reversible maintenance tasks may run automatically, which actions must be proposed, and which always require explicit approval. The Librarian cannot change originals, alter declared authority, erase history, or promote its own interpretations to Verified/Decided.
- **Background scheduling:** measure event-driven, on-demand and idle-time work; define budgets, backoff, pause/resume, cancellation and recovery. Do not assume the inference process must remain resident.
- **Knowledge quality:** build representative project fixtures for source linking, conflicting claims, stale/missing sources, duplicate origins, prompt injection, and decision-history continuity.
- **Local retrieval stack:** evaluate whether FTS5 is sufficient for the first usable Librarian and separately measure optional embeddings/reranking; semantic search must remain additive and must not replace exact or deterministic retrieval.
- **Model lifecycle:** define how local model files are installed, verified, updated, rolled back and kept separate from user source material; no model change should silently weaken permissions or retrieval behavior.

Additional open details: persistent concept/alias and typed-relationship schema; multidimensional view/tag taxonomy; usage/rejection evidence and safe deduplication; compatible model role/conformance contract; local incremental semantic indexing strategy; authorized event/capture and correction/deletion lineage; target resource and connection-quality thresholds; safe managed intake/migration, supported formats and stable-save policy; GUI toolkit and packaging/update/rollback. Do not treat the already approved principles (including model-required full operation, maintenance plus exploration, contextual memory, early UI and self-hosting) as unresolved.

These are research/evidence tasks, not model, runtime, autonomy, or security approvals. Record research separately; update accepted decisions only after explicit owner acceptance.
