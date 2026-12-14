# Phase A — Owner review and decision sheet

**Status:** Phase A specification baseline approved for Phase B implementation by the owner on 2026-12-14. Approval authorizes implementation; it does not automatically accept every proposed ADR or waive target-machine evidence gates.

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

These recommendations are conservative proposals. They do not assert that the selected driver or sandbox has passed target tests.

## 2. Interface proposals ready for review
The local API, permission selectors, agent event protocol, Research Package and multi-file asset contracts remain the draft implementation baseline. Changes discovered during implementation must be evidenced and recorded rather than silently changing the product boundary.

## 3. Evidence-dependent work
- SQLite driver and durability behavior require target-machine benchmarks.
- Sandbox backend and bypass resistance require G1 host evidence.
- Native application isolation is assessed per application/version.
- Large-binary retention needs storage-cost evidence.
- GUI toolkit selection remains in M7.

## 4. Remaining decisions
ADR-0018 through ADR-0024 remain proposed until explicitly accepted, rejected or modified. Their safe defaults and milestone dependencies remain in the relevant records. M0 can proceed without resolving decisions that belong to later milestones.

## 5. Phase B authorization
Owner approval to move to Phase B was given on 2026-12-14. Implementation is authorized on task branches. No merge into `main`, publication of project data, destructive operation on user originals, or changes to other repositories are implied by this authorization.
