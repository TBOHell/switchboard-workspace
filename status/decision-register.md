# Decision register

**Status:** Current summary. Detailed reasoning is in `decisions/accepted/`.

## Accepted
- `TBOHell/switchboard-workspace` is the only active Switchboard repository; existing repos remain untouched.
- Local Core operates independently of Network Gateway.
- Application is primary, Workspace second, Headless third over one core.
- Linux is first platform; Go is core language.
- SQLite selected; FTS5 initial full-text search; Go driver awaits benchmark.
- System name is Knowledge Engine; its conceptual model is a human library.
- Asset Library remains distinct from Knowledge Engine library metaphor.
- Authority is declared per project and information type.
- Git-native projects retain normal workflows and active remotes under policy.
- Fetch-on-entry when policy/network allows; fetch never integrates or alters working files.
- Asset Registry owns one canonical asset ID; multiple projects reference it.
- Repository Manager handles Git; Library/Asset Registry handles non-Git assets.
- Researcher is an Agent Operations role submitting sourced Research Packages.
- Roles and adapters are independent; Switchboard is agent-agnostic.
- Every managed agent session is isolated by default, including read-only.
- Rootless Podman is first container candidate; Bubblewrap lightweight candidate; backend awaits G1.
- Agent Director begins as curated, read-only, versioned projection.
- Projection-only external agents are Switchboard-aware, not fully managed.
- Agent output passes through Staging and Review.
- Network denied by default; Gateway is controlled route where technically enforceable.
- No built-in remote desktop, remote execution, multi-device editing or network file synchronization.
- Agent/tool/conversation state, provenance and acceptance must be observable and recoverable.

## Open/evidence-dependent
Project manifest/schema; Knowledge API contract/versioning; permission policy/approval token; Research Package schema; projection manifest/transport; staging artifact lifecycle; backup policy; conversation lifecycle; SQLite driver/settings; sandbox backend; GUI toolkit; large binary retention; local model utility; Git credential broker; exact Repository Manager command/API.

## Status meanings
- **Accepted:** owner-approved direction; implementation may be pending.
- **Open:** decision/schema/evidence required.
- **Proposed:** not binding.
- **Superseded:** history only.
- **Implemented:** code exists and passes relevant tests.
- **Verified:** behavior demonstrated with retained evidence on target environment.
