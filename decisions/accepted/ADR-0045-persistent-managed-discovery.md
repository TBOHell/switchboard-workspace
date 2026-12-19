# ADR-0045 — Persistent discovery of managed documents

Accepted by the owner on 2026-12-18.

Remember successfully imported documents and their project associations across restarts. For the authenticated local owner, use the current active project declaration, durable registry and matching completed import evidence to reconstruct the managed document list. Honor explicit restrictions. Never rewrite a project manifest to add permissions or silently redirect a restored root.

Discovery identifies documents for selection. It does not confer access to contents, automatic indexing, agent access or mutation rights. Require fresh ADR-0042 consent for retrieval. A pending, mismatched or unverified registration must stay out of normal discovery. Keep independent recovery available. Driver selection, target verification and live deployment remain separate.
