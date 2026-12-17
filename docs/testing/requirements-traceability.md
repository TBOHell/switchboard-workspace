# Requirements traceability

This matrix connects product requirements to their detailed contract and the milestone that must prove them. Requirements are not complete until the linked acceptance evidence exists.

| Requirement IDs | Contract/specification | Verification milestone |
|---|---|---|
| FR-001–005 | Project manifest semantics; project authority; project records | M0/M1 |
| FR-010–015, FR-069 | Repository Manager; operation contract; user/agent workflow | M1/G3 |
| FR-020–026 | Asset Registry; asset revision model; multi-file asset model; Workshop; Live observation | M2/M4 |
| FR-030–035 | Knowledge Engine; Knowledge API; SQLite storage | M3 |
| FR-036 | Processor contract; Sandbox Manager; G1 feasibility | M3/G1 |
| FR-040–048 | Agent Operations; project entry/context; adapter contract; session state machine; Sandbox Manager; delegation | M1/M6/G1 |
| FR-050–052 | Researcher; research workflow; Research Package schema | M3/M6 |
| FR-053–055 | Agent Director; publication protocol; Staging and Review | M6 |
| FR-060–062, FR-068 | Network Gateway; Gateway request contract; permission evaluation; threat model; remote adapter boundary | G1/G2/G3/M6 |
| FR-063 | Observability event model; backup/recovery | M0 onward |
| FR-064 | Product definition; Local Core/Gateway boundary | M0 onward |
| FR-065 | Conversation lifecycle and data lifecycle | Cycle 4 / M6 |
| FR-066 | Permission policy/evaluation/selector; approval schema; permissions model | M0/M1/G1-G3 |
| FR-067 | Tool Chest integration/package trust; M5 | M5 |
| NFR-001 | Offline test strategy and Gateway independence | M0 onward |
| NFR-002 | SQLite transaction and safe-write specifications | M0/M3 |
| NFR-003 | Knowledge provenance and relational model | M3 |
| NFR-004 | SQLite concurrency model | M3 |
| NFR-005 | Sandbox/resource policy and workload scheduler | G1/M4/M6 |
| NFR-006 | Interface contracts and adapter conformance | M1/M3/M6 |
| NFR-007 | G1/G3 enforcement evidence | G1/G3 |
| NFR-008 | Backup policy and restore drills | M0/M3 |
| NFR-009 | Shared Core interfaces and profile tests | Cycle 1 onward / M1/M7 |
| NFR-010 | State/freshness/enforcement vocabulary and UI tests | Cycle 1 onward / M1/M7 |
| NFR-011 | JSON Schema validator and positive/negative fixture sets | Phase A/M0 |
| FR-070–071 | Asset Registry, Engine, relational model, managed intake and views | Cycles 1–2 / M2–M3 |
| FR-072–073, FR-076 | Librarian, retrieval, Knowledge API, model replacement | Cycles 2–5 / M3–M3.5 |
| FR-074 | Librarian stewardship, live observation | Cycle 3 / M3–M4 |
| FR-075 | Conversation lifecycle, shared project context, lineage | Cycle 4 / M3–M6 |
| FR-077–078 | Deployment profiles, accessibility, early GUI | Cycles 1–5 / M7 |
| FR-079 | ADR-0040, backup/recovery, real development project | Cycles 0–5 |
| NFR-012–014 | Selective inference, resource-aware work, practical usability | Every cycle / V1 gates |

See [integrated V1 release gates](acceptance-matrix.md#integrated-v1-release-gates); detailed test cases and evidence remain separate.

## Coverage rule
A requirement with no linked acceptance test is a specification gap. A requirement with a test that cannot run is Blocked, not passed. A test pass applies only to the recorded environment and commit.
