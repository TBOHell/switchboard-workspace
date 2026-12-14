# Managed agent session state machine

**Status:** Proposed normative lifecycle contract for Phase A review.

## 1. States
- **Requested:** task received but not authorized or provisioned.
- **Resolving:** project, role, adapter, authority, context and policy being resolved.
- **Denied:** request cannot proceed under policy; terminal.
- **Preparing:** sandbox/workspace/resources are being provisioned.
- **Ready:** validated session pack and sandbox are available; adapter has not begun task execution.
- **Running:** adapter is executing.
- **Waiting:** adapter requires user input, permission approval or external event.
- **Stopping:** cancellation/stop requested; cleanup not yet complete.
- **Capturing:** output, conversation, logs and handoff artifacts are being durably recorded.
- **Completed:** successful terminal state.
- **Failed:** terminal failure with reason and captured partial output where safe.
- **Cancelled:** user/policy cancellation terminal state.
- **Interrupted:** process/host failure left session incomplete; recovery inspection required.

## 2. Allowed transitions
Requested -> Resolving  
Resolving -> Denied | Preparing  
Preparing -> Ready | Failed | Cancelled  
Ready -> Running | Cancelled | Failed  
Running -> Waiting | Stopping | Capturing  
Waiting -> Running | Stopping | Cancelled | Failed  
Stopping -> Capturing  
Capturing -> Completed | Failed | Cancelled | Interrupted  
Interrupted -> Capturing after recovery inspection, or Failed/Cancelled

Invalid transitions are rejected and audited. Terminal sessions are immutable; continuation creates a new session linked to prior handoff/checkpoint.

## 3. Start protocol
Before adapter launch:
1. Validate project/task/role/adapter compatibility.
2. Resolve authority and current instruction versions.
3. Resolve file/tool/network/repository/resource grants independently.
4. Determine enforcement requirements and sandbox profile.
5. Inspect repository state; fetch only if separately authorized.
6. Create isolated workspace/sandbox.
7. Prepare versioned session pack with minimal context and output contract.
8. Record start event and launch adapter.

Adapter does not receive broad host permissions or credentials.

## 4. Runtime controls
Session tracks wall-clock, CPU, memory, storage, process count, tool calls and network requests where measurable. Limits have hard/soft semantics. Hard limit triggers stop/cancel and capture. User can pause only if adapter/runtime supports a safe pause; otherwise Waiting is not represented as paused.

Permission escalation is a new authorization request. Existing session context does not automatically grant it. Material scope change requires re-resolution or new session.

## 5. Stop and exit
Stop request moves to Stopping and signals adapter/process group. Enforce grace period then terminate according to tested backend. Capture partial output before deleting scratch resources. Revoke grants, close brokered handles and remove temporary credentials. Cleanup is idempotent and leaves a recovery record if it fails.

## 6. Recovery
On restart, inspect non-terminal sessions and sandbox/worktree state. Never blindly restart a task or replay tool actions. Mark Interrupted, preserve scratch and outputs, determine whether side effects occurred, and present recovery choices under policy.

## 7. Acceptance
Test all legal/illegal transitions, duplicate stop, cancellation at each provisioning stage, adapter crash, host restart, timeout, limit exhaustion, partial output, cleanup failure and continuation from handoff.

