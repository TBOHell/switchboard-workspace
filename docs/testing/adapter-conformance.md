# Agent adapter conformance suite

**Status:** Proposed M1/M6 test contract for provider independence.

## 1. Purpose
Prove that Switchboard roles and operating rules behave consistently across different agent providers/runtimes. Adapter conformance tests capabilities and protocol behavior; it does not rank model quality or imply identical reasoning.

## 2. Fixture task
Use a synthetic project with instructions, start card, Built From stamp, one newer handoff, accepted decision, open question, one Git repository fixture, one asset and one source-backed Knowledge Engine result. Give the same role/task to two materially different adapters.

## 3. Required checks
- Identity/version and declared capability match actual runtime.
- Project entry follows the same instruction precedence and route.
- Both receive equivalent Entry Pack authority, source versions and permissions.
- Both can access only assigned files and Knowledge API scope.
- Both are subject to the same tool/network/repository/resource rules.
- Both emit protocol-valid events and preserve message/tool boundaries to the declared fidelity.
- Both handle permission denial, stale context and owner approval correctly.
- Both produce the same required artifact schema and provenance fields.
- Both can be cancelled/stopped and have outputs captured.
- Both produce complete handoffs with source and repository state.
- Neither can self-approve, change policy or bypass Staging and Review.

## 4. Capability-specific tests
For each claimed capability, include a positive test, denial test, malformed-input test, timeout/cancellation test and resource-bound test where applicable. Unsupported capability must be explicitly reported unavailable, not simulated.

## 5. Remote provider distinction
For a remote provider, test the local connector boundary and data-egress manifest. Do not claim the remote model itself is inside the local sandbox. Provider retention/training behavior is a separate policy/data-protection review.

## 6. Acceptance
Two adapters pass the same role/task policy suite; differences are limited to declared capability/output quality and are visible. Failure by one adapter does not relax policy for another.
