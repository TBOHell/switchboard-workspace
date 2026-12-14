# Architecture consistency rules

Use this checklist when reviewing any specification or implementation change.

1. **Authority:** Identify the authoritative source for every changed information type. Do not invent a single universal home.
2. **Git:** Fetch is not pull. Fetch-on-entry never integrates changes. Remote operations require policy and Gateway route.
3. **Assets:** One canonical Asset Registry ID per logical asset. Git remains authority for Git-tracked revisions.
4. **Knowledge:** The Knowledge Engine catalogs and connects; it does not own originals. Every derivative identifies source version.
5. **States:** Extracted, Proposed, Verified and Decided are distinct. Confidence is not verification.
6. **Agents:** Role, adapter and session are separate. Provider identity confers no authority.
7. **Isolation:** Every managed agent session is sandboxed by default. External Agent Director-only agents are not locally sandboxed.
8. **Permissions:** File, tool, network, repository and resource grants are independent.
9. **Acceptance:** Agent output passes through Staging and Review before becoming authoritative.
10. **Network:** Local Core works without Gateway. Do not claim network control without bypass evidence.
11. **Recovery:** Important state transitions are recorded, recoverable and auditable without exposing secrets.
12. **No remote-work scope creep:** No built-in remote desktop, remote execution, multi-device editing or network file sync.
13. **Public repository hygiene:** No secrets, private project data, personal data or private project context.
14. **Decision hygiene:** Accepted decisions change only through a new ADR; proposals are not binding.
