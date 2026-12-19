# Switchboard

Switchboard is a local-first, multi-nodal, cross-pollinating knowledge environment that progressively develops, preserves and applies knowledge through ordinary project work.

This repository is the single active home for the complete Switchboard project: product definition, architecture, specifications, decisions, tests, documentation, and implementation.

## Current phase
**Phase B — implementation authorized.** M0 Foundations is implemented and has passed its development/CI acceptance suite. Existing M1 Agent Operations work is retained. Owner-approved knowledge-first V1 delivery now uses integrated cycles across Library/Asset Registry, Knowledge Engine, required Local AI Librarian and early graphical interface. See the handoff before selecting a task. Target-machine durability and isolation evidence remain explicit release gates; they are not claimed as complete.

## Start here
- [Foundational principles (start here)](docs/vision/foundational-principles.md)
- [Current engineering handoff](handoffs/2026-12-17-integrated-local-librarian.md)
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

## License
Copyright (C) 2026 Josiah Bell <josiahbell7@gmail.com>. Switchboard is free software under the [GNU Affero General Public License v3.0 or later](LICENSE), without any warranty. Third-party material is listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). See [CONTRIBUTING.md](CONTRIBUTING.md) before sending changes.

## M0 status
M0.1–M0.6 implementation is complete at the code/test level: private home initialization, safe writes, idempotency journal, single-instance Core lifecycle, local health IPC, explicit-input backup/restore, mixed-authority fixture and offline verification. Run `scripts/verify.sh` for the integrated suite and `scripts/verify-offline.sh` for the same suite inside an unprivileged network namespace. The latter passed locally; the hosted CI runner cannot create that namespace and records a skip. Target-filesystem crash/power-loss and target-storage restore drills remain outstanding. See [Phase B progress](status/phase-b-progress.md).
