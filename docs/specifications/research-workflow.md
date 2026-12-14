# Researcher workflow and evidence evaluation

**Status:** Proposed detailed workflow; Researcher role itself is accepted.

## 1. Task preparation
Research task defines question, scope, required depth, allowed source classes, freshness requirements, network destinations, data permitted to leave the Local Core, time/resource budget, output schema and acceptance criteria. Ambiguous scope is clarified before external requests.

## 2. Existing-knowledge pass
Researcher first queries Knowledge API and project records. It records relevant decisions, prior research, stale records, unresolved questions and evidence gaps. It must not treat a prior agent summary as equivalent to the underlying source.

## 3. External research
External access is only through approved Gateway operations. Each request records destination, query/payload class, time and policy decision. Avoid sending private project content unless that exact data class and destination are approved. Prefer primary sources and record original publication date separately from retrieval date.

## 4. Evidence evaluation
For each source record:
- Identify author/publisher and source type.
- Capture canonical identifier and exact locator.
- Record publication/update date and retrieval date separately.
- Preserve a source version key/content digest; if a remote source is mutable and no version exists, capture a digest of retrieved content.
- Distinguish direct observation, primary record, secondary reporting and opinion.
- Assess relevance to the claim, methodological quality, recency and known limitations.
- Identify common origin/ownership so syndicated copies do not count as independent.
- Record contradictory and missing evidence.
- Avoid numeric confidence unless the rubric is defined and calibrated.

For each claim, create one or more evidence objects that point to an exact source version and locator. Mark each as supporting, counter-evidence or context. A claim without evidence is rejected at intake.

## 5. Findings
Separate direct source observations, extracted claims, Researcher analysis, unresolved conflict and recommendation. Every conclusion links to evidence and limitations. Researcher output remains Proposed pending review.

## 6. Intake and review
Validate package schema and locators; deduplicate source identities; attach provenance; retain original package; create Proposed knowledge records; assign review state. Reviewers may request more evidence, verify a claim, reject it or create a Decided project record under authority policy.

## 7. Acceptance
Research task has a complete source manifest; every material conclusion traces to exact source versions and locators; query data-leak boundary is recorded; contradictory evidence is visible; package replay/intake is idempotent; no Researcher self-approval.
