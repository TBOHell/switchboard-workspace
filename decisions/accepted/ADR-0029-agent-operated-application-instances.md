# ADR-0029: Agent-operated application instances

**Status:** Accepted 2026-12-15 by the owner ("Your recommendations keep working"): proposal items 1–9 approved, open questions decided as recorded under *Owner decisions*. Acceptance records the decision only; nothing below is enforced until it is built and tested.  
**Related:** ADR-0011, ADR-0012, ADR-0017, ADR-0025, ADR-0028, [Tool Chest contract](../../docs/specifications/tool-chest-contract.md), [Sandbox Manager](../../docs/specifications/sandbox-manager.md), [Network Gateway](../../docs/specifications/network-gateway.md), [Staging and Review contract](../../docs/specifications/staging-review-contract.md), [Local API wire protocol](../../docs/interfaces/local-api-wire-protocol.md).

## Context

The owner set an architectural direction on 2026-12-15: Switchboard manages and connects external applications; it does not become them. A web browser that an agent drives is the first case. FreeCAD, Krita and VS Code are later candidates. The direction asks for the smallest sound step, no second permission system, no generic framework before the first case teaches the abstractions, and no silent change to working components or authority boundaries.

Most of the parts already exist:

| Need | Existing owner |
|---|---|
| Know which apps are installed, their version, provenance and declared capabilities; installation grants nothing | Tool Chest (contract v0.1, not yet approved) |
| Launch, limit, supervise, recover after a crash, clean up, label enforcement | Sandbox Manager (ADR-0028 launcher, built) |
| Decide whether a session may use something | Permission resolver, default deny, one session / project / resource / operation per grant (ADR-0025) |
| Give a session only its authorized operations | Session-scoped broker endpoint (Local API draft); the agent never gets the Core socket |
| Release access and clean up at the end of a session | Agent Operations session lifecycle, step 10 |
| Bring files the app produced into the project | Staging: sealed submission, tamper check, approval binding (`internal/staging`) |
| Record what the browser fetched as research evidence | Researcher role and Research Package |
| Reach the network | Network Gateway (not built; G2/G3) |

What is new is an application instance that an *agent* operates, rather than one the user operates in Workshop (Launch / Connected / Embedded).

## Proposal

1. **No new component yet.** Tool Chest knows about applications (discovery, version, compatibility, install guidance, adapters). Sandbox Manager owns running instances (launch, supervision, recovery, cleanup). Workshop stays the place for applications the user edits in.
2. **Instance per session.** An instance is started for one managed session and tagged with its session ID. It never outlives that session. A continued session gets a new instance. Restart recovery removes instances left by a crash, as it does for sandbox scopes.
3. **Separate from the agent.** The instance runs in its own sandbox and scope, not inside the agent's sandbox. The agent reaches it only through its session broker endpoint.
4. **Throwaway profile.** The application's profile and data folders live in RAM (or a per-instance scratch folder) and are deleted at exit. No cookies, credentials, history or tabs are shared between instances, and the user's normal profile and host credential stores are never mounted.
5. **Permissions come only from ADR-0025 grants.** The instance is requested as a tool for the session; the resolver decides. No app-specific permission store.
6. **Files leave through staging.** Downloads and other outputs land in a per-instance outbox and become a staging submission. They enter project storage only through an approved apply.
7. **Control channel is not a network port.** The automation channel is an inherited pipe or a socket the broker owns. A TCP port on localhost is not trusted and not used, matching the Local API rule of no TCP by default.
8. **Headless first.** Display, Wayland, X11 and D-Bus sockets stay refused, as ADR-0028 sets today.
9. **Smallest validating step.** An offline drill: a headless Chromium-family browser under the existing launcher with no network, driven over a pipe, opening a local test page, extracting text, saving a file into its outbox, sealing that as a submission and checking it, then cleanup with nothing left behind. The network is out of scope for the drill.

## Conflicts with existing decisions (open questions)

