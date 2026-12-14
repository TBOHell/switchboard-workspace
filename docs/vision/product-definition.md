# Switchboard product definition

**Status:** Adopted product direction. **Phase:** A — specification.

## Purpose
Switchboard is a local-first environment for working with projects, files, knowledge, tools, and agents in one coordinated system. It is not merely an agent chat interface, asset browser, editor, or generic workflow runner. It connects a person's work and accumulated knowledge with tools and agents that can inspect, change, understand, and extend that work under explicit authority and permission rules.

The product enables a person to:
- Organize projects combining Git repositories, ordinary files, design assets, datasets, conversations, and external references.
- Open and edit original work in appropriate native applications.
- Search and understand project material.
- Preserve sources, revisions, decisions and work history.
- Assign specialized work to different agents without provider lock-in.
- Run managed agents in isolated environments with explicit capabilities.
- Review and accept agent-produced changes deliberately.
- Continue useful local work when the network is unavailable.

## Product model
One Local Core provides the shared project, file, knowledge, tool and agent capabilities. Multiple human interfaces and agent adapters use the same core contracts. An optional Network Gateway controls approved network-enabled components but is not required for local functionality.

Profiles over the same core:
- **Application:** normal windowed Linux application; primary.
- **Workspace:** full-screen project-oriented environment.
- **Headless:** local services without GUI. Headless does not imply a public listener, network server, remote desktop or remote-work feature.

## Principles
1. Local-first, network by exception.
2. Authority is explicit per project and information type.
3. Git-native projects retain normal Git workflows subject to project policy.
4. Original work is protected; the Knowledge Engine does not replace it.
5. Agent roles and operating contracts are provider-independent.
6. Managed agent sessions are isolated by default, including read-only sessions.
7. Evidence has provenance; confidence is distinct from verification.
8. Agent output is staged and reviewed before acceptance.
9. Declared capabilities are distinct from technically enforced capabilities.
10. Important state changes are observable and recoverable.

## Primary workflows
- **Project work:** enter a project and work with its repositories, assets, knowledge, tools and agents under declared rules.
- **Git-native development:** inspect a repository, fetch remote references when authorized, work in a branch/worktree, test, and review integration. Fetch never merges or changes working files.
- **Design work:** open an asset in a native tool, register stable saved revisions, and refresh derived understanding without altering the source.
- **Knowledge exploration:** retrieve source-linked information, explore relationships and propose findings; verification and decisions remain separate.
- **Research:** Researcher investigates local and approved external sources and submits a sourced Research Package.
- **External collaboration:** external agents receive a curated read-only Agent Director projection and return submissions for review.

## Non-goals
No built-in remote desktop streaming, remote application execution, remote GUI/session management, multi-device simultaneous editing, or network file sync as a substitute for Git or declared storage. Switchboard does not replace specialist CAD/creative applications, silently train models on user material, automatically publish private context, or automatically promote agent interpretations to verified facts or decisions.

## Technology direction
Linux first; Go core; SQLite selected; FTS5 initial full-text search. The Go SQLite driver is open pending target-machine benchmarks. Rootless Podman is the first container-runtime candidate; Bubblewrap is a lightweight candidate; G1 must validate enforcement and compatibility on target hardware.

## Success
A person can manage mixed projects without surrendering control of originals, use different agents under one operating contract, understand information provenance and freshness, isolate managed work, review changes before acceptance, and continue local work without networking.
