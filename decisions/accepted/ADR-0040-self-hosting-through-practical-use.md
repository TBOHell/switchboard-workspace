# ADR-0040: Self-Hosting Through Practical Use

**Status:** Accepted owner direction, 2026-12-17. Foundational development principle and V1 release gate.

## Principle

Switchboard uses its own development as a primary real-world project and continuous validation environment.

Development progressively takes place within Switchboard as its capabilities become dependable. Actual usage informs architectural decisions, usability improvements, knowledge enrichment and future development priorities.

The working environment remains recoverable and independent of experimental application builds. External development, recovery and diagnostic mechanisms remain available.

Switchboard's development should demonstrate the same accumulating intelligence, continuity and cross-pollination that the product promises to its users.

## Permanent safety standard

**Switchboard must never be required to repair Switchboard.**

Install earliest dependable development preview on the approved Latitude 7420; progressively introduce documentation retrieval, architecture knowledge, Librarian assistance, stewardship and contextual memory. Use actual Switchboard development to validate and improve the product before and after V1.

Separate known-good working installation and real accumulated knowledge from experimental builds and disposable test datasets/restored snapshots. Validate updates and migrations, preserve recovery paths, retain independent terminal/editor/filesystem/diagnostic access. Git remains authoritative for source repository. Both installations may use the same laptop, not necessarily concurrently.

## V1 release gate

**Switchboard V1 must support the ongoing development of Switchboard itself without requiring the user to maintain a separate manual knowledge management workflow.**

External editors, coding agents and Git remain appropriate; Switchboard becomes the intellectual home of development, not a mandatory execution environment for every coding operation. No implementation completion claimed.
