# Agent Director projection manifest — draft 0.1

**Status:** Proposed schema; publication transport and access model remain open.

## Purpose
Describe exactly what an external agent projection contains, where it came from, what was deliberately excluded, and how current it is.

## Required fields
- Schema version, projection ID and projection version.
- Target project/audience and stated purpose.
- Generated and approved/published timestamps.
- Generator version and exclusion-policy version.
- Included content entries: content ID/type, source path or logical locator, source revision/commit, source state and content digest.
- Exclusion summary by rule/category (do not disclose the excluded secret itself).
- Relevant project status and handoff IDs.
- Expiry/refresh recommendation and freshness state.
- Approver identity and publication destination/reference.
- Submission instructions and expected return metadata.

## Publication constraints
Projection is read-only. Publication is explicit and approval-gated. No credentials, private notes, unrelated projects, unapproved proposals or personal data by default. A public repository does not automatically authorize public publication of project content.

## Freshness
A projection is current only relative to its declared source manifest. Any changed source or policy marks it stale until regenerated/reviewed. Submissions identify the exact projection version used.

## Acceptance
A projection can be reproduced from its manifest; excluded content is absent; stale state is detectable; publication is attributable; and a returned submission links to the projection version.
