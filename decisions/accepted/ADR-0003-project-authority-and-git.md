# ADR-0003: Project-specific authority and Git-native workflows

**Status:** Accepted

**Decision:** Authority is declared per project and information type. Git-native projects retain normal remotes, branches, commits, worktrees, fetch, push and merge under project policies. Switchboard does not force all project files into one local-only store.

**Fetch rule:** Fetch-on-entry is the default when project/network policy permits. Fetch updates remote references and reports status; it does not merge, rebase, push or alter working files.

**Consequence:** A project can combine Git repositories, Library assets, project records and Knowledge Engine derivatives. Git remotes are not complete backups of mixed projects.
