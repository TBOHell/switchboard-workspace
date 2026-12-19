# Decision register

**Status:** Current summary. Detailed rationale is in decisions/accepted/; recommendations awaiting owner review are in decisions/proposed/. Acceptance is a product/architecture decision, not proof of implementation.

## Accepted
- [ADR-0050](../decisions/accepted/ADR-0050-concept-lab-kate.md) authorizes a separate, one-use owner confirmation for Kate in Concept Lab (2026-12-19).
- [ADR-0049](../decisions/accepted/ADR-0049-concept-evidence.md) allows explicit revision-specific concept retention and review events (owner, 2026-12-18). Installed catalog changes remain separate.
- [ADR-0048](../decisions/accepted/ADR-0048-external-recovery-media.md) selects an encrypted external SSD and independent owner custody of the recovery key (2026-12-18).
- [ADR-0047](../decisions/accepted/ADR-0047-disaster-recovery-and-file-history.md) requires whole knowledge base recovery, optional per-file history and visible storage usage (owner, 2026-12-18).
- [ADR-0046](../decisions/accepted/ADR-0046-managed-external-revisions.md) permits one confirmed external edit registration for a single-project managed text asset (owner, 2026-12-18).
- [ADR-0045](../decisions/accepted/ADR-0045-persistent-managed-discovery.md) approves persistent managed document discovery with current project authority, completed receipts and separate read consent (owner, 2026-12-18).
- [ADR-0044](../decisions/accepted/ADR-0044-one-time-managed-import.md) authorizes preview on selection and one confirmed copy and registration, with separate read consent (owner, 2026-12-18).
- [ADR-0043](../decisions/accepted/ADR-0043-managed-library-storage.md) adopts a dedicated ordinary-file Library, verified copy, source retention, explicit duplicate review and recoverable imports (owner, 2026-12-18).
- [ADR-0042](../decisions/accepted/ADR-0042-reference-retrieval-permissions.md) requires one combined consent and three exact read checks for reference retrieval (owner, 2026-12-18).
- **All seven architecture reviews and self-hosting standard — explicit owner approval 2026-12-17.** ADR-0031 Progressive Knowledge Enrichment is the main principle; ADR-0032 persistent intelligence/selective inference (required model-independent role), ADR-0033 continuous resource-aware stewardship (maintenance and autonomous exploration), ADR-0034 continuous contextual memory (all supporting principles), ADR-0035 accessible complexity, ADR-0036 usability through continuous practical development, ADR-0037 one Core/multiple interfaces, ADR-0038 unified foundations/progressive capability, ADR-0039 knowledge-centered product integrity and V1 scope, ADR-0040 self-hosting through practical use. See [foundational principles](../docs/vision/foundational-principles.md) and [integrated roadmap](../docs/implementation/roadmap.md). Accepted direction is not implementation evidence.
- **Knowledge-first product core (ADR-0030, owner accepted 2026-12-17):** the Knowledge Engine/Store and Local AI Librarian are Switchboard's highest product priority. M2 Library/Asset Registry, M3 Knowledge Engine and M3.5 Local AI Librarian are delivered jointly with early graphical interface through the integrated V1 cycles; earlier serial wording superseded. Existing M1 Agent Operations work is retained as supporting infrastructure and bounded so it does not displace this work. Core Librarian duties use local inference and the Knowledge API and do not depend on the Network Gateway. This is product direction, not an implementation-completion claim.
- [ADR-0041](../decisions/accepted/ADR-0041-internal-identifiers-and-time.md) sets UUIDv7 as 16-byte database keys and UTC Unix microseconds as integers for new recorded instants (owner, 2026-12-17). Existing external IDs and manifest encodings remain stable.
- [ADR-0020](../decisions/accepted/ADR-0020-sqlite-wal-full-durability.md) establishes WAL on supported local storage, one coordinated writer, bounded readers and FULL synchronous durability for authoritative data (owner, 2026-12-17). Verify connection settings and checkpoint behavior. Target tests and driver selection remain open.
- [ADR-0018](../decisions/accepted/ADR-0018-project-manifest-json.md) approves one strict versioned JSON manifest per project at `$SWITCHBOARD_HOME/projects/<project-id>/project.json` (owner, 2026-12-17). Shared changes require explicit owner rights for the exact asset in every affected project. Missing or conflicting authority denies the change. Human records stay in Markdown.
- Managed sessions run under Bubblewrap in a transient systemd user scope; io_uring is blocked; the reviewed seccomp allow list is the starting filter; supersedes the ADR-0023 evaluation proposal (ADR-0028). The launcher, the filter loader and the profile wiring are implemented in `internal/sandbox` with host evidence on the drill host; Core starts the sandbox at serve (owner, 2026-12-15, below). Flatpak GUI apps stay outside the agent sandbox, labelled Partly enforced (owner, 2026-12-15); for agent-operated apps only, the launcher may mount a system Flatpak app's own files folder read-only, never `flatpak run` (owner, 2026-12-15, ADR-0029). RLIMIT_MEMLOCK is 64 KiB soft and hard (owner, 2026-12-15). Work folders will be copy-on-write overlays: RAM changes for read-only, research and high-risk sessions, disk changes for standard sessions; agents never write originals; the work folder is `~/Switchboard/work`, each standard session's changes are capped at 2 GiB, and below 50 GiB free disk new disk sessions are refused and running ones paused (owner, 2026-12-15; launcher overlay mounts built; profiles switched with standard refused until the disk watcher exists (owner, 2026-12-15); per-session folders and cleanup built on `impl/profile-overlays`; a polling watcher, labelled Partly enforced, built on the same branch; standard sessions wired to both, a breach ends the session and keeps its changes for review (owner, 2026-12-15, "keep building until you need my input")). `/opt`, `/srv`, `/mnt` and `/media` stay allowed as read-only mount sources; `/run/media` stays refused with `/run` (owner, 2026-12-15). Apply path (owner, 2026-12-15; not built): the work folder is its own setting, checked not to overlap Switchboard storage or any original; whole-submission acceptance first; Git projects apply as a commit on a task branch through the Repository Manager and changes under `.git` are refused; rejected changes folders are kept 7 days and count against the 50 GiB floor (refined below). The research profile gets a short fixed read-only list of `/etc` files for DNS and certificates (owner, 2026-12-15).
- Core starts the sandbox and the work folder (owner, 2026-12-15, all three recommendations accepted): (1) at serve, after the instance lock, Core runs `home.EnsureWork` against the Switchboard home and the registered originals, sets `Launcher.WorkFolder`, then runs `Startup`; a failure blocks agent sessions only and Core keeps running (built on `impl/profile-overlays`). (2) After a disk breach the session ends and its changes are kept; there is no resume or thaw. (3) Retention is 7 days, ask first: changes folders that were applied or discarded are deleted after 7 days; unreviewed changes are never deleted without asking and go on a cleanup list (not built).
- Agent-operated application instances (first case: a headless browser) reuse Tool Chest, Sandbox Manager, ADR-0025 grants and staging; one instance per session, separate from the agent, throwaway profile, pipe control channel, no new component yet. Owner decisions 2026-12-15: read-only mount of a system Flatpak app's own files folder (never `flatpak run`; amends ADR-0028 item 7 for agent-operated apps only), `--no-sandbox` for local pages labelled Partly enforced, open web waits for the Gateway, a Gateway browsing route type (docs only), narrow broker operations not raw CDP, a Tool Chest operator field, visible instances deferred (ADR-0029). Not built yet.
- Handoff artifact reviews are immutable and first-writer-wins per staging submission ID; exact retries are idempotent, conflicting reviews fail, and declined receipt does not block separate authorized artifact review (ADR-0027).
- TBOHell/switchboard-workspace is the only active Switchboard repository; existing repos remain untouched.
- One authoritative Local Core/Knowledge Store per Switchboard home; multiple interfaces use the same authority.
- Project authority is declared per information type; originals are not forced into one physical folder.
- Local Core operates independently of Network Gateway.
- Complete local operability is required during internet/LAN outage.
- Network is disabled by default; grants name component, destination, purpose, operation/direction and data class.
- Application is primary, Workspace second, Headless third over one core.
- Linux is first platform; Go is core language.
- SQLite selected; FTS5 initial full-text search; Go driver awaits benchmark.
- System name is Knowledge Engine; its conceptual model is a human library.
- Asset Library remains distinct from Knowledge Engine library metaphor.
- Git-native projects retain normal workflows and active remotes under policy.
- Fetch-on-entry when policy/network allows; fetch never integrates or alters working files.
- Asset Registry owns one canonical asset ID; multiple projects reference it.
- Shared asset changes use one consolidated owner review listing every affected project (owner, 2026-12-17). Each project must independently authorize the change. A grant in one project cannot authorize another. Changed scope, content or permission evidence requires fresh review. See [M2 handoff](../handoffs/2026-12-17-m2-referenced-assets.md) for implementation limits.
- Repository Manager handles Git; Library/Asset Registry handles non-Git assets.
- Researcher is an Agent Operations role submitting sourced Research Packages.
- Roles and adapters are independent; Switchboard is agent-agnostic.
- Permission authorization is default-deny and scoped to one managed session, project, exact resource and exact operation; roles/adapters/capability levels confer no authority (ADR-0025).
- Task worktree creation/removal use separate Git operations bound to an exact repository and a digest of the canonical worktree path, branch and full base commit; commit/push/integration remain separate (ADR-0026).
- Every managed session has a local session-scoped enforcement boundary; local managed processes execute inside it.
- Agent Director begins as curated, read-only, versioned projection.
- Projection-only external agents are Switchboard-aware, not fully managed.
- Agent output passes through Staging and Review.
- No built-in remote desktop, remote execution, multi-device editing or network file synchronization.
- Agent/tool/conversation state, provenance and acceptance must be observable and recoverable.

