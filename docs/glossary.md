# Switchboard glossary

| Term | Meaning |
|---|---|
| Agent | Runtime executing a task under Switchboard policy, or explicitly labelled external-aware participant |
| Agent Director | Curated, versioned, read-only projection of approved project instructions/context |
| Agent Operations | Resolves roles, tasks, instructions, permissions, context, lifecycle and handoffs |
| Adapter | Provider/runtime integration translating the agent contract |
| Asset | Logical work item with canonical identity |
| Asset Library | Switchboard feature for cataloguing, referencing and managing project assets |
| Asset Registry | Canonical asset records for identity, revision, location and association |
| Authority | Declared source of truth for an information class within a project |
| Cross-reference | Knowledge relationship linking sources, claims, assets, projects or decisions |
| Derived data | Rebuildable preview, index, extracted record, embedding or cache tied to source version |
| Gateway | Controlled boundary for approved network-enabled components |
| Handoff | Structured record that lets another agent/person continue with context and evidence |
| Knowledge Engine | Local system that catalogs, indexes, connects, retrieves and preserves knowledge provenance |
| Knowledge state | Extracted, Proposed, Verified or Decided lifecycle state |
| Local Core | Local-first project, file, knowledge, tool and agent capabilities independent of Gateway |
| Live | Asset policy that monitors stable saves and registers revisions |
| Managed asset | Original stored/organized by Switchboard under explicit policy |
| Managed agent | Agent operating through controlled adapter and Switchboard lifecycle |
| Project | Organizational context with explicit authority, instructions, assets, repositories, knowledge and policies |
| Research Package | Sourced, structured research output submitted for intake/review |
| Researcher | Agent role for investigating questions and submitting evidence-backed findings |
| Revision | Saved state of asset or Git-referenced state identified by commit/path |
| Repository Manager | Component coordinating Git repositories and authorized Git operations |
| Referenced | Asset policy tracking existing location without moving original |
| Sandbox | Scoped execution boundary defined by isolation and permission policy; not synonymous with container |
| Sandbox Manager | Creates, monitors and cleans up isolated managed execution |
| Source record | Identity and provenance record for original material or submitted source |
| Staging and Review | Boundary where outputs are validated and approved before acceptance |
| Tool Chest | Catalog/integration manager for apps, processors, utilities and agent tools |
| Verified | Knowledge state indicating evidence was checked using recorded method |
| Decided | Knowledge state indicating an authorized project decision was made |
| Workshop | Active work environment coordinating native apps and editing sessions |

## Naming cautions
- “Library” alone may mean Asset Library; “library model” means Knowledge Engine conceptual metaphor.
- “Fetch” updates remote-tracking references; it does not mean pull/merge.
- Avoid using “Sync” for local revision registration.
- Researcher is a role, not provider or Knowledge Engine subsystem.
