# Decision register

**Status:** Current summary. Detailed reasoning is in `decisions/accepted/`; unresolved recommendations are in `decisions/proposed/`. Acceptance is a product/architecture decision, not proof of implementation.

## Accepted
- `TBOHell/switchboard-workspace` is the only active Switchboard repository; existing repos remain untouched.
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
- Repository Manager handles Git; Library/Asset Registry handles non-Git assets.
- Researcher is an Agent Operations role submitting sourced Research Packages.
- Roles and adapters are independent; Switchboard is agent-agnostic.
- Every managed session has a local session-scoped enforcement boundary; local managed processes execute inside it.
- Agent Director begins as curated, read-only, versioned projection.
- Projection-only external agents are Switchboard-aware, not fully managed.
- Agent output passes through Staging and Review.
- No built-in remote desktop, remote execution, multi-device editing or network file synchronization.
- Agent/tool/conversation state, provenance and acceptance must be observable and recoverable.

## Proposed technical baselines — not yet owner-approved
- JSON as canonical project manifest; see proposed ADR-0018.
- Benchmark mattn/go-sqlite3 and modernc.org/sqlite first; see proposed ADR-0019.
- WAL with FULL synchronous durability for authoritative records; see proposed ADR-0020.
- Managed-session conversation capture/deletion lifecycle; see proposed ADR-0021.
- Local-first backup policy; see proposed ADR-0022.
- Rootless Podman then Bubblewrap evaluation; see proposed ADR-0023.
- Clarify remote-provider assurance labels: local connector/tools can be sandboxed; remote inference cannot be enclosed by local OS sandbox; see proposed ADR-0024.
- One Local Core SQLite database initially, with one coordinated writer queue and bounded concurrent readers.
- UUIDv7 text IDs and UTC Unix-microsecond integer timestamps are candidates, not accepted.
- Project declaration and runtime observation are separate records.
- Submission artifacts are immutable once submitted; changed content creates a new submission version.
- Managed agent sessions use explicit Requested-to-terminal state machine and never auto-resume after interruption.
- Relational table map is a design proposal, not migration-ready DDL.

## Open/evidence-dependent
Project manifest filename/location and owner approval; concrete Knowledge API result payloads and transport; adapter streaming/backpressure; permission selector syntax/UX; Research Package/projection compatibility; staging validators/apply recovery; conversation retention/deletion approval; relational schema/migrations; backup destination/retention/RPO/RTO; SQLite driver/tuning; sandbox backend; native app isolation; remote provider assurance wording; GUI toolkit; large binary retention; local model utility; Git credential broker; exact CLI/API surface.

## Status meanings
- **Accepted:** owner-approved direction; implementation may be pending.
- **Proposed:** technical recommendation awaiting review.
- **Open:** choice/evidence required.
- **Implemented:** code exists.
- **Verified:** behavior demonstrated with retained evidence on declared environment.
- **Superseded:** historical decision replaced by a later accepted ADR.
