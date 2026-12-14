# Phase A cross-document consistency review

**Status:** First-pass review of the current specification branch. Not a final owner approval or implementation audit.

## 1. Areas reconciled

| Concern | Documents compared | Result |
|---|---|---|
| One Local Core vs project-specific authority | ADR-0015, project authority, component boundaries, project manifest semantics | Clarified: one Switchboard Local Core/Knowledge Store per home; authority for originals/records is declared per information type. |
| Git remotes vs local authority | ADR-0003, Repository Manager, project authority, repository workflow, M1 | Clarified: normal Git working copies/remotes remain; fetch is not integration; local clone is not a forced universal home. |
| Fetch-on-entry behavior | Requirements, Repository Manager contract/workflow, G1/G3 and M1 | Clarified: inspect local state first; fetch only authorized controlled remote-tracking refs; no pull/prune/local branch update; behind status includes local-only/remote-only commit summary where history permits. |
| Asset identity vs Git identity | Asset Registry, asset revision model, project authority, component boundaries | Clarified: Asset Registry IDs for logical non-Git assets; Git commits remain revision authority for Git-tracked content. |
| Source identity vs source version | Relational data model, Knowledge Engine, Knowledge API, Research Package | Corrected: stable Source identity is separate from immutable SourceVersion; extraction/evidence points to exact source version and locator. |
| Knowledge Engine vs Tool Chest | Knowledge Engine, processor contract, Tool Chest, component boundaries, M3/M5 | Clarified: Engine owns provenance/scheduling/indexing; Tool Chest supplies executable packages; Sandbox Manager enforces execution. |
| Untrusted processor execution | Processor contract, G1, M3 | Clarified: no hostile parser runs unrestricted; minimum G1-verified isolation required. |
| Managed agent sandbox lifecycle | ADR-0008, Agent Operations, session state machine, M6 | Clarified: every managed session gets a new local sandbox boundary; continuation creates a new session; no blind resume after interruption. |
| Local vs remote agent execution | ADR-0008, ADR-0024 proposal, adapter contract, Sandbox Manager, Gateway, M6 | Clarified: local processes can execute inside local sandbox; remote inference cannot. Remote sessions are locally mediated and accurately labelled, not claimed locally sandboxed. |
| Agent-agnostic design | ADR-0007, roles/adapters, adapter protocol, conformance suite, M6 | Clarified: role and adapter are independent; two adapters must pass equivalent policy/context tests. |
| External Agent Director users | ADR-0009, Agent Director, publication protocol, data protection | Clarified: projection-only external agents are Switchboard-aware but unmanaged; local sandbox guarantees do not apply to remote model execution. |
| Researcher placement | ADR-0010, Researcher, research workflow, Knowledge Engine, M3/M6 | Clarified: Researcher is an Agent Operations role running in a local sandbox; Engine catalogs/retrieves; results return as sourced Research Packages with source-version-level evidence. |
| Local Core/Gateway boundary | ADR-0002, ADR-0016, ADR-0017, Gateway, G1-G3 | Clarified: local functionality does not depend on Gateway; network denied by default; no direct-network fallback when Gateway fails. |
| SQLite concurrency/durability | SQLite storage/profile/driver evaluation, M3 | Clarified: one coordinated writer, bounded readers, WAL candidate, FULL durability candidate, local filesystem only; benchmark still required. |
| Permissions | Permission policy/evaluation/selector, security model and schema fixtures | Clarified: independent grants, deny-wins restrictive intersection, human approval is separate from policy permission, enforcement is reported per capability. |
| Data lifecycle | Data lifecycle matrix, conversation lifecycle, backup policy and deletion drills | Clarified: originals, derivatives, proposals, decisions, conversations, artifacts, audit and backups have distinct retention/deletion behavior; destructive actions preview dependencies and backup copies. |
| Status vocabulary | Status model, requirements, M7, acceptance matrix | Clarified: authority, freshness, knowledge state, permission, enforcement and submission are separate dimensions. |

## 2. Technical evidence incorporated
- SQLite WAL supports concurrent readers with one writer; it is not supported on network filesystems and long readers can delay checkpoints.
- WAL with synchronous=NORMAL can lose a recent commit after power loss; FULL adds a sync per commit for stronger durability.
- FTS5 unicode61 is the default tokenizer; default diacritic removal applies to Latin script, not universal language stemming.
- Go driver comparison is a shortlist, not a decision. mattn is the native-C performance candidate; modernc is the CGo-free candidate; ncruces is a secondary portability option. A third-party benchmark is treated as indicative only.
- Draft JSON Schemas and 48 synthetic fixtures pass the automated Draft 2020-12 validator with format checking. Extra cases test remote isolation labels, API errors, idempotency, source-level evidence and permission constraints, Gateway data classes and data-lifecycle deletion paths.

## 3. Remaining inconsistencies/decisions to close
1. Project manifest serialization and canonical filename are not approved.
2. Knowledge API still has generic item/provenance result shapes and no selected local transport/authentication.
3. Agent event wire encoding, streaming/backpressure, cancellation latency and replay window need final detail.
4. Permission selector syntax, inheritance edge cases and approval UX need owner review.
5. Conversation capture/retention/deletion requires owner approval.
6. Relational schema and migrations are a proposed table map, not migration-ready DDL.
7. Backup retention/destination/RPO/RTO are not selected.
8. Sandbox and native application controls have no target-machine evidence yet.
9. SQLite driver and tuning have no target-machine benchmark yet.
10. Tool package signature/update trust policy remains proposed.
11. Remote provider assurance wording is proposed in ADR-0024 and needs owner approval.
12. GUI toolkit and detailed UI interaction model remain deferred to M7.

## 4. Review conclusion
No known contradiction was found in the reconciled areas above. The architecture is coherent enough to continue Phase A specification work, but not yet complete enough to authorize Phase B implementation. Open items remain explicit and have safe defaults where possible.
