# Implementation roadmap — integrated knowledge-first V1

**Status:** Phase B implementation authorized 2026-12-14; all seven architecture review directions approved by owner 2026-12-17. Governed by [foundational principles](../vision/foundational-principles.md) and ADR-0030–0040. This plan is not evidence of implementation.

## Product priority

Deliver a dependable, local-first, multi-nodal, cross-pollinating knowledge environment and use it to develop Switchboard itself on the target laptop. Develop M2 Library, M3 Knowledge Engine, M3.5 Local AI Librarian and the minimum Application UI **together** in vertical slices. M4 freshness and M6 continuity are brought forward where needed. Keep milestone IDs for traceability, not as a waterfall dependency chain.

## Accepted delivery sequence

| Cycle | Working capability | Milestone tracks | Exit demonstration |
|---|---|---|---|
| 0 — Foundations and environment | Reuse and verify durable Local Core; isolate development and real data; benchmark plan | M0, minimum M1, G1 as applicable | Clean task branch, verified reusable contracts, recovery test, target inventory, agreed bounded first slice |
| 1 — Register, find and open | Safe explicit managed intake + references, persistent asset IDs, revisions, basic text index/search and minimal windowed interface | M2 + M3 + early M7 | Import a representative document set, find/open assets without physical-folder browsing; deterministic retrieval and recovery work with model stopped |
| 2 — Understand and connect | Persistent concepts, aliases, layered views, reusable source-linked interpretations/relationships and grounded local answers | M2 + M3 + M3.5 + early M7 | Local compatible model interprets material, stores evidence-linked proposals; user searches by concept, asks a grounded question, reuses prior enrichment without inference |
| 3 — Maintain and discover | Change/revision awareness, background stewardship and bounded autonomous exploration, feedback from use | M2 + M3 + M3.5 + minimum M4 + early M7 | Edit/save asset; refresh dependencies; discover a useful unexpected cross-project connection; pause/resume and yield to foreground work |
| 4 — Remember and resume | Shared contextual memory, meaningful interaction capture, project continuity | M3 + M3.5 + minimum M6 + early M7 | Resume a project in new session with authorized source-linked rationale, decisions and work methods; correction/deletion and rejection handled |
| 5 — Consolidate V1 | Reliable ordinary project workflow, model replacement, portable recovery, upgrade and offline resource tests on laptop | Integrated V1 release gates | Work on Switchboard itself without separate manual knowledge-management workflow; demonstrate all V1 gates |

The first dependable **development preview** is installed after Cycle 1's safe acceptance, or later if recovery/isolation gates are not yet met. Preview is not V1; real model-enabled previews follow Cycle 2. Improve the product through actual owner use between cycles. The cycle numbering is a planning convention, not a new architecture ADR or claim of completion.

## Workstreams and dependency rules

