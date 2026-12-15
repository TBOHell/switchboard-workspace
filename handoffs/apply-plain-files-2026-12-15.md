# Handoff: whole-submission plain-file apply handler (2026-12-15)

Branch: `impl/apply-plain-files` (from `impl/work-folder`). Owner decisions (b) and (c), approved 2026-12-15 ("Your recommendations keep working").

## What changed

- `internal/staging/apply.go`: `Apply(journal, ApplyRequest)` for operation `apply-plain-files`.
  - Before the journal: `Validate`, refuse any `.git` path component (any case) and any originals folder with a `.git` entry (`ErrGitProject`), then `CheckApproval` for this operation and target.
  - Journal record `staging-apply/<id>/<revision>`; the request digest binds submission digest, operation and target. Completed means replay the recorded result without writing. Pending means `ErrIncomplete`, no automatic retry. Another target for the same revision is `journal.ErrConflict`.
  - Right before writing: `VerifyContent` and `CheckBase`. Tampered or stale is recorded with nothing written.
  - Writes are fd-relative and never follow symlinks in the originals. Files go to a temporary file in the target folder, are checked against the sealed size and SHA-256, chmod, fsync, then renamed into place. Deleted folders are removed without following symlinks. Folder modes are set last, deepest first.
  - Outcomes: `applied`, `stale`, `tampered`, `failed` (nothing written), `partial` (count recorded, `ErrPartial`).
- `internal/staging/apply_test.go`: drill apply leaves no difference, replay, `.git` refusals, bad approval, stale, tampered, pending, target conflict, symlinked folder in the originals, read-only folders and a deleted read-only tree.
- `internal/staging/host_test.go`: the real-overlay host test now applies the sealed submission and checks that the changes folder then describes no difference.
- Docs: the staging review contract (section 9 item 5), ADR-0028 status line, and the staging host-test evidence file.

## Evidence

- Unit: `go test ./internal/staging/`.
- Host: `SWITCHBOARD_HOST_TESTS=1 go test -count=1 -run Host ./internal/staging/` passed on the Steam Deck (evidence/staging/manifest-host-test-steamdeck-2026-12-15.txt).

## Open points

- Nothing calls `Apply` yet: no command submits, approves or applies.
- The apply is not atomic across files. A partial outcome leaves both folders for inspection; there is no rollback.
- Apply does not yet check that no running session's overlay sits on the originals (ADR-0028 consequence). The session manager must hold that lock.
- The Repository Manager commit path for Git projects is not built.

## Next action

Launcher overlay mounts (work folder layout under the work folder, per-session upper/work folders), then the disk watcher and 7-day retention of rejected changes folders.
