# G2 — Network Gateway Service

**Depends on:** G1  
**Goal:** implement policy and mediation for explicitly approved network-enabled components.

## Scope
Component identity and request authorization; destination, purpose, direction and data-class rules; brokered credentials; activity records with secret redaction; approved network paths for Git and research; safe failure behavior that leaves Local Core usable; authorized Git, research and Agent Director publication/submission routes.

## Acceptance
- Allowed destinations work through approved route where enforcement claimed.
- Denied destinations fail and create audit event.
- Credentials are not exposed to prompts, sandbox files or logs.
- Rules are reviewable and attributable.
- Gateway failure does not interrupt local operations.
