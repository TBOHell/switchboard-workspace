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
Stable source ID; publisher/author; title; canonical URL or identifier; publication/update date when known; retrieval date/time; source type; exact locator (page, section, message, commit/path, timestamp); version key or content digest; origin group; access/reliability notes. Publication date and retrieval date are separate fields. A source version is immutable once registered.

## Claim and evidence
Each claim includes ID/text/type, one or more evidence objects, independence group, researcher attribution, optional calibrated confidence and limitations.

Each evidence object requires source ID, exact source version, locator and role (supporting, counter or context). Optional excerpt reference/quote digest can point to a separately stored excerpt. Evidence must not rely only on a source title or URL without a version/locator. Repeated sources from one origin share an independence group.

## Conflict
Claim IDs in conflict; sources/evidence; nature of disagreement; unresolved status; notes. Conflicts remain visible until reviewed.

## Conclusions
Conclusions are explicitly labelled as Researcher analysis and link to claim IDs. They are not automatically Verified or Decided.

## Validation
Reject claims without evidence; reject evidence without source version and locator; flag missing publication dates; distinguish publication/update date from retrieval date; detect duplicate source origins; require conflict reporting where incompatible evidence is present; preserve exact source locators. Researcher cannot set a final Decided state.
