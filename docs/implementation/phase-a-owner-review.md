# Phase A — Owner review and decision sheet

**Status:** The specification branch is reviewable as a consolidated draft. Phase B is not authorized. Draft completeness does not equal owner approval, and target-machine evidence cannot be replaced by documentation.

## 1. Recommended decisions

| ID | Decision | Recommended position | What it unlocks |
|---|---|---|---|
| ADR-0018 | Project manifest | JSON Schema Draft 2020-12; one manifest in the Switchboard home project registry at projects/<project-id>/project.json; project-owned Markdown records remain at declared source locations | M1 manifest implementation |
| ADR-0019 | SQLite driver | Do not preselect. Benchmark mattn/go-sqlite3 and modernc.org/sqlite on target Linux hardware; keep ncruces as fallback | M3 persistence implementation after evidence |
| ADR-0020 | SQLite durability | WAL + one coordinated writer + bounded readers; synchronous=FULL for authoritative data unless benchmark evidence and explicit approval justify a change | M3 database implementation |
| ADR-0021 | Conversation lifecycle | Managed-session capture visible/on by default; imported sessions explicit; deletion preview, source lineage updates and disclosed backup expiry | M6 conversation implementation |
| ADR-0022 | Backup policy | Local-first; no cloud destination by default; user selects a separate backup target; restore to a recovery area before any replacement | M0/M3 destructive workflows |
| ADR-0023 | Sandbox backend | Evaluate rootless Podman first and Bubblewrap second; select only after G1 host evidence; no silent downgrade | M3/M5/M6 processor and agent isolation |
| ADR-0024 | Remote-provider boundary | Remote inference is external, not locally sandboxed; local connector/workspace/tools/credentials/egress are locally mediated and labelled separately | Managed remote adapter and Agent Director integration |

These recommendations are deliberately conservative. They do not assert that the selected driver or sandbox has passed target tests.

## 2. Interface proposals ready for review

**Local API:** Unix domain sockets on Linux; NDJSON frames; Core endpoint for trusted presentation clients; session-scoped broker endpoint for agents/tools; peer credentials plus short-lived scoped capability; no TCP listener by default. See docs/interfaces/local-api-wire-protocol.md.

**Permissions:** typed target selectors; default deny; deny-wins restrictive intersection; human approval is separate from policy permission; enforcement reported per capability. See docs/interfaces/permission-selector-language.md.

**Agent events:** operation-specific JSON payloads; ordered per-session event IDs/sequence; durable acknowledgement of critical events; bounded backpressure; cancellation on a separate control channel. See docs/interfaces/agent-protocol.md.

**Research packages:** exact source-version and locator for each evidence item; publication and retrieval dates are distinct; origin groups prevent syndicated repetition being counted as independent support.

**Multi-file assets:** one logical asset ID with immutable member manifests; package completeness requires a stable application-specific snapshot; incomplete captures never replace complete revisions. See docs/specifications/multi-file-asset-model.md.

These are proposed contracts. Their schemas and fixtures can be refined without changing the accepted product boundaries.

## 3. Evidence-dependent work that must not be guessed

- **SQLite:** benchmark on the actual target laptop/filesystem. Record SQLite/driver versions, FTS5, integrity, contention, checkpoint/WAL growth, crash recovery, online backup/restore, build portability and p50/p95/p99 latency.
- **Sandbox:** record OS/kernel/user namespace support; test path/symlink escape, process isolation, DNS/IPv4/IPv6/raw sockets/LAN, credentials/IPC, resource caps, cleanup and compatibility for each native app.
- **Native application control:** label each application/version and launch mode as enforced, partly enforced, declared-only or unavailable.
- **Large-binary retention:** determine snapshot/backup storage cost before choosing a history policy.
- **GUI toolkit:** choose in M7 after testing native launch, file dialogs, accessibility, packaging and maintenance.

## 4. Remaining owner choices
1. Confirm or revise the manifest serialization and candidate registry path (ADR-0018).
2. Approve, modify or reject visible managed-session conversation capture/deletion behavior (ADR-0021).
3. Select backup destination, cadence, retention, encryption/key ownership and recovery objectives (ADR-0022).
4. Approve the sandbox evaluation order, not a runtime selection (ADR-0023).
5. Approve the remote-provider assurance language before managed cloud adapters (ADR-0024).
6. Confirm whether the proposed local API/permission/event contracts are acceptable as draft 0.1 interfaces.

## 5. Phase A exit criteria
Phase A closes only after:
- Draft contracts, schemas, milestones, test fixtures and requirement traceability are reviewed together.
- Owner decisions above are accepted/rejected/modified in ADRs.
- Target-specific G1 and SQLite benchmark evidence is planned against the actual machine and later recorded.
- Cross-document consistency and automated checks pass on the reviewed commit.
- Owner explicitly authorizes Phase B.

Until then, Switchboard remains in Phase A. No product implementation, branch merge or changes to other repositories are authorized by this review sheet.
