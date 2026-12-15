#!/usr/bin/env python3
"""Compile a G1 candidate seccomp deny-list to classic BPF for bwrap --seccomp.

Usage: seccomp_filter.py OUTPUT_PATH [--deny-io-uring]

Uses the host libseccomp through ctypes, so no compiler is needed. The
filter is native-arch only (x86_64); libseccomp kills any process that
calls through a foreign ABI. Default action is ALLOW; listed syscalls
return EPERM. clone3 returns ENOSYS so libc falls back to clone(), whose
flags can be inspected (clone3 takes a pointer and cannot be).
--deny-io-uring also returns EPERM for io_uring_setup/enter/register
(io_uring operations bypass per-syscall seccomp checks). This is a
drill candidate, not a reviewed production profile.
"""
import ctypes
import ctypes.util
import errno
import os
import sys

SCMP_ACT_ALLOW = 0x7FFF0000


def SCMP_ACT_ERRNO(e):
    return 0x00050000 | (e & 0xFFFF)


SCMP_CMP_MASKED_EQ = 7
CLONE_NEWUSER = 0x10000000
TIOCSTI = 0x5412

# Syscalls with no legitimate need in a managed agent session that widen
# kernel attack surface or reach outside the sandbox.
DENY = [
    "unshare", "setns", "mount", "umount2", "pivot_root", "chroot",
    "move_mount", "open_tree", "fsopen", "fsconfig", "fsmount", "fspick",
    "mount_setattr",
    "ptrace", "process_vm_readv", "process_vm_writev", "kcmp",
    "pidfd_getfd",
    "keyctl", "add_key", "request_key",
    "bpf", "perf_event_open", "userfaultfd",
    "kexec_load", "kexec_file_load", "init_module", "finit_module",
    "delete_module", "reboot", "swapon", "swapoff", "acct", "syslog",
    "open_by_handle_at", "name_to_handle_at",
    "quotactl", "lookup_dcookie", "vhangup",
    "fanotify_init", "personality",
]


class ArgCmp(ctypes.Structure):
    _fields_ = [("arg", ctypes.c_uint), ("op", ctypes.c_int),
                ("datum_a", ctypes.c_uint64), ("datum_b", ctypes.c_uint64)]


def main():
    out = sys.argv[1]
    lib = ctypes.CDLL(ctypes.util.find_library("seccomp") or "libseccomp.so.2")
    lib.seccomp_init.restype = ctypes.c_void_p
    lib.seccomp_init.argtypes = [ctypes.c_uint32]
    lib.seccomp_syscall_resolve_name.argtypes = [ctypes.c_char_p]
    lib.seccomp_rule_add_array.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_int,
                                           ctypes.c_uint, ctypes.POINTER(ArgCmp)]
    lib.seccomp_export_bpf.argtypes = [ctypes.c_void_p, ctypes.c_int]
    lib.seccomp_release.argtypes = [ctypes.c_void_p]

    ctx = lib.seccomp_init(SCMP_ACT_ALLOW)
    if not ctx:
        sys.exit("seccomp_init failed")

    def nr(name):
        n = lib.seccomp_syscall_resolve_name(name.encode())
        if n < 0:
            sys.exit(f"unknown syscall {name}")
        return n

    def add(action, name, cmps=()):
        arr = (ArgCmp * len(cmps))(*cmps) if cmps else None
        rc = lib.seccomp_rule_add_array(ctx, action, nr(name), len(cmps), arr)
        if rc != 0:
            sys.exit(f"rule {name} failed: {rc}")

    eperm = SCMP_ACT_ERRNO(errno.EPERM)
    deny = list(DENY)
    if "--deny-io-uring" in sys.argv[2:]:
        deny += ["io_uring_setup", "io_uring_enter", "io_uring_register"]
    for name in deny:
        add(eperm, name)
    add(SCMP_ACT_ERRNO(errno.ENOSYS), "clone3")
    add(eperm, "clone", [ArgCmp(0, SCMP_CMP_MASKED_EQ, CLONE_NEWUSER, CLONE_NEWUSER)])
    add(eperm, "ioctl", [ArgCmp(1, SCMP_CMP_MASKED_EQ, 0xFFFFFFFF, TIOCSTI)])

    fd = os.open(out, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    rc = lib.seccomp_export_bpf(ctx, fd)
    os.close(fd)
    lib.seccomp_release(ctx)
    if rc != 0:
        sys.exit(f"export failed: {rc}")
    print(f"filter_rules={len(deny) + 3}")
    print(f"filter_bytes={os.path.getsize(out)}")


if __name__ == "__main__":
    main()
