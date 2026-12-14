# Permissions and authorization model

**Status:** Independent grants and least privilege adopted; selector syntax and approval binding remain open.

## Permission dimensions
1. **File:** paths/assets/repositories and read/write/delete/execute modes.
2. **Tool:** tool IDs, exact versions and permitted capabilities/parameters.
3. **Network:** destinations, purpose, direction and data classes via Gateway.
4. **Repository:** inspect, fetch, branch/worktree, commit, push, merge, rebase, reset, delete and protected operations.
5. **Knowledge:** project/source/item scope and recall/excerpt/propose/verify/decide authority.
6. **Publication:** Agent Director destination/audience and data classes.
7. **Resources:** CPU, memory, storage, process count, concurrency, duration and rate limits.

A grant in one category does not imply grants in another.

## Resolution
Agent Operations resolves system safety policy, project authority/policy, role requirements, adapter capability, task grants and approval/expiry. Effective permission is the restrictive intersection of policy and technically available enforcement. Any applicable deny wins; adapter cannot expand authority.

## Approval binding
Approval identifies reviewer authority, actor/session, operation/version, exact target, parameters/content fingerprint where practical, destination, expected base/source version, expiry and preconditions. Change in target or parameters requires new approval. High-impact/destructive approvals are single-use by default. Reuse/expiry is rejected.

## Enforcement labels
- Enforced: tested mechanism denies violations.
- Partially enforced: some paths/operations controlled; limitations recorded.
- Declared-only: configuration/instructions exist but technical restriction unproven.
- Unavailable: no practical mechanism.
UI shows actual state per capability.

## Defaults
Network denied unless approved; file access limited to assigned roots; tool use separately approved; repository writes/integration separately granted; knowledge verification/decision separately authorized; publication reviewed; credentials never placed in prompts or broad sandbox mounts.

## Owner gates
Approval required for defined destructive operations, protected-branch integration, broad permission changes, Agent Director publication, provenance-impacting deletion and other policy-designated actions.
