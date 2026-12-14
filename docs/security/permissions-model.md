# Permissions and authorization model

**Status:** Independent grants and least privilege adopted; policy syntax and approval binding remain open.

## Permission dimensions
1. **File:** paths/assets/repositories and read/write/delete modes.
2. **Tool:** tool IDs, versions and permitted capabilities.
3. **Network:** destinations, purpose, direction and data classes via Gateway.
4. **Repository:** inspect, fetch, branch/worktree, commit, push, merge, rebase, reset, delete and protected operations.
5. **Resources:** CPU, memory, storage, process count, concurrency, duration and rate limits.

A grant in one category does not imply grants in another.

## Resolution
Agent Operations resolves system safety policy, project authority/policy, role requirements, adapter capability, task grants and approval/expiry. Effective permission is the intersection of policy and technically available enforcement. Adapter cannot expand authority.

## Approval binding
Approval identifies actor/session, operation, target, parameters/content fingerprint where practical, destination, expiry and preconditions. Change in target or parameters requires new approval. Reuse/expiry is rejected.

## Enforcement labels
- Enforced: tested mechanism denies violations.
- Partially enforced: some paths/operations controlled; limitations recorded.
- Declared-only: configuration/instructions exist but technical restriction unproven.
- Unavailable: no practical mechanism.
UI shows actual state.

## Defaults
Network denied unless approved; file access limited to assigned paths; tool use separately approved; repository writes/integration separately granted; credentials never placed in prompts or broad sandbox mounts.

## Owner gates
Approval required for defined destructive operations, protected-branch integration, broad permission changes, Agent Director publication, provenance-impacting deletion and other policy-designated actions.
