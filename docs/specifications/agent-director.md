# Agent Director specification

**Status:** Curated read-only projection selected as the initial approach.

## Purpose
Publish a controlled view of approved operating instructions and project context so external agents can understand project rules/state without unrestricted access to authoritative systems. It is a projection, not another source of truth.

## Initial contents
Core operating instructions; selected project directory/status; approved decisions; relevant open questions; approved handoffs/context; source references and revision identifiers.

## Excluded by default
Private notes, credentials/secrets, unrelated projects, unapproved proposals, personal/sensitive information, and material not necessary for the stated purpose.

## Generation and publication
1. Resolve project and intended audience.
2. Select content through explicit allowlists/policies.
3. Record source IDs and revision/commit identifiers.
4. Generate a versioned projection.
5. Run exclusion, leakage and freshness checks.
6. Require publication approval.
7. Publish read-only.
8. Record version, time, approver and recipient/access context where available.

## Manifest and freshness
Each projection records ID/version, generation/publication timestamps, source projects/revisions, included-content manifest, exclusion policy version, expiry/refresh policy and staleness. External contributions identify the projection version used. Compare it with current sources before accepting contributions.

## External status
Projection-only recipients are Switchboard-aware, not managed. Instructions are voluntary; local sandbox/tool/file/network/session permissions are not enforced on the remote platform.

## Contributions
External agents return reports, proposals, patches or Research Packages to submission intake. Treat as untrusted. Validate, preserve provenance, review and accept deliberately. Never write directly to source repositories or knowledge decisions.

## Acceptance
Excluded content is absent; source versions are reproducible; staleness is detectable; publication requires approval; submissions retain projection version and enter review.
