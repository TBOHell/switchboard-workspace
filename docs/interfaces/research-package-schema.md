# Research Package schema — draft 0.1

**Status:** Proposed schema for owner review and M3/M6 contract implementation.

## Required top-level fields
- `schema_version`
- `package_id`
- `project_id`
- `task_id`
- `question`
- `scope`
- `created_at`
- `researcher` (role, adapter, session)
- `context_manifest` (project/Agent Director/source versions used)
- `sources[]`
- `claims[]`
- `conflicts[]`
- `method`
- `conclusions[]`
- `limitations[]`
- `proposed_relationships[]`
- `review_state`

## Source record
Stable source ID; publisher/author; title; canonical URL or identifier; publication date if known; retrieval date/time; source type; exact locator (page, section, message, commit/path, timestamp); version/fingerprint where available; access date; quoted/extracted evidence reference; reliability notes.

## Claim
Claim ID/text; claim category; supporting source references and locators; counter-evidence; confidence/limitations; independence group (same-origin duplicates share group); researcher attribution; proposed knowledge state (normally Proposed).

## Conflict
Claim IDs in conflict; sources; nature of disagreement; unresolved status; notes.

## Conclusions
Conclusions are explicitly labelled as Researcher analysis and link to supporting claims. They are not automatically Verified or Decided.

## Validation
Reject missing provenance; flag undated sources; distinguish publication date from retrieval date; detect duplicate source origins; require conflict reporting where incompatible evidence is present; preserve exact source locators. Researcher cannot set a final Decided state.
