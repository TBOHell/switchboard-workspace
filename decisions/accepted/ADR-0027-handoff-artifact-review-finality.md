# ADR-0027 — Handoff artifact review finality

**Status:** Accepted  
**Date:** 2026-12-14

## Context

Handoff receipt, continuation and staged-artifact review are separate lifecycle operations. Review records currently use immutable first-writer-wins semantics per staging submission ID. The implementation must make the retry and declined-receipt behavior explicit so that a review cannot be silently replaced and a recipient's decision not to continue is not confused with artifact quality.

## Decision

- Each immutable staging submission ID can receive at most one review disposition.
- An exact retry by the same reviewer with the same disposition is idempotent.
- A different reviewer or a different disposition for the same submission ID conflicts. There is no supersede operation.
- A new review decision requires a new staging submission ID.
- A declined receipt blocks continuation, but does not block a separate artifact review by an independently authorized reviewer.
- Review approval remains only a review disposition. It does not apply, commit, push, merge or otherwise mutate authoritative project sources.
- Any future apply operation must atomically compare the submission's recorded BaseDigest with the current target base before applying.

## Consequences

Review history is immutable and deterministic, but the first authorized reviewer to record a disposition determines the outcome for that submission ID. A later reviewer cannot override that result. Receipt decline does not erase or suppress the independent review path. Reconsideration requires a new immutable staging submission.

This decision does not authorize an apply implementation, choose a persistence backend, or define IPC transport/authentication.
