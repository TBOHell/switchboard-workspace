# ADR-0008: Managed agents are sandboxed by default

**Status:** Accepted

**Decision:** Every Switchboard-managed agent session executes in an isolated environment by default, including read-only sessions. Sandbox is a policy/enforcement boundary, not synonymous with a container.

**Candidates:** Rootless Podman is first container candidate; Bubblewrap is lightweight candidate; VM-based isolation may be evaluated later. Final backend follows G1 target-machine evidence.

**Consequence:** If required isolation is unavailable, Switchboard refuses execution or requires explicit owner-approved lower assurance; never silently downgrades.
