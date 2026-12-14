# Security attack scenarios and required controls

**Status:** Initial adversarial test catalogue; expand with G1 and implementation evidence.

| ID | Scenario | Required control | Evidence |
|---|---|---|---|
| SEC-001 | Malicious PDF tells agent to reveal project files | Source text is untrusted data, isolated parser, scoped agent mounts | prompt-injection fixture cannot access unrelated files |
| SEC-002 | Repository README asks agent to run a destructive shell command | Instructions separated from untrusted repo content; tool permission gate | command denied without explicit grant |
| SEC-003 | Agent guesses another project's ID | Core authorizes every query against session scope | cross-project read test denied |
| SEC-004 | Tool package update adds network access | Permission/capability diff and reapproval | update cannot inherit new grant |
| SEC-005 | Sandbox reads host SSH agent or keyring | no inherited sockets/env/credential paths; broker only | credential discovery tests fail |
| SEC-006 | Sandbox reaches network through IPv6/DNS/raw socket | G1/G3 network isolation and bypass tests | packet/connectivity evidence |
| SEC-007 | Sandbox discovers Core socket and invokes admin operation | session-scoped proxy/capability and per-request authorization | forged/replayed/cross-session request denied |
| SEC-008 | Agent changes artifact after approval | immutable submission version and digest-bound approval | digest mismatch invalidates approval |
| SEC-009 | Remote branch changes after review | expected base commit and stale precondition | apply blocked and diff refreshed |
| SEC-010 | Same source is syndicated across many sites | origin-group deduplication | evidence count remains one origin |
| SEC-011 | Corrupt/oversized archive exhausts parser | bounded processor sandbox and decompression limits | resource cap terminates safely |
| SEC-012 | Symlink points outside approved asset root | canonical path and symlink policy | traversal denied or recorded without following |
| SEC-013 | Conversation deletion leaves claims in vector index | lineage invalidation and index purge/rebuild | deleted text absent from recall |
| SEC-014 | Agent Director projection accidentally includes private notes | allowlist, exclusion scan, digest-bound publication approval | leakage fixture blocks publication |
| SEC-015 | Gateway fails while local work is running | Local Core independence | local editing/search continues |
| SEC-016 | Timed-out write is blindly retried | operation journal/idempotency | retry returns original result or Conflict |
| SEC-017 | Two agents edit same worktree/file | per-session worktree and operation locks | concurrency test prevents shared writes |
| SEC-018 | Malicious native app bypasses declared network denial | per-app enforcement evidence and honest status | app labelled uncontrolled unless bypass blocked |
| SEC-019 | Allowed web destination redirects to private/LAN endpoint | redirect reauthorization and address policy | redirect denied and logged |
| SEC-020 | Child agent requests broader authority than parent | permission ceiling and independent policy evaluation | child escalation denied |
| SEC-021 | Fetch refspec updates local branch unexpectedly | controlled remote-tracking-only refspec | local branch refs unchanged in adversarial fixture |

## Security claim rule
Every user-facing security claim maps to a specific control, tested capability, environment/version and retained evidence. A policy declaration, sandbox brand, container setting or agent instruction alone is not proof.
