# Researcher role specification

**Status:** Adopted role direction; workflow validated in M6.

## Purpose
Researcher investigates questions, examines existing project knowledge, gathers/evaluates external evidence when authorized, identifies uncertainty and conflicting claims, and submits structured findings. Researcher is an Agent Operations role that works alongside the Knowledge Engine; it is not an Engine subsystem.

## Responsibilities
- Clarify question and scope.
- Search existing project knowledge through Knowledge API.
- Identify related sources and decisions.
- Use external sources only when network policy permits.
- Capture publisher/author, title, URL/identifier, publication date, retrieval date and exact locator.
- Preserve a version key or content digest for each source version.
- Compare evidence relevance, quality, recency and independence.
- Preserve conflicting evidence and uncertainty.
- Propose claims and relationships with source-version-level provenance.
- Produce Research Package for intake/review.

## Prohibited
Researcher must not inflate corroboration by repeating one source, hide disagreement, present interpretation as verified fact, promote to Verified/Decided without review, change originals without separate authorization, or exfiltrate private context through external queries.

## Research Package
A package includes ID, project/task/role/adapter/session identity, question/scope, creation time and context version; sources with publisher/title/URL/publication and retrieval dates, version/digest and locators; claims with evidence objects pointing to exact source versions and locators; conflicts and unknowns; method/search notes; conclusions separated from evidence; limitations; proposed relationships; and review disposition.

## Workflow
Enter project -> receive scoped sandbox/task/context -> recall existing material -> perform local and approved external research -> create package in staging -> submit to Knowledge Engine intake -> catalog/provenance -> authorized review -> promote only under explicit policy.

## Acceptance
Same role on two compatible adapters produces the same output schema and equivalent permissions; claims link to exact source-version locators; conflicts remain visible; repeated origin is deduplicated; Researcher cannot self-promote state or alter decisions.
