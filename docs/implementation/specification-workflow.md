# Specification workflow and review policy


## Integrated cycle workflow

Review smallest complete cross-component capability including early UI, tests, safety and recovery, not independently finished subsystem specs. Preserve accepted contracts; propose technical changes when evidence requires. Each slice demonstrates real project use and appropriate target evidence.

## Purpose
Keep Phase A internally consistent and make Phase B implementation traceable to approved requirements.

## Specification status
- **Draft:** being authored; not owner-approved.
- **Ready for review:** cross-references and acceptance criteria complete.
- **Approved:** owner explicitly accepted the specification/version.
- **Implemented:** code exists.
- **Verified:** implementation passed tests on declared environment.
- **Superseded:** replaced by a later approved version.

## Change workflow
1. Identify affected requirements, components, interfaces, tests, milestones and ADRs.
2. Make changes on a task/specification branch.
3. Update linked documents together.
4. Run terminology and cross-document consistency checks.
5. Record unresolved trade-offs.
6. Present exact file list and summary to owner.
7. Merge only after the required approval.

## No silent scope changes
A feature mentioned in a brainstorm, Research Package, issue or proposed ADR is not approved scope until its status changes explicitly. An implementation discovery that conflicts with an accepted decision is documented with evidence and a proposed ADR, not silently patched into code.
