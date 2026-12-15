# G1 seccomp allow-list review — call by call

**Status:** Approved. The owner signed off on every item in [Owner sign-off](#owner-sign-off) on 2026-12-14, together with accepting ADR-0028.
**Date:** 2026-12-14
**Scope:** the bwrap launcher filter built by `scripts/g1-drills/seccomp_allowlist.py --trim`, x86_64, no capabilities.
**Evidence:** `evidence/g1/g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt` (Steam Deck target host).
**Related:** [G1 feasibility results](g1-feasibility-results.md), ADR-0023 (superseded), [ADR-0028](../../decisions/accepted/ADR-0028-bubblewrap-sandbox-backend.md) (accepted).

## Background

The owner chose bwrap with a systemd user scope as the backend, chose to block io_uring, and asked for the allow list to be the starting filter, reviewed call by call. This document is that review.

The base allow list comes from the host's Podman default profile, resolved for x86_64 with no capabilities. It has 293 plain allows, two argument-checked `socket` rules, EPERM for 24 tightened calls, `clone` without `CLONE_NEWUSER`, and ENOSYS for everything else, including `clone3` and io_uring. The review changes it as follows:
- it removes 9 calls;
- it adds an `ioctl` rule;
- it replaces Podman's `socket` rules with a family restriction.

The result is 283 plain allows plus the argument-checked `clone`, `ioctl` and `socket` rules, 4656 bytes of BPF.

A sandboxed process runs with every capability dropped, in its own user, PID, mount, network, IPC, UTS and cgroup namespaces, with `--disable-userns`. Many calls below are safe because of that, not because of seccomp. The filter has two jobs. First, it shrinks the kernel attack surface. Second, it closes the paths that namespaces and capabilities do not cover.

## Findings from the review

### 1. libseccomp silently drops conditional rules (fixed)

libseccomp 2.6.0 ignores a conditional rule if the same call already has an unconditional rule. This happens even when the two rules have different actions, and in either order. `seccomp_rule_add` returns 0, and the exported filter only contains the unconditional rule.

The first trimmed drill showed the problem. With `ioctl` allowed plainly, the extra "EPERM for TIOCSTI" rule did nothing: TIOCSTI returned EIO and TIOCLINUX returned ENOTTY, so both reached the kernel.

The fix writes "allow everything except X" as a set of masked-equal allow rules that cover every other value. For two blocked ioctl commands that takes 34 rules. The blocked values get explicit EPERM rules.

The builder now refuses, at build time, any call that has both plain and conditional rules. This matters for the product launcher, because a test that only checks the return code of `seccomp_rule_add` will not catch it.

### 2. Int arguments must be compared on 32 bits (fixed; base list was affected)

seccomp sees each argument as 64 bits, but the kernel truncates `int` arguments to 32 bits. A rule that compares the whole 64-bit value can be bypassed by setting high bits.
- **ioctl cmd:** `(1 << 32) | TIOCSTI` gets EPERM under the trimmed filter, because the rule masks with `0xFFFFFFFF`.
- **socket protocol:** Podman's default profile allows netlink when `protocol != NETLINK_AUDIT` with a 64-bit compare. In the drill, `socket(AF_NETLINK, SOCK_RAW, (1 << 32) | 9)` passed the base allow list and reached the kernel. On this host it returned EPROTONOSUPPORT only because the kernel has no audit support. The trimmed filter compares the low 32 bits and returns EPERM for both forms. The same gap exists in Podman's shipped default profile.
- **socket family:** a family with high bits set fails the equality allow rules and gets EAFNOSUPPORT from the `>= AF_MAX` rule, so it fails closed.
- **clone flags:** this argument is `unsigned long`, so a 64-bit compare is correct.

### 3. TIOCSTI was not blocked by the base list

The base list allowed `ioctl` with no conditions. TIOCSTI returned EIO only because this host sets `dev.tty.legacy_tiocsti=0`. Under the trimmed filter, TIOCSTI and TIOCLINUX return EPERM no matter how the host sysctl is set. TIOCLINUX matters because it can paste the console selection on a virtual terminal.

## Trims (approved 2026-12-14)

Each trimmed call now gets ENOSYS. The evidence column shows the result without a filter, then under the base list, then under the trimmed list.

| Call | Why remove | Evidence |
|---|---|---|
| `reboot` | No tool needs it. It already fails without CAP_SYS_BOOT, so this only shrinks the surface. | EPERM, EPERM, ENOSYS |
| `modify_ldt` | Legacy 16-bit segment use (old Wine/DOSEMU), with a history of kernel bugs. | allowed, allowed, ENOSYS |
| `epoll_ctl_old`, `epoll_wait_old` | Never implemented on x86_64. | ENOSYS in all three |
| `fanotify_mark` | Useless once `fanotify_init` gets EPERM. | EINVAL, EINVAL, ENOSYS |
| `set_thread_area`, `get_thread_area` | 32-bit TLS. The x86_64 entry point is not used. | ENOSYS in all three |
| `remap_file_pages` | Deprecated and emulated. | EINVAL, EINVAL, ENOSYS |
| `memfd_secret` | Creates memory the host cannot inspect. Agent tooling has no use for it. | allowed, allowed, ENOSYS |

Every workload passed under the trimmed list: Node fs, watch, child processes, workers, HTTP loopback and crypto; npm offline; git; ripgrep; and Go vet, build and test, with 12 of 12 packages passing. Wall time was the same as with no filter (23–24 s).

## Argument rules

| Rule | Effect | Evidence (trimmed) |
|---|---|---|
| `ioctl` | Allowed for every cmd except TIOCSTI (0x5412) and TIOCLINUX (0x541C), which get EPERM. Only the low 32 bits are compared. | TIOCSTI EPERM, high-bit TIOCSTI EPERM, TIOCLINUX EPERM, TIOCGWINSZ and FIONREAD allowed |
| `socket` | Allowed for AF_UNIX, AF_INET and AF_INET6, and for AF_NETLINK except NETLINK_AUDIT (EPERM, compared on the low 32 bits). Every other family, including any value ≥ AF_MAX (46), gets EAFNOSUPPORT. | unix, inet, inet6 and netlink_route allowed; netlink_audit EPERM (also high-bit); key, packet, bluetooth, alg, vsock, xdp and family 99 get EAFNOSUPPORT |
| `clone` | Allowed only when `CLONE_NEWUSER` is clear; otherwise EPERM. `clone3` gets ENOSYS, so libc falls back to `clone`. | unchanged from follow-ups 1–3 |

The socket restriction mostly removes AF_ALG (the kernel crypto API) and AF_VSOCK. Both could be created on the host and under the base list. AF_ALG has a long CVE history. Without a network namespace route, AF_INET and AF_INET6 reach only loopback. Selective egress belongs to the Gateway, not to seccomp.

`socketpair` is still allowed for any family. It is listed as a known gap: the kernel only creates pairs for AF_UNIX (and AF_TIPC, which is not loaded here). A strict build could restrict it to AF_UNIX.

## Allowed calls, by group

These groups cover all 283 plain allows. "Keep" means no action. "Keep with notes" means the call stays, but the note must hold true in the launcher or product.

| Group | Calls | Verdict |
|---|---|---|
| File I/O and metadata | `read write pread64 pwrite64 readv writev preadv preadv2 pwritev pwritev2 open openat openat2 creat close close_range lseek stat fstat lstat newfstatat statx statfs fstatfs access faccessat faccessat2 truncate ftruncate fallocate fadvise64 readahead sendfile copy_file_range splice tee sync_file_range fsync fdatasync flock fcntl dup dup2 dup3 getdents getdents64 getcwd chdir fchdir umask` | Keep |
| Paths and links | `mkdir mkdirat rmdir rename renameat renameat2 link linkat symlink symlinkat unlink unlinkat readlink readlinkat` | Keep. Bind mounts control reach. |
| Ownership, modes, times | `chmod fchmod fchmodat fchmodat2 chown fchown fchownat lchown utime utimes utimensat futimesat` | Keep. Ownership changes are limited by the user namespace and no capabilities. |
| Extended attributes | `getxattr lgetxattr fgetxattr setxattr lsetxattr fsetxattr listxattr llistxattr flistxattr removexattr lremovexattr fremovexattr` | Keep. The `security.*` and `trusted.*` namespaces need capabilities. |
| Device nodes and FIFOs | `mknod mknodat` | Keep with notes. FIFOs and sockets work; character and block devices need CAP_MKNOD and fail. |
| Memory | `mmap munmap mprotect mremap madvise msync mincore brk mbind get_mempolicy set_mempolicy membarrier pkey_alloc pkey_free pkey_mprotect` | Keep |
| Locked memory | `mlock mlock2 mlockall munlock munlockall` | Keep with notes. Limited by RLIMIT_MEMLOCK and the scope's memory limit. The launcher should set RLIMIT_MEMLOCK explicitly. |
| Anonymous files and exec | `memfd_create execve execveat` | Keep with notes. Running code from memory or an fd is ordinary for runtimes (Node, Go, JITs). The filesystem grant is not an exec allow list, and the product must not claim it is. |
| Processes and threads | `fork vfork clone (checked) exit exit_group wait4 waitid getpid getppid gettid set_tid_address set_robust_list get_robust_list rseq arch_prctl prctl prlimit64 getrlimit setrlimit getrusage times` | Keep. `prctl` covers `PR_SET_NO_NEW_PRIVS` and naming. Anything privileged needs capabilities. |
| Futex and sync | `futex futex_waitv futex_wake futex_wait futex_requeue` | Keep |
| Signals | `rt_sigaction rt_sigprocmask rt_sigreturn rt_sigpending rt_sigsuspend rt_sigtimedwait rt_sigqueueinfo rt_tgsigqueueinfo sigaltstack pause kill tkill tgkill signalfd signalfd4 restart_syscall` | Keep with notes. The PID namespace means `kill` only reaches the sandbox's own processes. |
| pidfd | `pidfd_open pidfd_send_signal process_mrelease` | Keep with notes. Same reach as `kill`. `pidfd_getfd` stays EPERM. |
| Identity | `getuid geteuid getgid getegid getresuid getresgid getgroups setuid setgid setreuid setregid setresuid setresgid setfsuid setfsgid setgroups capget capset` | Keep with notes. Inside the user namespace only one ID is mapped, so changes are limited to dropping. `capset` can only lower capabilities. |
| Sessions | `getpgid setpgid getpgrp getsid setsid` | Keep. `setsid` is needed, and bwrap `--new-session` already detaches the terminal. |
| Scheduling | `sched_yield sched_getaffinity sched_setaffinity sched_getparam sched_setparam sched_getscheduler sched_setscheduler sched_getattr sched_setattr sched_get_priority_max sched_get_priority_min sched_rr_get_interval getpriority setpriority ioprio_get ioprio_set getcpu` | Keep with notes. Real-time classes and raising priority are limited by RLIMIT_RTPRIO and RLIMIT_NICE. **The launcher must set both to 0** so a sandbox cannot take a real-time class or raise its priority, whatever the inherited limits are. The scope's CPU weight limits the rest. |
| Time and timers | `clock_gettime clock_getres clock_nanosleep nanosleep gettimeofday time alarm getitimer setitimer timer_create timer_settime timer_gettime timer_getoverrun timer_delete timerfd_create timerfd_settime timerfd_gettime` | Keep |
| Clock adjust | `adjtimex clock_adjtime` | Keep with notes. Read-only queries are used by time libraries. Setting the clock needs CAP_SYS_TIME and fails. `settimeofday` and `clock_settime` already get ENOSYS. |
| Polling and events | `poll ppoll select pselect6 epoll_create epoll_create1 epoll_ctl epoll_wait epoll_pwait epoll_pwait2 eventfd eventfd2 inotify_init inotify_init1 inotify_add_watch inotify_rm_watch pipe pipe2` | Keep |
| Legacy AIO | `io_setup io_submit io_getevents io_cancel io_destroy` | Keep. Unlike io_uring, each operation runs through normal checks, and databases use it. |
| Sockets (other than `socket`) | `socketpair bind connect listen accept accept4 shutdown getsockname getpeername getsockopt setsockopt sendto recvfrom sendmsg recvmsg sendmmsg recvmmsg` | Keep. Reach is limited by the families `socket` allows and by the network namespace. |
| SysV IPC and POSIX mq | `shmget shmat shmdt shmctl semget semop semtimedop semctl msgget msgsnd msgrcv msgctl mq_open mq_unlink mq_timedsend mq_timedreceive mq_notify mq_getsetattr` | Keep with notes. The IPC namespace isolates them per sandbox. Databases and some build tools use shared memory. |
| Self-sandboxing | `seccomp landlock_create_ruleset landlock_add_rule landlock_restrict_self` | Keep with notes. These can only add restrictions. Tools such as Chromium and some agent CLIs sandbox themselves this way. |
| Sync | `sync syncfs` | Keep with notes. Bounded by the scope's I/O limit. They let a sandbox force writeback, which is a mild performance lever but not an isolation break. |
| System info | `uname sysinfo getrandom` | Keep |

## Calls that get ENOSYS

The base list lets 60 of the 379 x86_64 calls known to libseccomp fall to the ENOSYS default. The trimmed list adds 9 more (the trims above). ENOSYS tells libc and runtimes that the feature is missing, so they fall back cleanly. That is why the default is ENOSYS rather than EPERM.

Defaulting:
- legacy and removed: `uselib ustat sysfs _sysctl create_module get_kernel_syms query_module nfsservctl getpmsg putpmsg afs_syscall tuxcall security vserver lookup_dcookie`;
- host administration: `vhangup chroot acct settimeofday clock_settime swapon swapoff sethostname setdomainname iopl ioperm init_module finit_module delete_module kexec_load kexec_file_load quotactl quotactl_fd`;
- kernel attack surface: `bpf perf_event_open open_by_handle_at kcmp vmsplice migrate_pages move_pages uretprobe`;
- async rings: `io_uring_setup io_uring_enter io_uring_register` (owner decision: blocked), `io_pgetevents`;
- process: `clone3` (libc falls back to `clone`), `process_madvise`, `set_mempolicy_home_node`, `map_shadow_stack`;
- newer calls that Podman's profile does not list yet: `cachestat statmount listmount lsm_get_self_attr lsm_set_self_attr lsm_list_modules mseal setxattrat getxattrat listxattrat removexattrat`.

**Future calls also default to ENOSYS.** New kernel calls are blocked until someone adds them, which is the main benefit of an allow list. A runtime that adopts a new call without a fallback would break. In this drill nothing did, but newer glibc may try `mseal` and the `*xattrat` calls; they fall back cleanly on ENOSYS. The launcher should log ENOSYS hits during testing so that allow-list updates are deliberate.

`statmount` and `listmount` should stay at ENOSYS. They expose the mount table, which bwrap shapes but does not hide.

## Not covered by this review

- Foreign ABIs. The BPF kills any x32 or i386 call, so those tables are not reviewed.
- `prctl` and `fcntl` options. Neither has argument rules, and the review relies on capabilities for their privileged options.
- Agent CLIs, databases and GUI apps have not yet been run under the trimmed list. Each needs its own run before it is supported.
- The libseccomp version the product will ship or link against. The silent-drop behaviour must be checked again there, and the build-time guard should be kept.

## Policy provenance

The policy is owned in the repository (owner decision 2026-12-15, "go with b"):
- `policy/seccomp/agent-x86_64.json` is the source. It lists every allowed call by group, every refused call with its errno and reason, the argument rules, and a `never_allow` list that the compiler refuses to allow. It credits the Podman containers-common default profile (Apache-2.0), from which the allow list was first derived before this review.
- `scripts/seccomp/build_policy.py` compiles it to BPF and libseccomp JSON. It refuses unknown names, duplicates, plain and conditional rules for the same call, refusals without a reason, and any `never_allow` call that is allowed. It checks every complement mask it generates.
- `policy/seccomp/agent-x86_64.digests` pins the expected outputs. `scripts/seccomp/check_policy.sh` compiles, compares the digests and runs `scripts/seccomp/test_policy.py`, which loads the filter and checks allowed, ENOSYS, EPERM and EAFNOSUPPORT outcomes, the 64-bit (high bits set) forms, and SIGSYS for an x32 call.

On the drill host with libseccomp 2.6.0 (x86_64), the compiled output is byte-identical to the `seccomp_allowlist.py --trim` build used in the drills:
- BPF (4656 bytes): `235e195c122558f26a492689c598a8eea315980860a211ad8ec98bf7bf44bd1d`
- JSON: `1b2b08423d5bfbf27151c0dc4091c7040478505e63f933f5a4ba368ed7ddb3e7`

The JSON does not depend on libseccomp. The BPF bytes can differ on another libseccomp version, so a BPF difference there is reported, not failed; the behavioural test still has to pass. The Podman profile the drills read had SHA-256 `9b755202516aee4b45d9d411ab800c20fe4f7af97166a93b7f07d5b16c1a4ecd`. `build_policy.py --compare-podman=PROFILE` lists calls Podman allows that the policy has not reviewed; `scripts/g1-drills/post-update-check.sh` prints that comparison as information only.

Closed by this change: pinning the source policy, reproducible generation across hosts (the JSON), and behavioural tests in CI.

**Go launcher filter (owner decision 2026-12-15, option 2).** The product does not link libseccomp. The BPF built on the drill host is committed as `policy/seccomp/agent-x86_64.bpf` and embedded by `policy/seccomp/embed.go`. `policy/seccomp/agent-x86_64.syscalls` records the x86_64 number of every name in the policy, written and checked by `scripts/seccomp/syscall_table.py`. `check_policy.sh` now also requires the committed BPF to match the pinned digest, runs `test_policy.py` under it, and checks the syscall table. The Go loader (`internal/sandbox`) refuses a filter whose digest differs, that has malformed or unknown instructions, or that fails behaviour checks. Its tests run the embedded filter in a strict classic-BPF evaluator and check the outcome for every policy name, every unnamed call number up to 1023, x32 and other architectures, and the argument rules across their value ranges. That is evidence about the filter bytes; kernel-loaded behaviour is covered by `test_policy.py` and the drills. Still open: the launcher's process start and its host regression drills.

## Owner sign-off

The owner approved all five items in conversation on 2026-12-14 ("Aprove all keep working").
1. **Trims:** remove `reboot modify_ldt epoll_ctl_old epoll_wait_old fanotify_mark set_thread_area get_thread_area remap_file_pages memfd_secret`.
2. **Socket families:** allow only unix, inet, inet6 and netlink (minus audit). AF_ALG and AF_VSOCK are refused.
3. **ioctl rule:** EPERM for TIOCSTI and TIOCLINUX, written as complement allow rules on the low 32 bits.
4. **RLIMIT pins:** the launcher sets RLIMIT_RTPRIO=0 and RLIMIT_NICE=0, and sets RLIMIT_MEMLOCK explicitly. Drilled in the fifth follow-up: the pins must set hard limits too, because this host's inherited NICE hard limit of 28 otherwise allows nice -8.
5. **ENOSYS for future calls:** new kernel calls stay blocked until the list is reviewed and updated.

The "keep with notes" groups need no change to the filter, but their notes become launcher or product requirements in ADR-0028.
