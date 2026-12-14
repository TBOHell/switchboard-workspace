# Staging and Review specification

**Status:** Adopted boundary between agent output and accepted project material.

## Purpose
Control the transition between agent/tool/external output and content accepted into authoritative repositories, Library locations, project records or Knowledge Engine states.

## Output classes
Git patch/branch/worktree changes; new/modified design assets; documents/generated files; Research Packages; knowledge claims/relationships; tool outputs/conversions; Agent Director publication candidates.

## Workflow
Receive output with task/agent/project/context; store in scoped staging; validate type/format/size/security signals; compare source/target version; run tests and permission checks; present diff/preview/evidence/limitations; obtain required approval; apply through Repository Manager, Library, project-record or Knowledge API; record disposition; retain/clean staged output by policy.

## Acceptance rules
- Agent output does not become authoritative automatically.
- Research remains Proposed until verified/decided through the Knowledge Engine process.
- Git integration uses Repository Manager and project branch policy.
- Asset outputs create revision/new asset according to registry rules.
- Destructive changes and protected-branch integration require explicit approval.
- External submissions are untrusted.
- Approval binds to exact operation, content/target and parameters; changed parameters invalidate approval.

## Conflicts
If source changes since work began, submission is stale and must be revalidated. Never apply patch to unknown/mismatched base without explicit resolution.

## Acceptance
Every submission identifies origin/project/task/base version; review shows exact changes and target; approval is bound to content/target; rejected output changes no authority; duplicate submissions are safe; partial acceptance and recovery are documented.


## Handoff receipt is not artifact approval

Receiving or declining a handoff records only whether the recipient received the continuation snapshot. It does not approve, reject or apply any changed artifact listed in that handoff. Staged outputs require their own exact submission ID/digest, validation and separate reviewer disposition. An approved review still requires a separate authority-specific apply and verification operation.
