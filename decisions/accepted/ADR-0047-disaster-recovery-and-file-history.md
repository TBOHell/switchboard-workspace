# ADR-0047 — Knowledge base recovery and selective file history

Accepted by the owner on 2026-12-18.

Switchboard requires a coherent recovery point for the entire knowledge base and independent recovery tools usable after failure of the application or its computer. Include current managed originals, identities, revisions, relationships, source evidence, project records, approved retained history and all other non-rebuildable knowledge. Identify anything excluded, externally protected or awaiting rebuild. Never label partial coverage complete. A copy on the same SSD alone cannot protect against loss of that SSD.

File history is optional per asset. With history off, the current version remains in scope at each disaster snapshot. Earlier disaster snapshots may therefore still contain older content. Explain this distinction before retention decisions. Opting in preserves verified versions from that point forward. Reuse identical retained content within an authorized scope. Never infer permission to inspect another asset from a matching digest.

Show storage consumption for current documents, records, retained history and recovery copies. Distinguish logical bytes, allocated space and shared content. Require explicit approval for deletion or replacement. Restore to an isolated area first. Revalidate permissions and physical bindings separately.

No live destination, credential, schedule, encryption implementation, retention period or automatic cleanup is selected here. A complete restore drill on independent storage remains a deployment gate.
