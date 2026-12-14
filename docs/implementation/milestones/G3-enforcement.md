# G3 — Network Enforcement

**Depends on:** G2 and M5  
**Goal:** enforce Gateway as the only outbound route for components designated controlled.

## Scope
Start managed agents and Switchboard tools with network denied; route permitted egress through Gateway, including Agent Director publication and external submission; apply best proven mechanism to native apps; retest DNS/raw sockets, IPv4/IPv6, local network, proxies and subprocess bypass; label partial/uncontrolled exceptions; enable network-enabled cloud adapters only after enforcement review.

## Acceptance
- Bypass drills fail for every component marked controlled.
- Partial/uncontrolled components are accurately disclosed.
- No local capability depends on Gateway.
- Grants are component-, purpose- and destination-specific.