1. **ADR-0028 item 7.** Flatpak GUI apps stay outside the agent sandbox, labelled *Partly enforced*, and the launcher does not wrap `flatpak run` (G1 eighth follow-up: `flatpak run` leaves the launcher's scope, so the memory cap is lost, and allows io_uring). "Use the installed Flatpak browser" for agents reopens this. Options: (a) run the Flatpak's installed files under the ADR-0028 launcher without `flatpak run`; (b) wrap `flatpak run` with the recorded mitigations; (c) keep the item 7 decision and label agent browsing *Partly enforced*. The drill tests (a).
2. **ADR-0028 item 6 and roadmap G3.** Managed sessions have no network until the Gateway exists, and network-enabled tools need G3. A browser on the open web is therefore gated behind G2/G3, or runs labelled *Partly enforced* like the research profile.
3. **Gateway brokering style.** The Gateway spec prefers brokering specific operations over a generic credential-bearing proxy. A browser needs a general web proxy. The Gateway spec needs a browsing route type with destination, redirect, private-address and data-class rules.
4. **Automation protocol exposure.** Raw CDP lets its holder change download locations, read every page and run script in any tab. Choose between a narrow broker operation set (navigate, read page, click, type, save) and relaying raw CDP. Recommended: narrow first.
5. **Tool Chest contract v0.1 is unapproved.** Its first candidates are user-driven (Krita, text editor, PDF extractor). An agent-operated integration needs either a new integration level or a field on the contract.
6. **Visible instances.** Letting the owner watch the browser means sharing a display socket, which ADR-0028 refuses because X11 is an input-snooping and injection channel. Deferred.

## Alternatives

- **New Application Manager component now.** Rejected for now: it duplicates Tool Chest and Sandbox Manager duties before one instance exists.
- **Run the browser inside the agent's sandbox.** Rejected: the agent and the browser are separate entities, and the agent would hold the browser's full profile and channel.
- **Use the user's own browser profile or session.** Rejected: shares cookies and credentials.
- **Remote or hosted browser service.** Out of scope (ADR-0011) and outside local enforcement.

## Consequences

- No existing component changes. The current milestone (M1) and the apply-path work are not diverted. Browser integration belongs to M5 (Tool Chest), M6 (agent runtime) and G3 (network).
- The drill needs a browser installed on the drill host (approved 2026-12-15 for the drill only).
- Generic adapters for FreeCAD, Krita-as-agent-tool or VS Code wait until the browser shows which abstractions hold.

## Evidence needed

- Offline browser drill under the ADR-0028 launcher: start, pipe channel, profile isolation, outbox to staging, limits enforced, cleanup.
- Whether Chromium's own internal sandbox can start inside bwrap, and what is lost if it cannot.
- Gateway browsing-route drills (redirects, private addresses, DNS) once G2 exists.

## Drill results (G1 ninth follow-up, 2026-12-15)

Host evidence: `evidence/g1/g1-followup9-chromium-offline-steamdeck-2026-12-15.txt`. One host, one run, offline only.

- **Worked with no launcher change.** Headless Chromium 159 started under the ADR-0028 launcher from the Flatpak's files against host `/usr`, was driven over `--remote-debugging-pipe` (a shell remaps stdin/stdout to fds 3/4), read the local page, saved a file into `/outbox`, and exited 0 with unit result `success`. No processes or scopes were left. The outbox file became a sealed submission; content verified, and a one-byte edit afterwards was reported as tampered.
- **Network denied.** `fetch()` failed and navigation returned `net::ERR_INTERNET_DISCONNECTED`.
- **Option (a) needs a decision.** The launcher refuses `/var` as a mount source, so the installed Flatpak files cannot be mounted directly. The drill copied them (395 MB) into the writable root. Choices: copy per install or update, or a narrow launcher exception for read-only Flatpak app folders. The exception is a launcher change and is not made.
- **Chromium's own sandbox does not start** ("No usable sandbox", exit 134) because ADR-0028 disables user namespaces inside the sandbox. It ran with `--no-sandbox`, so the outer bwrap is the only OS boundary between web content and the browser process, and between sites. Acceptable for local pages; for the open web this adds to open question 2 and must be labelled.
- **File URLs.** A CDP holder could open `file:///tmp/sbdrill-profile` (the browser's own profile). `/etc/passwd` and `/run` were not found because they are not mounted. This supports open question 4: narrow operations should limit navigation to the work folder and allowed web routes.
- **Resource use.** One page: about 312 MiB memory (peak 318 MiB) and 141 of 256 tasks. Several tabs or instances would need a higher task limit than the standard profile.
- **Not checked.** Fonts and rendered output (no `/etc/fonts` mount; only text was read), GPU, display, audio, long runs, or a second instance.

## Owner decisions (2026-12-15)

The owner approved proposal items 1–9 and chose these directions for the open questions:

1. **ADR-0028 item 7 — option (a) with a narrow launcher exception.** The launcher may mount a Flatpak application's own files folder read-only from a system install (`/var/lib/flatpak/app/<id>/<arch>/<branch>/<commit>/files`). Nothing else under `/var` is allowed, nothing is mounted read-write, and the launcher never runs `flatpak run`. This amends ADR-0028 item 7 for agent-operated applications only; user-operated Flatpak GUI apps keep the item 7 decision. Built on `impl/launcher-flatpak-app` (2026-12-15); see the sandbox manager specification.
2. **Chromium's internal sandbox.** `--no-sandbox` is accepted for local pages only, labelled *Partly enforced*: the outer bwrap is the only OS boundary between web content and the browser process.
3. **Open-web browsing waits for the Gateway** (G2/G3). No open-web instance runs before then, including under the research profile.
4. **Gateway browsing route type** is added to the Network Gateway specification as a documentation change only. Nothing is built.
5. **Narrow broker operations first** (navigate, read page, click, type, save). Raw CDP is not relayed to agents.
6. **Tool Chest contract field**, not a new integration level: each tool declares whether the user or an agent operates it.
7. **Visible instances stay deferred.**

## What is not decided

This acceptance does not approve the ADR-0023 evaluation order, the Tool Chest contract as a whole (still v0.1 draft), or any Gateway implementation.
