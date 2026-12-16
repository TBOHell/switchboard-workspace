# Handoff: review corrections (2026-12-15)

## Start here

- Branch: `impl/profile-overlays`, head `db24aa7` plus this handoff commit. Everything is committed and pushed, and the working tree is clean.
- `main` stays at `ef0fe12`. The owner was asked whether to fast-forward `main` to this branch and answered **"Don't merge yet"**. The owner will open and merge the PR themselves. Do not push to or merge into `main`.
- CI: run 49698545892 on 6bb30ae passed every job (format, seccomp-policy, go with `-race`). Check later runs with the public API (no `gh` here):
  `curl -s "https://api.github.com/repos/TBOHell/switchboard-workspace/actions/runs?branch=impl/profile-overlays&per_page=3"`
  Job logs need admin rights (403). If a step fails, ask the owner to paste its log.
- PR, for the owner to open: https://github.com/TBOHell/switchboard-workspace/compare/main...impl/profile-overlays
  - Title: "Review corrections: launch snapshots, safe apply, Core-owned run path".
  - The range is 194 commits: every Phase B branch from `impl/m0-foundations` up to this one, not just the review work.
  - Not included: the `impl/m1.7-*` branches and `impl/launcher-overlays-fdfix`.

## Task

The owner pasted an independent review of c347fbe ("Implementation Priorities and Required Corrections"). Its priorities, in order:

1. Protect original project files.
2. Close staging races.
3. Make the Local Core the authority over agent execution.

No new architecture was allowed, and every finding was revalidated against the code before anything changed. All required regression tests (1–10) are built. The full completion report was given in the session. Its content is in the sections below and in `status/phase-b-progress.md` under "Review corrections — 2026-12-15".

## Commits

| Commit | What |
|---|---|
| 5e7c831 | Staging: launch-time base, concurrent-change protection (advisory lock and a recheck at each swap), apply recovery. Regression tests 1–6 and 10. |
| 6d0d052 | Sandbox: descriptors closed in a marker child, not in the launcher process. |
| 6c5dbf0 | Core: work folder checked at every project registration. Regression test 9. |
| 4988fd0 | Core-owned run path (`core.Runner`): takes only a session ID, a target ID and a fixed profile; requires an exact `sandbox.run` grant; records the launch base before a standard session starts. |
| af2bb5b | Durable run records (interim file store under `staging/runs`) and a startup reconcile. Regression tests 7 and 10. |
| cf9c057 | Revocation while running: a 1 s recheck stops the run and keeps its changes. Regression test 8. Docs and status. |
| 9a009bf | CI fix: the root-replaced test used `os.CopyFS`, which copies symlinks only from Go 1.25. CI runs Go 1.23, so the race step failed from 5e7c831 on. A test helper now copies the tree. |
| 6bb30ae | Race fix in the revocation test fakes (now mutex-guarded). `ManagedSessionSource` implementations must be safe for concurrent use. |
| db24aa7 | Evidence update. |

## How to verify

Unit checks, from the repo root with `PATH=$HOME/.local/go/bin:$PATH`:

```
gofmt -l ./internal ./cmd ./scripts
go vet ./...
GOARCH=arm64 go vet ./internal/... ./cmd/...
go test -count=1 ./...
python3 tests/validate_docs.py
```

Race detector: the host has no C compiler, so run it inside the already-installed Freedesktop SDK flatpak. Nothing new is installed.

```
timeout 400 flatpak run --filesystem=home --command=bash org.freedesktop.Sdk//26.08 -c \
  "export PATH=$HOME/.local/go/bin:\$PATH CGO_ENABLED=1; cd $PWD && \
   go test -race -count=2 -timeout 180s ./internal/core/ ./internal/staging/ ./internal/journal/ \
   > $HOME/.cache/race.log 2>&1"
grep -c 'DATA RACE' ~/.cache/race.log
```

- Always pass `-timeout`. An earlier full run without one hung for more than 10 minutes.
- The flatpak's `/tmp` is private, so write logs under `~/.cache`.
- `TestCheckAppFilesAcceptsRootOwnedDir` fails only inside the flatpak, because `/usr` is not root-owned there. Do not "fix" it.
- Local Go is 1.27 and CI is Go 1.23 (`go.mod` says 1.23). Watch for standard-library behaviour changes as well as new APIs. That is how 9a009bf happened. Do not download a Go 1.23 toolchain without asking: it counts as installing.

## Evidence (kept separate)

- **Unit:** all of the checks above pass.
- **Race, local:** core, staging and journal pass with `-count=2` and no DATA RACE reports. The full module passes except the flatpak-only test noted above.
- **Race, CI:** failed on 5e7c831 through cf9c057, passed on 6bb30ae.
- **Host:** not rerun for these commits. No new host enforcement is claimed.
- **Mutation checks:** disabling the revocation cancel makes every stop case fail. The negative controls are listed in `status/phase-b-progress.md`.

## Owner decisions open

These are flagged as Proposed in `status/decision-register.md` and listed in `status/open-questions.md`.

1. Run-record store: interim files under `staging/runs`, or the SQLite database. ADR-0019 and ADR-0020 are still open.
2. Targets are held in memory only. A persistent target/original registry is not built.
3. Revocation: the recheck interval (1 s) and what a revoked run does. Proposed: stop, keep changes for review, never apply or delete them.

## Limits still true

- The per-originals lock is advisory and coordinates Switchboard only. Other apps that edit originals are caught by detection (stale apply, the recheck at each swap), not prevented.
- An apply is not atomic across files. A partly applied change is recovered by classifying it from the step log, and recovery never writes on its own.
- Nothing calls `Apply` from the Core run path yet, and no real agent is connected to originals.
- A revoked run can keep going for up to one recheck interval.
- The disk watcher polls, so it is Partly Enforced. Research and Flatpak GUI sessions are also Partly Enforced. The Gateway brokers web access. Remote inference is external and is not locally sandboxed.

## Next

1. Get the owner's decisions above. If approved, move run records into SQLite.
2. Host suites: rerun the apply and revocation paths on real bwrap to get host evidence.
3. Build a persistent target/original registry through `AdmitOriginal`, and show its status in health and `sb status`.
4. Wire review and apply from the run record (launch base → Seal → Apply), then add 7-day retention with review states.
