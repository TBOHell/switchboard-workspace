# Cycle 0 foundation and reuse assessment

## Reconciliation

On 2026-12-17, remote docs/knowledge-first-product-core-2026-12-17 at 572774b874db4fdc88f89294a6b375e960c2f10e and local impl/m2-referenced-assets at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad shared 7181ee98554335a96919744dff8c4e8a3a03f86f (also remote impl/run-command). The 46 upstream commits only touch documentation. Local review/apply adds one commit. The implementation and earlier uncommitted [M2 work](2026-12-17-m2-referenced-assets.md) remain together on impl/cycle-0-integrated-foundations. Changes are uncommitted for review. The clean branch exit gate remains open.

Applied the documentation delta including AGENTS.md, README, vision, architecture, interfaces, milestones, specifications, testing, ADR-0030–0040 and [integrated handoff](2026-12-17-integrated-local-librarian.md). Reconciled roadmap, relational model and status files with local manifest, durability and review decisions. Upstream ADR-0031 governs enrichment. The local UUIDv7 and UTC microseconds decision moved to [ADR-0041](../decisions/accepted/ADR-0041-internal-identifiers-and-time.md) with its references updated. No change in authority. No merge or publication.

## C0.1 verified reuse and limits

The package tests below passed on the development host. Each row distinguishes the existing boundary from work needed for the first slice.

| Packages under internal/ | Verified reuse | Gap |
|---|---|---|
| home, instance, core | Private work admission, original overlap denial, strict manifest validation and permission rechecks | Bind owner intake and search to current project authority. Production serve lacks durable shared registry wiring |
| safefile, journal, backup | Safe individual writes, idempotency and explicit snapshot restore into a new directory | Reconcile interrupted managed file and catalog transactions. Coordinate DB backup with content and manifest |
| healthipc, agentops | Local request handling, review/apply round trip, typed grants and session state | No approved Knowledge API transport or GUI client. Never trust client actor or path |
| projectcontext, projectrecords | Authority resolution, Entry Pack snapshots, handoff and staged updates | Bind exact source revisions to returned locators. Entry Packs grant no rights |
| repository, staging | Git inspection, sealed changes, review and conflict handling | Keep Git authoritative. Exclude Git intake and writeback from initial managed copy |
| sandbox, core, cmd/sb | Session and run-command lifecycle tests | No Latitude G1 proof. Disable untrusted processors, agents and application automation for this slice |
| identity, library, sqlitestore | UUIDs, registration replay, expected sequence, migration rollback, driver trials and online snapshots | [Migration 1](../docs/specifications/sqlite-migration-001.md) stores observations only. No persistent document bytes, immutable source catalog, search or concepts |

## C0.2–3 evidence and recovery

Valve Galileo, SteamOS, Linux 7.2.15-valve1-nofrl-1-neptune-72-g904927b2f2ed, AMD Custom APU 0932, Go 1.27.5. Local working tree above. scripts/verify.sh and scripts/verify-offline.sh passed with race and vet. Both driver candidates passed scripts/verify-library-drivers.sh --race. Workload benchmarks run separately. Normal module govulncheck v1.11.0 found no vulnerabilities. This excludes temporary driver modules. Documentation, schemas, gofmt and diff whitespace checks passed.

New internal/core/cycle0_linux_amd64_test.go uses disposable source, experiment and recovery directories. It checks a hostile instruction as inert text, project separation, snapshot restore, overwrite refusal and SHA-256 against registration after changing the experiment. No installed preview or live home was touched. Restore the last verified snapshot into a fresh private home, verify the manifest, database and source hashes before selecting it. Keep prior build and home untouched. Use external Git, terminal and editor to repair or select the previous pair. Whole-home rollback and physical power loss still require drills.

scripts/verify-library-drivers.sh --build-kit NEW_DIRECTORY packages scripts/run-latitude-trials.sh and five Linux amd64 test binaries. Local build/latitude-trials-7420.tar.gz includes notices, instructions and checksums. SHA-256 dd7d9a5f578f9b98929262d4d4f3fa69a37167ec2bbdf327740ea8ba4a0a5408. Smoke passed Core recovery and registration plus three runs each for go-sqlite3 v1.14.55 and modernc.org/sqlite v1.64.0. Normal mode refused Galileo. Development timings carry no target weight.

On the Latitude extract into a new directory on the installation SSD and run `bash run.sh "$PWD"` there as the normal user. Collect the complete switchboard-latitude report. It records OS, CPU, memory, filesystem, GPU IDs where available, namespace probe and trial results. Repeat idle and under ordinary foreground use. Namespace creation alone cannot prove confinement. Independently measure thermal, battery, CPU, peak memory and UI responsiveness. Compare native GTK and Qt prototypes for keyboard access, focus, file selection, launch, dependencies and footprint before toolkit selection. For Cycle 2 benchmark CPU runtimes separately with pinned model, quantization, threads and context. Score correct citations, conflicting evidence, unauthorized abstention, cancellation, restart, latency and foreground interference. No runtime or threshold selected.

## C0.4 proposed first work package

One window, one selected project, one owner-selected bounded UTF-8 Markdown or text document at a time. Reuse the existing reference path. For managed import preview destination and digest, explicitly confirm copy, verify bytes, retain original and register only after successful copy. Quarantine incomplete attempts for review. Never infer identity from equal bytes. Disable moves and deletion.

1. Core binds actor and project from trusted IPC. Resolve exact source and destination rights before reading and recheck before commit. Proposed source.register binds asset, revision, source version, project, location, size, digest and capture time. Persist an idempotency key and reconcile incomplete attempts before retry.
2. Derive rebuildable FTS5 rows from verified bytes. Filter search.query by current project and read rights before ranking, counts, snippets or locators. Return stable ID, revision and line range. Reauthorize source.inspect and source.excerpt and compare bytes on open. On missing, stale or ambiguous content withhold excerpts and offer explicit refresh. Native open requires a separate authorized handoff.
3. Show Import, Find, Open and source status with the Librarian unavailable. No inference or network dependency. Test through the window and Core after restart, reindex and restore. Use disposable copies of the roadmap and foundational principles, an identical copy, conflicting revision, missing file, revoked project, invalid UTF-8 and hostile text. Query “Progressive Knowledge Enrichment” and verify exact lines, zero forbidden metadata and unchanged originals. Exercise interrupted copy and revocation between search and open.

Next gate is actual Latitude evidence plus owner review of managed storage layout, source/version schema and operation permissions before production wiring. Keep toolkit and driver open pending measurement. No installation until the integrated window, target recovery, isolation and rollback checks pass.

## Owner update — resume on the Latitude

The Latitude 7420 is awaiting delivery. The owner plans Ubuntu with KDE Plasma and will run the coding agent directly on the laptop. Pause further tests and implementation until then. Ubuntu release, Plasma version, display session and actual hardware remain unverified. KDE informs toolkit evaluation without selecting a toolkit.

Transfer the complete private workspace including hidden .git history, tracked edits, untracked files and the ignored build/latitude-trials-7420.tar.gz kit. A remote clone alone omits local work. Keep the original workspace intact. On arrival compare branch, HEAD and working tree with the source before editing. Verify the kit digest above. Record the OS, desktop and session type, then run the disposable trials locally and review the report on the laptop. Continue Cycle 0 there with recovery and isolation checks before preview deployment.
