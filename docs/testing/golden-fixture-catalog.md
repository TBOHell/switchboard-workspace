# Golden fixture catalogue

**Status:** Proposed synthetic fixture plan for Phase B test harness.

## Project fixture
A synthetic project contains:
- Two Git repositories with different remotes/branches.
- One Referenced asset root and one Managed asset fixture.
- A multi-project shared asset association.
- Human-readable instructions, start card, Built From stamp, decisions, open questions, routes and handoffs.
- One Agent Director allowlist and one intentionally excluded private note.

## Git fixtures
Clean, dirty, staged, untracked, detached, no-upstream, ahead, behind, diverged, shallow, submodule, LFS pointer, custom fetch refspec, malicious refspec targeting local branch, active rebase/merge and interrupted operation. Include local-only and remote-only commits with disjoint and overlapping changed paths so the status summary can explain what differs without integrating.

## Asset fixtures
Move, copy, replacement, revert, duplicate byte-identical files, symlink, case-only rename, unicode/spaces in path, inaccessible, offline removable path, missing, mid-read mutation, zero-byte file, large file and multi-file save package.

## Knowledge fixtures
Markdown with headings/anchors, Unicode text, duplicate syndicated article, contradictory claims, stale source version, PDF with page text, scanned PDF, image metadata, malformed metadata, encrypted PDF, Krita file metadata, unsupported CAD geometry, oversized/decompression-bomb archive and prompt-injection text.

## Agent fixtures
Two distinct adapter simulators; role/capability mismatch; duplicate/out-of-order events; partial message capture; cancellation at every state; timeout; resource exhaustion; crash/restart; stale Entry Pack; handoff with missing fields; malicious tool request; cross-project access attempt.

## Governance fixtures
Valid/invalid permission policy; approval replay; changed content digest; expired approval; stale base commit; rejected submission; partial apply failure; conversation deletion with single-source claim, multi-source claim, decision, derived summary and backup copy; Agent Director leakage/staleness; direct publication bypass attempt.

## Network/sandbox fixtures
DNS, IPv4, IPv6, raw socket, proxy, loopback, LAN, inherited FD, Unix socket, Core API token replay, credential path discovery, path traversal, symlink escape and Gateway termination.

## Fixture hygiene
Use synthetic names/content and generated assets. Never commit real user documents, personal information, private repository content, credentials or production tokens. Large binary fixtures should be generated during tests or stored through an approved test artifact mechanism.
