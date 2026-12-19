# Switchboard

Switchboard is a local-first environment for working with projects, files, knowledge, tools, and agents.

This repository is the single active home for the Switchboard project: product definition, architecture, specifications, decisions, tests, documentation, and implementation.

## Project status

Phase A — complete specification — is in progress.

Phase B — software implementation — begins only after the specification has been reviewed and approved.

## Working rules

- Treat this repository as the authoritative Switchboard project workspace.
- Preserve agent-agnostic architecture: providers and runtimes connect through adapters; roles and permissions are defined by Switchboard.
- Keep the Local Core useful without the Network Gateway or external services.
- Preserve normal Git workflows for Git-native projects.
- Define authority per project and information type; do not assume one universal storage location.
- Protect original user work, provenance, and history.
- Do not place credentials, private project data, or personal information in this public repository.
- Do not modify other repositories as part of this project unless explicitly authorized.

The detailed specification is being authored on a dedicated Phase A working branch.

## License
Copyright (C) 2026 Josiah Bell <josiahbell7@gmail.com>. Switchboard is free software under the [GNU Affero General Public License v3.0 or later](LICENSE), without any warranty. Third-party material is listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). See [CONTRIBUTING.md](CONTRIBUTING.md) before sending changes.
