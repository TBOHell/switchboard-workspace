#!/usr/bin/env python3
"""Load a compiled agent seccomp filter into this process and check outcomes.

Usage: test_policy.py FILTER_BPF

Checks marked "same" run once without the filter (baseline) and once with it,
and must give the same result. The others run only under the filter and must
fail with the stated errno; they are not run unfiltered, because some of them
(clone with CLONE_NEWUSER, ptrace) would change the process if they worked. A last check runs an x32-ABI call in a
child and expects the child to be killed with SIGSYS.

The filter is installed with PR_SET_NO_NEW_PRIVS and seccomp(2) directly, so no
sandbox tool or privilege is needed. This tests the filter, not the launcher:
bwrap's namespaces, capability drop and the scope limits are not exercised.
Run it outside containers, since a container's own seccomp profile would also
apply.
"""
import ctypes
import errno
import os
import signal
import socket
import sys

libc = ctypes.CDLL(None, use_errno=True)
libc.syscall.restype = ctypes.c_long
libc.syscall.argtypes = [ctypes.c_long] * 7

NR = {"getpid": 39, "socket": 41, "socketpair": 53, "ioctl": 16, "ptrace": 101,
      "mount": 165, "keyctl": 250, "unshare": 272, "io_uring_setup": 425,
      "clone3": 435, "memfd_secret": 447, "modify_ldt": 154, "personality": 135,
      "clone": 56}
X32_BIT = 0x40000000
TIOCSTI, TIOCLINUX, FIONREAD = 0x5412, 0x541C, 0x541B
CLONE_NEWUSER = 0x10000000


def sc(name, *args):
    a = list(args) + [0] * (6 - len(args))
    r = libc.syscall(NR[name], *a)
    e = ctypes.get_errno() if r < 0 else 0
    if r == 0 and name in ("clone", "clone3"):
        os._exit(0)  # never let a child created by a raw clone run on
    if r > 0 and name in ("clone", "clone3"):
        os.waitpid(r, 0)
    if r >= 0 and name == "socket":
        os.close(r)
    return "ok" if r >= 0 else errno.errorcode.get(e, str(e))


def ioctl_on_pipe(cmd):
    rfd, wfd = os.pipe()
    buf = ctypes.c_int(0)
    try:
        r = libc.syscall(NR["ioctl"], rfd, cmd, ctypes.addressof(buf), 0, 0, 0, 0)
        e = ctypes.get_errno() if r < 0 else 0
    finally:
        os.close(rfd)
        os.close(wfd)
    return "ok" if r >= 0 else errno.errorcode.get(e, str(e))


def pair():
    try:
        a, b = socket.socketpair()
        a.close()
        b.close()
        return "ok"
    except OSError as e:
        return errno.errorcode.get(e.errno, str(e.errno))


def fork_plain():
    pid = os.fork()  # clone without CLONE_NEWUSER
    if pid == 0:
        os._exit(0)
    os.waitpid(pid, 0)
    return "ok"


AF_UNIX, AF_INET, AF_INET6, AF_NETLINK = 1, 2, 10, 16
SOCK_STREAM, SOCK_DGRAM, SOCK_RAW = 1, 2, 3
HI = 1 << 32

