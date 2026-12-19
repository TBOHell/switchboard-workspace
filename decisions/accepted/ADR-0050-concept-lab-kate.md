# ADR-0050 — Owner-operated Kate launch in Concept Lab

Accepted by the owner on 2026-12-19 for the isolated Concept Lab.

## Context

Cycle 1 calls for native opening and Cycle 3 calls for reviewing edits. [ADR-0042](../accepted/ADR-0042-reference-retrieval-permissions.md) excludes native launch from read consent. [ADR-0046](../accepted/ADR-0046-managed-external-revisions.md) covers review after an external edit. This decision covers the intervening handoff to one native application under the [tool contract](../../docs/specifications/tool-chest-contract.md).

## Decision

Keep double-click in the internal read-only viewer. Offer **Edit in Kate** only for an open, current, managed plain text or Markdown document in the isolated Concept Lab. Require one separate confirmation for each launch. Identify the saved copy, project, revision and editor. State that Kate runs as the desktop user and can write the managed copy, retain recent files or backups, use plugins and continue after Switchboard closes.

Core binds a one-use request to the exact owner, session, asset, approved location, revision, file evidence and editor identity. Recheck authorization, stable file evidence, path and executable immediately before launch. Refuse unresolved, shared, stale, missing, aliased or changed targets. No shell, arbitrary command, file association, caller-supplied executable or fallback. Do not forward Core handles, credentials or unrelated application state. No agent operation or new Switchboard network grant.

Keep the editor separate from registration. After a save, review the revision under ADR-0046. A launch success cannot establish a save, file stability, editor closure or restored contents.

## Alternatives and consequences

Keeping the current reader and editing separately through Dolphin requires no new launch capability. A default application handler would widen the set of tools under evaluation. An embedded editor would require a separate write and recovery design.

The native editor is outside Switchboard enforcement. Desktop permissions, plugins, existing processes, session restoration and races between checking a path and the editor opening it remain limitations. Closing Switchboard cannot revoke access already given to the editor. This decision selects no production editor or general tool installation policy.

## Affected components and evidence

Core, Library, Tool Chest and the desktop preview. Before enabling the action, record local package provenance and executable identity. Test cancelled, replayed, changed, ambiguous and unauthorized launch requests with a recording adapter. Verify one exact argument, safe handling of spaces and punctuation, editor replacement and absence of inherited private handles. Use disposable documents to test actual KDE behavior, edits and independent recovery. Keep target evidence separate from development-host results.
