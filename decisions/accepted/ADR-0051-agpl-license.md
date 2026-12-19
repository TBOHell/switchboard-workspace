# ADR-0051 — License Switchboard under AGPLv3

Accepted by the owner on 2026-12-19.

## Context

This repository has been public since 2026-12-14 without a license, so others could read it but had no general permission to reuse it. [IP1](../../docs/implementation/milestones/IP1-licensing-and-patent-review.md) asked for a licensing and patent direction before adding one.

## Decision

License Switchboard under the GNU Affero General Public License, version 3 or later (`AGPL-3.0-or-later`). This covers the code, documentation and other original material in this repository. Third-party material keeps its own license, listed in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).

The owner does not plan to seek patents on Switchboard. Publishing no longer waits on a filing decision.

## Alternatives and consequences

Permissive licenses (MIT, Apache-2.0) would allow closed modified versions. Noncommercial licenses are not open source. AGPLv3 requires people who distribute a modified version, or let users interact with one over a network, to offer those users its source. Companies may use Switchboard without paying if they follow the license.

The owner keeps the copyright, so separate commercial terms remain possible. None are offered now. Offering them for a version containing outside code would need permission from its authors, so outside code is not merged until contribution terms are chosen.

Versions released under this license stay available under it. Public disclosure may limit later patent options.

## Affected components and evidence

Whole repository. On 2026-12-19, every commit in local history was by the owner or the GitHub formatting bot. The one declared Go dependency and the source of the seccomp allow list are Apache-2.0, which is compatible with AGPLv3.