# (label, thunk, expectation): "same" or an errno name.
CHECKS = [
    ("getpid", lambda: sc("getpid"), "same"),
    ("fork (clone without CLONE_NEWUSER)", fork_plain, "same"),
    ("clone with CLONE_NEWUSER", lambda: sc("clone", CLONE_NEWUSER | signal.SIGCHLD), "EPERM"),
    ("clone3", lambda: sc("clone3", 0, 0), "ENOSYS"),
    ("io_uring_setup", lambda: sc("io_uring_setup", 1, 0), "ENOSYS"),
    ("memfd_secret (trimmed)", lambda: sc("memfd_secret", 0), "ENOSYS"),
    ("modify_ldt (trimmed)", lambda: sc("modify_ldt", 0, 0, 0), "ENOSYS"),
    ("unshare", lambda: sc("unshare", 0), "EPERM"),
    ("mount", lambda: sc("mount", 0, 0, 0, 0, 0), "EPERM"),
    ("ptrace", lambda: sc("ptrace", 0, 0, 0, 0), "EPERM"),
    ("keyctl", lambda: sc("keyctl", 0, 0), "EPERM"),
    ("personality", lambda: sc("personality", 0xFFFFFFFF), "EPERM"),
    ("ioctl FIONREAD", lambda: ioctl_on_pipe(FIONREAD), "same"),
    ("ioctl TIOCSTI", lambda: ioctl_on_pipe(TIOCSTI), "EPERM"),
    ("ioctl TIOCSTI with high bits", lambda: ioctl_on_pipe(HI | TIOCSTI), "EPERM"),
    ("ioctl TIOCLINUX", lambda: ioctl_on_pipe(TIOCLINUX), "EPERM"),
    ("socket AF_UNIX", lambda: sc("socket", AF_UNIX, SOCK_STREAM, 0), "same"),
    ("socket AF_INET", lambda: sc("socket", AF_INET, SOCK_DGRAM, 0), "same"),
    ("socket AF_INET6", lambda: sc("socket", AF_INET6, SOCK_DGRAM, 0), "same"),
    ("socket AF_NETLINK route", lambda: sc("socket", AF_NETLINK, SOCK_RAW, 0), "same"),
    ("socket AF_NETLINK audit", lambda: sc("socket", AF_NETLINK, SOCK_RAW, 9), "EPERM"),
    ("socket AF_NETLINK audit with high bits", lambda: sc("socket", AF_NETLINK, SOCK_RAW, HI | 9), "EPERM"),
    ("socket AF_PACKET", lambda: sc("socket", 17, SOCK_RAW, 0), "EAFNOSUPPORT"),
    ("socket AF_ALG", lambda: sc("socket", 38, 5, 0), "EAFNOSUPPORT"),
    ("socket AF_VSOCK", lambda: sc("socket", 40, SOCK_STREAM, 0), "EAFNOSUPPORT"),
    ("socket family 99", lambda: sc("socket", 99, SOCK_STREAM, 0), "EAFNOSUPPORT"),
    ("socket AF_UNIX with high bits", lambda: sc("socket", HI | AF_UNIX, SOCK_STREAM, 0), "EAFNOSUPPORT"),
    ("socketpair AF_UNIX", pair, "same"),
]


class SockFprog(ctypes.Structure):
    _fields_ = [("len", ctypes.c_ushort), ("filter", ctypes.c_void_p)]


def install(path):
    with open(path, "rb") as fh:
        prog = fh.read()
    if not prog or len(prog) % 8:
        sys.exit("filter file is empty or not whole BPF instructions")
    buf = ctypes.create_string_buffer(prog, len(prog))
    fprog = SockFprog(len(prog) // 8, ctypes.addressof(buf))
    if libc.prctl(38, 1, 0, 0, 0) != 0:  # PR_SET_NO_NEW_PRIVS
        sys.exit(f"PR_SET_NO_NEW_PRIVS failed: errno {ctypes.get_errno()}")
    # seccomp(SECCOMP_SET_MODE_FILTER, 0, &fprog)
    if libc.syscall(317, 1, 0, ctypes.addressof(fprog), 0, 0, 0, 0) != 0:
        sys.exit(f"seccomp install failed: errno {ctypes.get_errno()}")


def x32_killed():
    pid = os.fork()
    if pid == 0:
        libc.syscall(X32_BIT | NR["getpid"], 0, 0, 0, 0, 0, 0)
        os._exit(0)
    _, status = os.waitpid(pid, 0)
    return os.WIFSIGNALED(status) and os.WTERMSIG(status) == signal.SIGSYS


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__.split("\n\n")[1])
    baseline = [fn() if want == "same" else "-" for _, fn, want in CHECKS]
    install(sys.argv[1])
    failed = 0
    for (label, fn, want), base in zip(CHECKS, baseline):
        got = fn()
        ok = got == base if want == "same" else got == want
        failed += not ok
        print(f"{'PASS' if ok else 'FAIL'} {label}: got={got} want={base if want == 'same' else want}", flush=True)
    ok = x32_killed()
    failed += not ok
    print(f"{'PASS' if ok else 'FAIL'} x32 ABI call kills the process with SIGSYS")
    print(f"policy_test_failed={failed}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
