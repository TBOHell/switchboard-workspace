# Knowledge Engine retrieval and recall

**Status:** Proposed M3 retrieval contract.

## 1. Retrieval purpose
Recall is the source-backed reference capability used by the person, the Local AI Librarian, and authorized agents to locate relevant source material and previously accepted knowledge. The Local AI Librarian is the primary user-facing consumer under [ADR-0030](../../decisions/accepted/ADR-0030-knowledge-first-product-core.md). Retrieval is not a truth oracle. Every result exposes evidence, state, freshness and limitations.

## 2. Retrieval pipeline
1. Resolve actor/session/project scope.
2. Validate query and bounded filters.
3. Apply source and project access policy before content retrieval.
4. Search exact metadata and FTS5 indexes.
5. Retrieve authorized existing concept/alias/relationship connections through deterministic traversal; add local semantic retrieval and contextual ranking as appropriate. Semantic retrieval is additive; exact techniques remain evidence-dependent.
6. Deduplicate chunks by source/version/locator and group shared origins.
7. Rank results using a versioned ranking policy.
8. Retrieve bounded excerpts from authorized source versions.
9. Attach provenance, freshness, state and processing warnings.
10. Return result set with cursor and query-policy version. Use inference for unresolved meaning/context, not repeated established retrieval.

## 3. Result contract
Each result contains source ID/type/title, exact version/fingerprint, locator, excerpt or content reference, knowledge item IDs, state, confidence metadata if present, freshness, processor/version, origin group, access scope and relevance score metadata. Relevance score is not confidence or verification.

## 4. Ranking
Initial search uses deterministic FTS5 ranking with a documented tokenizer and ranking configuration. Ranking changes are versioned. Semantic ranking is optional and additive; it must not hide exact matches or become the only retrieval path. Freshness, source quality and verification state may be exposed as separate signals rather than silently blended into one opaque score.

## 5. Conflicts and evidence
Conflicting claims are shown together where relevant. Repeated content from one origin is grouped as one evidence origin. A Verified or Decided state does not erase contradictory source records; it records an authorized assessment/decision with provenance.

## 6. Stale/missing sources
Stale, missing, inaccessible and unavailable are distinct. A stale result may be returned with a warning if useful, but never labelled current. A missing source reference remains visible as broken provenance. Do not silently substitute a different version.

## 7. Security
Search snippets can contain prompt injection or malicious instructions. Treat all retrieved content as untrusted data, preserve source boundaries and never splice source text into privileged instruction channels. Agents must cite exact sources in claims and handoffs.

## 8. Acceptance
Existing authorized nodes/edges remain searchable without inference; access checks apply at every hop. Usage improves relevance independently of verification and authority, with deduplication/correction.
Unauthorized records never appear in results/snippets; exact locator/version is present; stale state visible; same-origin duplicates grouped; conflict records remain discoverable; FTS rebuild produces equivalent hits for fixed corpus/configuration.