- **M0 Foundations:** code/development acceptance recorded; target crash, power-loss and restore evidence still required. Reuse safe-write, journal, local IPC, backup/recovery and declared authority.
- **M1 Agent Operations:** use ADR-0018 for project manifests and preserve existing project context, Entry Packs, handoffs, permissions, Repository Manager, Sandbox Manager and run-command work. Fix correctness/security and implement only shared contracts needed by each cycle. Broad agent operations are not a blocker.
- **M2 Library and Asset Registry:** canonical asset identity, explicit safe managed intake, revisions/locations, overlapping project and user-defined views. Start with minimal supported imported formats; never move or delete originals silently. Git references retain native authority.
- **M3 Knowledge Engine and Store:** SQLite/FTS5 and source-version-provenance foundations first; persistent concept/alias IDs and typed relationship edges incrementally. Evaluate relational representation before a dedicated graph database. Shared authorized Knowledge API; deterministic retrieval and traversal without inference.
- **M3.5 Local AI Librarian:** required, model-independent role. Parallel CPU-first model/runtime benchmark; local inference through a narrow contract. Progressive enrichment, continuous maintenance and bounded discovery, contextual memory and grounded assistance. Preserve output independent of runtime. No unrestricted database/filesystem or cloud access.
- **M4 Live Files:** bring minimum safe opened-file editing, stable-save revision and dependent freshness/refresh into V1. Rich per-application profiles, complex package observation and further integrations expand after minimum V1 scope; do not defer safety for exposed formats.
- **M5 Workshop/Tool Chest:** basic native open/edit/save interoperability for V1; richer tool lifecycle and agent-operated app integrations after V1 when justified.
- **M6 Agent Runtime and Conversations:** early authorized conversation identity, lifecycle, meaningful event capture, source-linked knowledge and continuity consume shared contracts. General-purpose managed adapters, multi-agent teams, Researcher/Director expansion deferred unless essential to V1.
- **M7 Desktop and profiles:** early minimal windowed user interface from Cycle 1. Later mature Application, full-screen Workspace and authorized Headless profiles; long-term primary graphical working environment over Linux (Arch/Ubuntu are candidates). No custom compositor assumption. Same Core, authority, history and knowledge. Structure, theme and assets remain presentation concerns; full designer later.
- **IP1 Licensing and patent review:** decided 2026-12-19: AGPL-3.0-or-later, no patent filing planned. See [ADR-0051](../../decisions/accepted/ADR-0051-agpl-license.md) and [IP1](milestones/IP1-licensing-and-patent-review.md).

## Security and optional networking

G1 is parallel and capability-specific. Existing Bubblewrap/systemd evidence on the Steam Deck/drill host is not proof on the Latitude. Enable only trusted bounded processing or processors under verified appropriate isolation. Keep untrusted processing disabled until applicable evidence passes. Core, model, GUI and knowledge workflows are local. G2 Gateway and G3 enforcement are deferred for optional network functionality, mandatory before that functionality is enabled; never weaken authorization, source protection or recovery to meet a schedule.

## Reference machine and model assessment

Dell Latitude 7420, 11th-generation Intel Core i7 (exact SKU unconfirmed), 16 GB RAM, 256 GB SSD, integrated graphics; Linux, CPU-first. Integrated GPU optional experimental acceleration. Benchmark quality and provenance, latency, peak RSS, CPU/thermal/battery/disk use, background throughput, interruption/recovery and foreground responsiveness with normal applications active. Derive thresholds from measured evidence and owner review; no dedicated GPU, remote inference, or always-resident model requirement.

## V1 definition and gate

See [ADR-0039](../../decisions/accepted/ADR-0039-knowledge-centered-product-integrity.md) and [ADR-0040](../../decisions/accepted/ADR-0040-self-hosting-through-practical-use.md). V1 includes managed asset environment, persistent Engine/Store, necessary replaceable Librarian, user-defined layered knowledge views, grounded discovery, contextual memory, stewardship and usable windowed interface. Real work proves acquisition, grounding, maintenance, cross-pollination, continuity, model replacement, no-administration session, offline integrity/security/recovery/resource performance. Do not ship untested formats as supported.

Install known-good previews and V1 separately from experimental code/data. Preserve backup/restore, rollback, Git authority, independent editor/terminal/filesystem access and an external repair route. Switchboard is the intellectual home of development, not a dependency for repairing itself.

V1 excludes mature desktop replacement, complete theme designer, advanced multi-agent teams, cloud, managed browser, marketplace, native CAD editor, dedicated graph database, proprietary model training and built-in remote desktop. Expand only after the core is useful; retain accepted existing work.

## Development and integration controls

Use [task breakdown](milestone-task-breakdown.md), [acceptance matrix](../testing/acceptance-matrix.md) and [handoff](../../handoffs/2026-12-17-integrated-local-librarian.md). Phase A baseline `2bc3847da2890c36f94d785e1f7bacb92204a257` remains historical; proposed contracts require decision where applicable. Check live local branch before adapting; retain uncommitted work, use task branches, tests and explicit handoff. No protected-branch merge without owner approval. Report evidence per capability and target host, including failures/skips.
