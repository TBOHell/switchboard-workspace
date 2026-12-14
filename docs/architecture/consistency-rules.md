# Architecture consistency rules

Use this checklist when reviewing any specification or implementation change.

1. **Authority:** One Local Core/Knowledge Store per Switchboard home; each project still declares authority per information type. Do not invent one universal physical home.
2. **Interfaces:** Application, Workspace, CLI, tools and managed adapters use the same core contracts; no competing business logic or authority.
3. **Git:** Fetch is not pull. Fetch-on-entry uses controlled remote-tracking refspecs only and never integrates or updates local branches. Remote operations require policy and Gateway route.
4. **Assets:** One canonical Asset Registry ID per logical non-Git asset. Git remains authority for Git-tracked revisions.
5. **Knowledge:** The Knowledge Engine catalogs and connects; it does not own originals. Every derivative identifies source version and processor.
6. **States:** Extracted, Proposed, Verified and Decided are distinct. Confidence is not verification. Freshness is a separate dimension.
7. **Agents:** Role, adapter and session are separate. Provider identity confers no authority.
8. **Isolation:** Every managed agent session is sandboxed by default. External Agent Director-only agents are not locally sandboxed. Untrusted processors require G1-proven isolation.
9. **Permissions:** File, tool, network, repository, knowledge, publication and resource grants are independent.
10. **Acceptance:** Agent/tool/external output passes through Staging and Review before becoming authoritative.
11. **Network:** Local Core works without Gateway. Network is deny-by-default. Do not claim network control without bypass evidence.
12. **Recovery:** Important state transitions are recorded, recoverable and auditable without exposing secrets.
13. **No remote-work scope creep:** No built-in remote desktop, remote execution, multi-device editing or network file sync.
14. **Public repository hygiene:** No secrets, private project data, personal data or private project context.
15. **Decision hygiene:** Accepted decisions change only through a new ADR; proposals are not binding.
