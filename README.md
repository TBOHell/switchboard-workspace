# Switchboard

Switchboard is a local-first environment for working with projects, files, knowledge, tools, and agents.

This repository is the single active home for the complete Switchboard project: product definition, architecture, specifications, decisions, tests, documentation, and implementation.

## Current phase
**Phase B — implementation authorized.** Work is beginning with M0 Foundations on task branches. The Phase A specification remains the baseline; unresolved decisions continue to block only the milestones that depend on them.

## Start here
- [Product definition](docs/vision/product-definition.md)
- [Requirements](docs/vision/requirements.md)
- [Architecture](docs/architecture/overview.md)
- [Component boundaries](docs/architecture/component-boundaries.md)
- [Project authority](docs/architecture/project-authority.md)
- [Documentation map](docs/README.md)
- [Build roadmap](docs/implementation/roadmap.md)
- [Open questions](status/open-questions.md)
- [Decision register](status/decision-register.md)
- [Phase B progress](status/phase-b-progress.md)

## Working rules
- This is the only active Switchboard repository.
- Existing repositories are not to be modified, migrated, renamed, or deleted as part of this work.
- Switchboard is agent-agnostic: roles, adapters, and permissions are separate.
- The Local Core must remain useful without the Network Gateway or external services.
- Git-native projects retain normal Git workflows and active remotes under explicit project policy.
- Authority is declared per project and information type.
- Original work, provenance, and history are protected.
- Every managed session has a local session-scoped enforcement boundary. Local runtimes/tools execute inside it; remote inference is externally hosted and only locally mediated.
- Agent Director-only external agents are Switchboard-aware, not automatically managed.
- Do not commit credentials, private project data, personal information, or secret configuration to this public repository.
- Do not merge implementation branches into `main` without explicit owner approval.

## M0 status
The initial Go foundation provides home-directory initialization, atomic record replacement, a durable idempotency journal, single-instance Core lifecycle, local health IPC, explicit-input backup/restore, and a mixed-authority acceptance fixture. Run `scripts/verify.sh` for the integrated local test and lifecycle smoke test. `scripts/verify-offline.sh` additionally requires an OS network namespace; it exits 77 when the host cannot provide one. See [Phase B progress](status/phase-b-progress.md) and the [backup bundle format](docs/implementation/backup-bundle-format.md).
