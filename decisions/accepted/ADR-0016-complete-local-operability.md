# ADR-0016: Complete Local Operability

**Status:** Accepted

## Decision
The Local Core must remain fully useful when internet and LAN connectivity are unavailable. Local project records, opening/editing/saving originals, installed native applications, local tools, asset registration, Knowledge Engine search/indexing, local agents and history must not depend on Gateway or cloud services.

## Consequences
- Network loss may stop external research, remote Git fetch/push, cloud agents, marketplace/update checks and external publication.
- Local tasks report remote status as stale/unavailable and remain usable where safe.
- Offline operation is tested with networking disconnected, not inferred from a failed web request.
- Gateway failure cannot disable local operations.
