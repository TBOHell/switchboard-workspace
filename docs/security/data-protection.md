# Data protection and privacy requirements

**Status:** Baseline requirements for public repository and product design.

## Public repository hygiene
This repository is public. It contains general Switchboard architecture/specification only. Do not commit credentials, personal information, private project content, confidential Agent Director projections, local paths containing usernames, or private provider configuration.

## Data minimization
- Send only context needed for an external agent's task.
- Agent Director uses allowlists and explicit publication approval.
- Research queries and external requests are treated as data leaving the Local Core.
- Logs store identifiers and safe summaries rather than full content unless explicitly required and protected.
- Conversation capture is visible and configurable.

## Secrets
Secrets are held by host-side brokers or appropriate secure stores. Do not expose reusable credentials to agent prompts, model context, sandbox mounts, source-controlled files or ordinary logs.

## Retention and deletion
Every persistent data class requires a retention owner, deletion semantics, backup aging behavior and impact analysis. Conversation/data lifecycle details require owner-approved specification before M6 implementation.

## External sharing
No content becomes externally accessible merely because a projection generator can read it. Each publication identifies destination, audience, content manifest, source versions, approver and revocation/expiry behavior.
