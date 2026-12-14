# ADR-0025 — Session-scoped default-deny permissions

**Status:** Accepted  
**Date:** 2026-12-14

## Context

Switchboard separates roles, provider/runtime adapters, requested capability levels and actual authority. Treating a role, adapter identity or broad capability label as permission would create implicit privilege and make authorization difficult to audit. Managed sessions need narrowly scoped access to project resources and operations.

## Decision

- Authorization is default-deny. No matching explicit grant means deny.
- Every grant is scoped to one managed session, one project, one exact resource target and one exact operation.
- Writes, Git mutations and network access require explicit operation-level authorization.
- Resource and operation wildcards do not grant access.
- A grant for one session or project cannot authorize another.
- Terminal sessions cannot receive authorization.
- Role identity, adapter identity and requested capability levels are descriptive inputs only; none grants authority.

## Consequences

The permission resolver evaluates exact grants and returns an auditable decision result. Enforcement remains at the responsible subsystem boundary (Sandbox Manager, Tool Chest, Gateway, Repository Manager, Asset Library or Knowledge Engine). A resolver result alone is not enforcement.

The decision does not finalize the operation vocabulary, resource identity scheme, approval UX or approver authentication, persistence/audit format, grant expiry defaults, revocation, renewal, reuse or Gateway coupling. Those details remain open for explicit design and review.
