# Handoff — sandbox launcher, slice 1 (2026-12-15)

**Branch:** `impl/sandbox-launcher`, from `impl/m1-agent-operations` at `70742d7` (PR #5 merged). `main` not touched.

## Owner decisions this session

- "a for pr5": PR #5 merged into `impl/m1-agent-operations` as `70742d7`.
- "your recomendation": option 2 for the launcher's filter. The BPF compiled on the drill host (libseccomp 2.6.0) is committed and embedded in the Go binary; no cgo or libseccomp at run time. CI checks the committed bytes instead of producing them. Recorded in ADR-0028.

## Files changed

- `policy/seccomp/agent-x86_64.bpf` (new): built with `build_policy.py` on the drill host. 4656 bytes, SHA-256 equal to the pinned `bpf_sha256`.
- `policy/seccomp/agent-x86_64.syscalls` (new) and `scripts/seccomp/syscall_table.py` (new): the x86_64 number of each of the 332 names in the policy, written and checked through libseccomp. Names the local libseccomp does not know are tolerated when the table has them.
- `policy/seccomp/embed.go` (new): embeds the BPF and the digest file.
- `internal/sandbox/cbpf.go` (new): strict classic-BPF decoder and evaluator for the instructions libseccomp emits (unknown opcodes, unaligned or out-of-range loads, jumps past the end and a missing final return are refused).
- `internal/sandbox/filter.go` (new): `LoadAgentFilter` checks the digest, decodes, and refuses a filter that fails behaviour sentinels (getpid allowed; x32 and i386 killed; io_uring, clone3 and unknown calls ENOSYS; CLONE_NEWUSER, unshare and TIOCSTI EPERM).
- `internal/sandbox/bwrap.go` (new): `Args(Spec)` builds the ADR-0028 bwrap argument list (fixed namespace and session flags, cleared and explicit environment, read-only `/usr`, fresh `/proc` and `/dev`, sysrq mask, private `/tmp`, explicit mounts, `--seccomp FD`; never `--share-net`). It refuses unsafe input rather than rewriting it. Path checks are lexical, so the process launcher must resolve symlinks in mount sources first.
- `internal/sandbox/filter_test.go`, `internal/sandbox/bwrap_test.go` (new).
- `scripts/seccomp/check_policy.sh`: also checks the committed BPF (digest and `test_policy.py` under the kernel) and the syscall table. The CI `seccomp-policy` job already runs this script; the workflow is unchanged.
- Docs: ADR-0028 (option 2 decision; launcher partly built), `docs/implementation/g1-seccomp-allowlist-review.md`, `docs/specifications/sandbox-manager.md` (status was still "backend pending G1"), `status/phase-b-progress.md`, and the resume point in `handoffs/G1-environment-inventory-2026-12-14.md` (PR #5 is merged).

## Evidence

**Unit evidence (Go tests, no process started).** The embedded filter's digest matches the pin. Tampered, truncated, partial-instruction and allow-all filters are refused. Under the evaluator, the filter gives the expected outcome for all 29 `test_policy.py` cases, every allowed, refused and never-allowed name, every unnamed call number from 0 to 1023 (ENOSYS), every number with the x32 bit (kill), other architectures (kill), socket families 0–127 and netlink protocols 0–63 with and without high bits, and the ioctl and clone argument rules. The argument builder's exact output, its ordering (sysrq mask after `--proc`), the absence of host-sharing flags and 50 refusal cases are tested. Mutation checks: a wrong number in the syscall table fails the Go tests and `check_policy.sh` (exit 1); a flipped byte in the committed BPF gives `committed_bpf_digest=DIFF`.

**Kernel evidence about the filter only.** `check_policy.sh` on the drill host: fresh build and committed BPF both match the pinned digests, `test_policy.py` passes under each, syscall table matches (332 names).

**Host enforcement for the launcher: none claimed.** Nothing in this slice starts bwrap.

Local checks: `gofmt -l .` clean, `go vet ./...`, `go test ./...`, `scripts/verify.sh`, `bash -n` on the changed script, Python compile check, workflow YAML parse, and a private-data scan of the diff. `go test -race` cannot run here (no C compiler, not installed); CI runs it.

## Questions for the owner

- None blocking. Opening a PR from `impl/sandbox-launcher` into `impl/m1-agent-operations` needs the owner's say-so.

## Next action

Slice 2, the process start: resolve mount sources, pass the filter through a sealed memfd or pipe on the chosen descriptor, close every other inherited descriptor, set the RLIMIT pins (soft and hard) through a small re-exec helper or `prlimit`, run inside `systemd-run --user --scope` with the memory, tasks, CPU and `RuntimeMaxSec` limits, then read the unit Result and run `reset-failed`. Port the sixth follow-up's launcher-duty drills, each with its negative control, as host tests that skip (and say so) where bwrap or a user systemd is unavailable.
