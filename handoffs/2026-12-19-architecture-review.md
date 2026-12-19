# Architecture review: move the preview into Core

**For:** the agent continuing work on `impl/cycle-0-integrated-foundations`.
**Status:** review and recommendation, 2026-12-19. The owner asked for this review but has not yet approved the plan or the decisions listed below. It does not change any accepted ADR.
**Reviewed:** commit `3e99fa0` plus the uncommitted working tree.

## Verdict

Do not rewrite the repository. Keep the Go foundations. Rebuild three things in stages: the backend that serves the window, the storage of knowledge, and the window itself.

Pause new Concept Lab features until the backend runs in production Core (step 2).

## Findings

### 1. The desktop app's backend is a Go test

- `scripts/build-library-preview.sh` runs `go test -c -tags rehearsal` and ships the result as `preview-core`.
- `scripts/rehearse-library.py` starts it with `-test.run ^TestWindowRehearsal$` and exchanges JSON over stdin and stdout.
- `TestWindowRehearsal` in `internal/core/window_linux_amd64_test.go` handles about 30 actions in one closure with shared mutable state. It also sets up its project through test fixtures.
- Product behavior also lives in `window_organize_`, `window_summary_`, `window_store_` and `window_kate_linux_amd64_test.go`.

### 2. Production Core does not serve the Library

- `cmd/sb/main.go` never opens the catalog. `library.OpenDurable`, `sqlitestore.Create` and `sqlitestore.OpenExisting` are called only from tests.
- `go.mod` has no SQLite driver. The preview build adds `modernc.org/sqlite` v1.64.0 in a temporary copy.
- `internal/backup` and `internal/repository` have no production callers either.

The isolation was deliberate and kept experiments away from real data. The cost is that every new preview feature enlarges the eventual move. ADR-0037 (one Core, multiple interfaces) is not met until this is fixed.

### 3. Library knowledge is stored in several places

- Assets, concept mentions, links and reviews are in SQLite.
- Tags and project links are in `private/organization.jsonl`. Summaries are in `private/summaries.jsonl`, with extra recovery markers. Import state is in `private/import.jsonl`.
- `internal/journal` is an idempotency log. Using it as a data store for tags and summaries forces custom state reconstruction.

### 4. Concepts and search are still prototypes

- `internal/knowledge/engine.go` hard-codes 12 concepts, all about Switchboard. Users cannot add one.
- FTS5 appears only in trial tests. The window scans documents one at a time, and "Everything" and "Contents" searches send document text to the window.
- No real local model has been run. Only simulated selectors exist.

### 5. Most of the code is not on the V1 path yet

- `sandbox`, `staging`, `agentops` and `repository` are about 46% of non-test Go. `library`, `knowledge` and `sqlitestore` are about 10%.
- Some of the first group is reused: managed import uses `staging`, and grants use `agentops`. Do not treat all of it as idle.

### 6. Checks miss the preview

- CI runs `go test -race ./...` without the `rehearsal` or `sqlite_trial` tags, so it does not test the preview backend or the database trials.
- For this review, `go vet ./...` and `go test ./...` passed on the Steam Deck. The tagged suites, race detector and Python UI tests were not run.

## Keep

- Stable asset identity, append-only revision history and source protection.
- `safefile`, `journal` (for idempotency), `instance`, `home`, migrations and snapshots.
- Permission rechecks, freshness checks and single-use confirmations.
- Sandbox and run/review/apply code. Fix defects, but do not extend it until V1 needs it.
- The browser layout and interactions, as the design reference for the production window.

## Recommended plan

### Step 1: Protect the work

Nothing since 2026-12-16 is committed. With owner approval, split it into reviewable local commits on this task branch. Check what would be staged under `build/` first: `.gitignore` covers only some of its contents. Do not push or merge without approval.

### Step 2: Move the backend into Core

- Turn the actions into typed operations in non-test packages, grouped by purpose: import, read, search, organize, summaries, concepts, revisions, editor launch.
- Move permission, stale-file, replay and revocation tests first. Then move behavior one group at a time.
- Keep the current Python window working through a thin adapter, and compare replies before and after each group.
- Add the chosen SQLite driver to `go.mod`, and open the catalog from `sb serve`.
- Select test or real data through the home directory, not through different code.

**Done when:** the window works against `sb serve`, no product code remains in `_test.go` files, and CI covers these paths.

### Step 3: Unify storage and search

- Add a migration for tags, project links, summaries, and user-created concepts and aliases.
- Import existing lab journals once, verify the result and keep the originals.
- Add a rebuildable FTS5 index. Apply permissions before ranking, counts or snippets. Return asset, revision and line.

**Done when:** the index can be deleted and rebuilt, and a snapshot restores all Library knowledge.

### Step 4: Use it on real documents

Use copies of the Switchboard docs, in a separate home, after a tested backup and restore. Record what is slow or annoying and let that set the next work.

### Step 5: Production window, then local model

- Run a short toolkit trial on the Latitude. Qt is the suggested first candidate because the target desktop is KDE.
- Replace both Tkinter interfaces with one window.
- Then benchmark a real local model through the existing selector interface.

## Owner decisions needed

1. Approve this staged plan and the pause on new Concept Lab features.
2. Read permission: keep approval per document session, or move to one visible, revocable grant per project. Recommended: per project. ADR-0042 scopes consent to the exact session, project and source, so this needs a superseding ADR. Until then, keep the current behavior.
3. SQLite driver: provisionally adopt `modernc.org/sqlite`, then confirm on the Latitude.
4. Schema for step 3, before the migration is written.
5. GUI toolkit, after the trial.

## Rules to carry forward

- No product code in test files.
- A feature is done only when it works through `sb serve`.
- Each kind of data has one home.
- Update one status page per session. Write a separate handoff only when the next session needs it.

## Risks

- Moving the handler could weaken permission checks. Port its denial tests first and stop on any difference.
- Old software must not open a newer catalog. Keep existing previews and their homes until migration is verified.
- Steam Deck results do not count as Latitude evidence.

## First action

Read this file and `handoffs/2026-12-19-kate-launch.md`, then confirm decision 1 with the owner. Once approved, do step 1. Begin step 2 with a table mapping each action in `TestWindowRehearsal` to its target package, permission check and existing test.
