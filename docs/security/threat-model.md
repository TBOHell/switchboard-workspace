# Switchboard threat model

**Status:** Initial threat model; expand through G1 and implementation security reviews.

## Assets to protect
Original files/design assets; Git repositories/history/credentials; project instructions/decisions/handoffs; Knowledge Store/provenance/proposals; conversation content and derived claims; credentials/network authorization; agent/tool runtime; Agent Director source/projection; backup/recovery artifacts.

## Threat sources
Malicious/compromised agent or provider; prompt injection in documents, PDFs, websites, repositories or tool output; malicious Tool Chest component/dependency; accidental destructive operations; cross-agent manipulation or unauthorized delegation; network service compromise; malformed/oversized files and parser exploits; resource exhaustion/crashes; stale/poisoned knowledge; external misuse of Agent Director content.

## Trust boundaries
Host/sandbox; sandbox/tool runtime; Local Core/Gateway; agent/tool output; source/derived knowledge; Proposed/Verified/Decided; managed/external agent; authority/staging; local repository/remote.

## Required defenses
Least privilege and independent grants; default sandbox for managed sessions; no broad host mounts/engine sockets/credentials; network denied by default and destination-scoped; imported content/tool output treated as untrusted data not instructions; validate formats/paths/sizes/output contracts; review before accepting/publishing; track source versions; test prompt injection, exfiltration, memory poisoning, tool abuse and cross-agent escalation; audit without secret leakage; resource caps/cancellation; restore-tested backups and migration rollback.

## Security claims
Only claim controls verified on target OS/runtime. A config file, provider instruction, UI label or container boundary alone is not proof.

## Re-test triggers
Changes to adapters, tools, sandbox, mounts, Gateway policy, credentials, Agent Director, source ingestion, permissions or lifecycle trigger applicable security regressions and adversarial tests.
