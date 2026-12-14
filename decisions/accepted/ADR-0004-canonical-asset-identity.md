# ADR-0004: One canonical asset identity

**Status:** Accepted

**Decision:** Asset Registry owns one canonical record and ID per logical asset. Multiple projects reference that same ID; they do not create duplicate identities.

**Consequence:** Project asset lists are associations/references. Asset identity, revision and location remain distinct. Git remains revision authority for Git-tracked files.
