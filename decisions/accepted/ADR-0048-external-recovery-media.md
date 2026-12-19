# ADR-0048 — External recovery media and separate key custody

Accepted by the owner on 2026-12-18.

Use an encrypted external SSD for whole knowledge base recovery snapshots. Keep the recovery key separately under owner control, recoverable after loss of the computer. A copy on the same SSD or exclusively on the protected computer cannot serve as that independent key. Keep recovery secrets out of agents, logs, repository files and command arguments.

Before live use, explicitly identify the intended drive, confirm the recovery key can be retrieved independently, and verify an isolated restore with the original computer unavailable. A missing or mismatched drive must leave backup coverage visibly incomplete. Never silently substitute internal storage.

This selects the destination class and key separation. It does not authorize formatting a drive, choosing a physical device by discovery, provisioning live keys, or enabling automatic deletion. Encryption implementation, cadence and retention remain open.
