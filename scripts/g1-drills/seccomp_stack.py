#!/usr/bin/env python3
"""Install a narrow default-allow seccomp filter on this process, then exec
COMMAND. Used to stack a launcher-side filter under a runtime that brings
its own bwrap (Flatpak), where `bwrap --seccomp` cannot be passed.

Usage: seccomp_stack.py COMMAND [ARGS...]

The filter returns ENOSYS for io_uring_setup, io_uring_enter and
io_uring_register (ADR-0028 blocks io_uring) and allows everything else,
so the runtime's own namespace setup still works. seccomp_load sets
no_new_privs first, so this breaks a setuid bwrap; the drill checks that.
Filters stack: the runtime's own filter still applies on top. Uses the
host libseccomp through ctypes, so no compiler is needed.
"""
import ctypes
import ctypes.util
import errno
import os
import sys

SCMP_ACT_ALLOW = 0x7FFF0000
SCMP_ACT_ERRNO_ENOSYS = 0x00050000 | errno.ENOSYS
DENY = ["io_uring_setup", "io_uring_enter", "io_uring_register"]


def main():
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    lib = ctypes.CDLL(ctypes.util.find_library("seccomp") or "libseccomp.so.2")
    lib.seccomp_init.restype = ctypes.c_void_p
    lib.seccomp_init.argtypes = [ctypes.c_uint32]
    lib.seccomp_syscall_resolve_name.argtypes = [ctypes.c_char_p]
    lib.seccomp_rule_add_array.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_int,
                                           ctypes.c_uint, ctypes.c_void_p]
    lib.seccomp_load.argtypes = [ctypes.c_void_p]
    ctx = lib.seccomp_init(SCMP_ACT_ALLOW)
    if not ctx:
        sys.exit("seccomp_init failed")
    for name in DENY:
        nr = lib.seccomp_syscall_resolve_name(name.encode())
        if nr < 0 or lib.seccomp_rule_add_array(ctx, SCMP_ACT_ERRNO_ENOSYS, nr, 0, None) != 0:
            sys.exit(f"rule {name} failed")
    if lib.seccomp_load(ctx) != 0:
        sys.exit("seccomp_load failed")
    os.execvp(sys.argv[1], sys.argv[1:])


if __name__ == "__main__":
    main()
