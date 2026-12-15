# Handoff: research profile fixed `/etc` list (2026-12-15)

Branch: `impl/launcher-etc`, from `impl/app-instances` (361898b). Implements apply-path decision (e), approved by the owner 2026-12-15 ("Your recommendations keep working").

## What changed

- `internal/sandbox/etc.go` (new): reads the fixed list once at launch (`resolv.conf`, optional `hosts`, the CA bundle from the first of three known locations) plus a fixed `nsswitch.conf` (`hosts: files dns`). Each host file is opened once, its real path checked against an allow list, required to be a regular file of at most 4 MiB, then copied into its own sealed memfd.
- `internal/sandbox/bwrap.go`: `/etc` is a reserved destination for caller mounts. Internal `etcFiles` are emitted as `--ro-bind-data <fd> <dest>` before the mounts; refused without network, with a destination off the list, a duplicate destination, or an fd that collides with the filter or a mount pin.
- `internal/sandbox/launcher.go`: `prepare` refuses caller-supplied `etcFiles` and adds the snapshot only when the spec has network (the research profile). Descriptors are appended after the mount pins and closed before the agent starts.
- Tests: `etc_test.go` (fake host tree: fixed list, missing hosts, CA fallbacks, refusals for links into home or `/run/user`, `/proc` links, directories, FIFOs, oversize; sealed memfds), new cases in `bwrap_test.go` and `launcher_test.go` (including no descriptor leaks on refusal), and host test `TestHostResearchEtcList` with probe mode `etc`.
- Docs: sandbox manager specification (new section on the list), ADR-0028 (evidence line; "still needed" updated; item 5 marked built).

## Evidence

- Unit: `gofmt`, `go vet ./...`, `go test ./...`, `scripts/verify.sh`, `tests/validate_docs.py` all pass.
- Host (Steam Deck, opt-in): `evidence/sandbox/research-etc-host-tests-steamdeck-2026-12-15.txt`. 3 runs, 660 PASS, 0 FAIL, 0 SKIP; no leftover scopes. Research sees only the list, copies are EROFS/EBUSY to write or replace, DNS and verified TLS work; the standard control sees no `/etc` and cannot resolve.

## Open points and findings

- No TLS negative control (handshake without the bundle). The `unknown_authority` probe result exists but is not exercised.
- Snapshot at launch: a host `resolv.conf` change during a session (network switch) is not seen.
- Finding, not changed: the sandbox root is bwrap's writable in-memory tmpfs. New paths outside the mounts can be created, are discarded at exit and never reach the host. Recorded in the specification; a read-only root (`--remount-ro /`) could be a later hardening step.
- `docs/implementation/g1-feasibility-results.md` row "Root and `/etc` writes" still says `/etc` absent. That is the G1 drill record and is left as it was; for research sessions it is now the fixed read-only list.
- CI for `impl/app-instances` (361898b) was not checked.

## Next action

Read-only Flatpak app-files mount (ADR-0029) on the launcher, with the path-shape check after pinning, then the work-folder setting with its no-overlap check and the whole-submission apply handler.
