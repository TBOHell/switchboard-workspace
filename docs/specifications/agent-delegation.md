# Agent delegation and multi-agent coordination

**Status:** Proposed M6 coordination contract.

## 1. Purpose
Allow multiple specialized agents to work together without sharing uncontrolled authority, mutable workspaces or credentials. Coordination is an Agent Operations capability; it does not require agents to share one conversation or one provider.

## 2. Delegation record
A delegation binds parent session/task, child task, project, role, adapter eligibility, input context manifest, allowed outputs, permission ceiling, resource/time budget, stop conditions, dependency links and expected handoff schema.

A child cannot inherit broader permissions than the parent or project policy. Delegation itself does not grant access to parent scratch, conversation history or credentials.

## 3. Workspace isolation
Each write-capable child gets a separate worktree or staging workspace. Read-only shared source access is allowed only through declared read grants. Two writers never mutate the same worktree concurrently. Shared assets are read-only unless a task has an explicit isolated copy/revision target.

## 4. Coordination
Parent can create bounded subtasks, pass minimal context, receive status/handoffs and request revision. Child outputs return through Staging and Review. Parent may synthesize findings but cannot silently accept child output into authority. Dependency completion and source freshness are checked before synthesis.

## 5. Budgets and lifecycle
Parent allocates bounded concurrency, wall time, compute, storage and tool/network budgets. Child cancellation propagates according to explicit policy. Parent stop does not imply child output is discarded; capture partial outputs and clean up only after durable recording.

## 6. Conflict handling
Conflicting outputs remain separate submissions with provenance. Do not average contradictory claims or merge code changes automatically. Resolve by evidence/review and exact base versions. If shared source changes, dependent tasks become stale.

## 7. Acceptance
Two different adapters can execute separate tasks under same policy; child cannot exceed parent grants; worktrees do not collide; parent receives complete handoffs; cancellation and partial outputs are recoverable; synthesis traces to child artifacts and sources.
