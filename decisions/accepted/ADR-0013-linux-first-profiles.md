# ADR-0013: Linux-first deployment profiles

**Status:** Accepted

**Decision:** Linux is the initial platform. Application is primary presentation, Workspace second and Headless third. All profiles use the same Local Core.

**Consequence:** Avoid unnecessary platform lock-in, but scope the first release to Linux. Headless does not imply network listening.