## Proposed technical baselines — not yet owner-approved
- Benchmark mattn/go-sqlite3 and modernc.org/sqlite first; see ADR-0019.
- Managed-session conversation capture/deletion lifecycle; see ADR-0021.
- Local-first backup policy with user-selected destinations and no cloud default; see ADR-0022.
- Remote inference is external and not locally sandboxed; local connector/egress is separately controlled; see ADR-0024.
- Local API draft: Unix domain sockets + NDJSON; separate session-scoped broker endpoint for managed adapters/tools.
- Permission selectors are typed objects; deny-wins restrictive intersection; approval is separate from permission.
- Multi-file assets are one logical asset with immutable member manifests and explicit completeness evidence.
- Package digest is mandatory; signature verification and trust-root policy are proposed.
- CLI command map uses shared Local Core operations; exact flags/aliases remain open.
- One Local Core database initially. Database layout remains proposed. ADR-0020 covers writer and reader coordination.
- Project declaration and runtime observation are separate records.
- Submission artifacts are immutable once submitted; changed content creates a new submission version.
- Managed agent sessions use explicit Requested-to-terminal state machine and never auto-resume after interruption.
- The remaining relational table map is proposed. Migration 1 covers the asset registration history and schema ledger.
- Run records live in an interim file store under `staging/runs` behind the `RunStore` interface pending driver selection (ADR-0019) and production migration (owner approved 2026-12-15).
- Core run targets are kept in a persistent registry, one `projects/<project-id>/targets.json` per project in the ADR-0018 project folder (owner approved 2026-12-15). At startup, each stored target is checked again; a target that fails is shown as unavailable with the reason, and nothing is removed. The full project manifest may take this file over later. Targets are registered through Core over the existing Core socket (`target.add`, `sb target add`), accepted only from the owner's own user account; session agents never get this socket (owner approved 2026-12-16).
- Typing `sb run <project> <target> --profile <name> -- <command>` over the owner-only Core socket counts as approval for that one run. Core creates a session and a one-use grant for exactly that target and profile (the run configuration digest of the target path and profile), kept in memory only and gone when Core restarts; the run record is still saved. The full approval process stays open for later (owner approved 2026-12-16).
- A run's kept changes are applied with `sb review <run-id>` then `sb apply <run-id> <digest>` over the owner-only Core socket. Typing the digest `sb review` printed is the approval of exactly that sealed submission; Core refuses if it no longer matches. Only plain-file targets for now; Git targets are refused. The actor of the submission is the run itself (`run:<run-id>`) and the reviewer is the owner (`uid:<uid>`), so the reviewer-is-not-actor check stays (owner approved 2026-12-16).
- A running sandbox's session and `sandbox.run` grant are rechecked every 1 s; a failed or unavailable check stops the run (owner approved 2026-12-15).
- A run stopped by revocation keeps its changes folder for review; the stop never applies or deletes them (owner approved 2026-12-15).
- Switchboard is licensed under AGPL-3.0-or-later, with no patent filing planned (ADR-0051, owner approved 2026-12-19). Contribution terms remain open.

## Open/evidence-dependent
SQLite driver/tuning and target durability evidence; conversation lifecycle approval; backup destination/retention/RPO/RTO; sandbox launcher regression drills (done in G1 drills; Go test-suite port pending) and credentialed agent runs through the Gateway (CLI startup under the filter done); remote-provider assurance approval; local API and permission/event draft 0.1 review; Research Package compatibility; Agent Director publication target/access model; staging validators/apply recovery; relational DDL/migrations; asset application package profiles/large-binary retention; repository CLI/credential broker; permission inheritance/approval UX; tool signature/trust-root design; audit retention; native app isolation (Flatpak GUI apps stay outside the agent sandbox as Partly enforced, owner 2026-12-15; other packagings untested); GUI toolkit; local model practicality.

## Status meanings
- **Accepted:** owner-approved direction; implementation may be pending.
- **Proposed:** technical recommendation awaiting review.
- **Open:** choice/evidence required.
- **Implemented:** code exists.
- **Verified:** behavior demonstrated with retained evidence on declared environment.
- **Superseded:** historical decision replaced by a later accepted ADR.
