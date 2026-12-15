#!/usr/bin/env python3
"""Build a G1 candidate allow-list seccomp policy for both backends.

Superseded for production on 2026-12-15 by policy/seccomp/agent-x86_64.json
and scripts/seccomp/build_policy.py, which produce byte-identical output. Kept
so the G1 drill evidence can be reproduced; do not change the policy here.

Usage: seccomp_allowlist.py PODMAN_DEFAULT_JSON OUT_BPF OUT_JSON [--trim]
                            [--expect-source-sha256=HEX]

--expect-source-sha256 refuses to build unless the source profile's SHA-256
matches HEX. The source is read from the host, so without it a SteamOS update
can change the generated filter silently. The digest seen on the drill host on
2026-12-15 is recorded in docs/implementation/g1-seccomp-allowlist-review.md.

Source: the host's Podman default profile (an allow list whose default
action is ENOSYS). It is resolved for x86_64 with no capabilities, which
matches both sandboxes (bwrap --cap-drop ALL, podman --cap-drop=all).
Then:
  - every name in TIGHTEN is removed from the allow list (falls to ENOSYS
    default) and given an explicit EPERM rule;
  - clone is allowed only when CLONE_NEWUSER is clear;
  - clone3 is left out (ENOSYS) so libc falls back to clone;
  - io_uring_* stay out (Podman already omits them; their operations are
    not visible to seccomp).
Outputs: classic BPF for `bwrap --seccomp FD`, and an OCI/Podman JSON
profile for `podman run --security-opt seccomp=FILE`. Native arch only;
foreign ABIs (x32, i386) are killed (BPF) or not listed (JSON).
With --trim (fourth follow-up; the trims, socket families and ioctl rule were
approved by the owner on 2026-12-14, see ADR-0028 and the review sign-off):
  - every name in TRIM is dropped from the allow list (ENOSYS default);
  - ioctl TIOCSTI and TIOCLINUX get EPERM so the guard does not depend on
    the host's dev.tty.legacy_tiocsti sysctl;
  - socket() is allowed only for AF_UNIX, AF_INET, AF_INET6 and AF_NETLINK
    (minus NETLINK_AUDIT); every other family gets EAFNOSUPPORT.
  Int-typed arguments (ioctl cmd, socket protocol) are compared on their
  low 32 bits only, since the kernel truncates them. libseccomp drops a
  conditional rule silently when the same call also has an unconditional
  rule, so "allow except X" is written as a set of masked allow rules.
This is a drill builder, not the production policy source: it still depends on
the host's source profile and libseccomp (see the review's open items).
"""
import ctypes
import ctypes.util
import errno
import hashlib
import json
import os
import sys

SCMP_ACT_ALLOW = 0x7FFF0000
SCMP_ACT_KILL_PROCESS = 0x80000000


def SCMP_ACT_ERRNO(e):
    return 0x00050000 | (e & 0xFFFF)


OPS = {"SCMP_CMP_NE": 1, "SCMP_CMP_LT": 2, "SCMP_CMP_LE": 3, "SCMP_CMP_EQ": 4,
       "SCMP_CMP_GE": 5, "SCMP_CMP_GT": 6, "SCMP_CMP_MASKED_EQ": 7}
CLONE_NEWUSER = 0x10000000

# Allowed by Podman's default profile on this host but not needed by a
# managed agent session (found by the first follow-up drill), plus the
# namespace and mount calls Podman allows unconditionally.
TIGHTEN = [
    "unshare", "setns", "mount", "umount", "umount2", "pivot_root",
    "move_mount", "open_tree", "fsopen", "fsconfig", "fsmount", "fspick",
    "mount_setattr",
    "ptrace", "process_vm_readv", "process_vm_writev", "pidfd_getfd",
    "keyctl", "add_key", "request_key",
    "personality", "userfaultfd", "syslog", "name_to_handle_at",
    "fanotify_init",
]
# Candidate trims from the call-by-call review
# (docs/implementation/g1-seccomp-allowlist-review.md).
TRIM = [
    "reboot", "modify_ldt", "epoll_ctl_old", "epoll_wait_old", "fanotify_mark",
    "set_thread_area", "get_thread_area", "remap_file_pages", "memfd_secret",
]
TIOCSTI, TIOCLINUX = 0x5412, 0x541C
AF_UNIX, AF_INET, AF_INET6, AF_NETLINK, AF_MAX = 1, 2, 10, 16, 46
NETLINK_AUDIT = 9
NEVER = {"clone", "clone3", "io_uring_setup", "io_uring_enter", "io_uring_register"}


def complement(blocked, width=32):
    """Return (mask, value) pairs whose union is every width-bit value except
    those in blocked. libseccomp has no masked not-equal, and it silently drops
    conditional rules for a syscall that also has an unconditional rule, so an
    "allow except" policy must be spelled out as allow rules on the rest."""
    out = []

    def walk(bit, mask, value, left):
        if not left:
            out.append((mask, value))
            return
        if bit < 0:
            return  # exactly a blocked value
        b = 1 << bit
        for v in (0, b):
            walk(bit - 1, mask | b, value | v, [x for x in left if x & b == v])
    walk(width - 1, 0, 0, sorted(set(blocked)))
    return out


class ArgCmp(ctypes.Structure):
    _fields_ = [("arg", ctypes.c_uint), ("op", ctypes.c_int),
                ("datum_a", ctypes.c_uint64), ("datum_b", ctypes.c_uint64)]


def resolve(profile):
    """Return (plain_allow_names, conditional_allow_rules) for amd64, no caps."""
    plain, cond = set(), []
    for r in profile["syscalls"]:
        if r["action"] != "SCMP_ACT_ALLOW":
            continue
        inc, exc = r.get("includes") or {}, r.get("excludes") or {}
        if inc.get("caps") or inc.get("minKernel"):
            continue
        if inc.get("arches") and "amd64" not in inc["arches"]:
            continue
        if exc.get("arches") and "amd64" in exc["arches"]:
            continue
        if r.get("args"):
            cond.append(r)
        else:
            plain.update(r["names"])
    return plain, cond


def main():
    src, out_bpf, out_json = sys.argv[1:4]
    trim = "--trim" in sys.argv[4:]
    expect = [a.split("=", 1)[1].lower() for a in sys.argv[4:]
              if a.startswith("--expect-source-sha256=")]
    with open(src, "rb") as fh:
        raw = fh.read()
    if expect and hashlib.sha256(raw).hexdigest() != expect[-1]:
        sys.exit("source profile SHA-256 does not match --expect-source-sha256; "
                 "review the changed profile before building")
    profile = json.loads(raw)
    plain, cond = resolve(profile)
    tighten = set(TIGHTEN)
    plain -= tighten | NEVER
    cond = [r for r in cond if not (set(r["names"]) & (tighten | NEVER))]
    trimmed = []
    if trim:
        trimmed = sorted(plain & set(TRIM))
        plain -= set(TRIM)
        plain.discard("ioctl")  # re-added below with TIOCSTI/TIOCLINUX rules
        cond = [r for r in cond if "socket" not in r["names"]]  # replaced below

    lib = ctypes.CDLL(ctypes.util.find_library("seccomp") or "libseccomp.so.2")
    lib.seccomp_init.restype = ctypes.c_void_p
    lib.seccomp_init.argtypes = [ctypes.c_uint32]
    lib.seccomp_syscall_resolve_name.argtypes = [ctypes.c_char_p]
    lib.seccomp_rule_add_array.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_int,
                                           ctypes.c_uint, ctypes.POINTER(ArgCmp)]
    lib.seccomp_export_bpf.argtypes = [ctypes.c_void_p, ctypes.c_int]
    lib.seccomp_release.argtypes = [ctypes.c_void_p]
    ctx = lib.seccomp_init(SCMP_ACT_ERRNO(errno.ENOSYS))
    if not ctx:
        sys.exit("seccomp_init failed")

    skipped = []
    kinds = {}  # name -> {"plain", "cond"}

    def add(action, name, cmps=()):
        n = lib.seccomp_syscall_resolve_name(name.encode())
        if n < 0:  # name exists only on other arches or newer kernels
            skipped.append(name)
            return False
        kinds.setdefault(name, set()).add("cond" if cmps else "plain")
        if len(kinds[name]) > 1:  # libseccomp would silently drop the conditional rules
            sys.exit(f"{name}: unconditional and conditional rules mixed")
        arr = (ArgCmp * len(cmps))(*cmps) if cmps else None
        rc = lib.seccomp_rule_add_array(ctx, action, n, len(cmps), arr)
        if rc != 0:
            sys.exit(f"rule {name} failed: {rc}")
        return True

    allowed = sorted(n for n in plain if add(SCMP_ACT_ALLOW, n))
    for r in cond:
        cmps = [ArgCmp(a["index"], OPS[a["op"]], a["value"], a.get("valueTwo", 0)) for a in r["args"]]
        for n in r["names"]:
            add(SCMP_ACT_ALLOW, n, cmps)
    eperm = SCMP_ACT_ERRNO(errno.EPERM)
    denied = sorted(n for n in tighten if add(eperm, n))
    add(SCMP_ACT_ALLOW, "clone", [ArgCmp(0, OPS["SCMP_CMP_MASKED_EQ"], CLONE_NEWUSER, 0)])
    add(eperm, "clone", [ArgCmp(0, OPS["SCMP_CMP_MASKED_EQ"], CLONE_NEWUSER, CLONE_NEWUSER)])
    extra = []
    if trim:
        meq = OPS["SCMP_CMP_MASKED_EQ"]
        ioctl_allow = complement([TIOCSTI, TIOCLINUX])
        for mask, value in ioctl_allow:
            add(SCMP_ACT_ALLOW, "ioctl", [ArgCmp(1, meq, mask, value)])
            extra.append({"names": ["ioctl"], "action": "SCMP_ACT_ALLOW",
                          "args": [{"index": 1, "value": mask, "valueTwo": value, "op": "SCMP_CMP_MASKED_EQ"}]})
        for req in (TIOCSTI, TIOCLINUX):
            add(eperm, "ioctl", [ArgCmp(1, meq, 0xFFFFFFFF, req)])
            extra.append({"names": ["ioctl"], "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EPERM,
                          "args": [{"index": 1, "value": 0xFFFFFFFF, "valueTwo": req, "op": "SCMP_CMP_MASKED_EQ"}]})
        eaf = SCMP_ACT_ERRNO(errno.EAFNOSUPPORT)
        for fam in (AF_UNIX, AF_INET, AF_INET6):
            add(SCMP_ACT_ALLOW, "socket", [ArgCmp(0, OPS["SCMP_CMP_EQ"], fam, 0)])
            extra.append({"names": ["socket"], "action": "SCMP_ACT_ALLOW",
                          "args": [{"index": 0, "value": fam, "valueTwo": 0, "op": "SCMP_CMP_EQ"}]})
        # protocol is a 32-bit int in the kernel: compare only the low 32 bits, or
        # (1 << 32) | NETLINK_AUDIT would pass an "arg2 != 9" rule and still open audit.
        for mask, value in complement([NETLINK_AUDIT]):
            add(SCMP_ACT_ALLOW, "socket", [ArgCmp(0, OPS["SCMP_CMP_EQ"], AF_NETLINK, 0),
                                           ArgCmp(2, meq, mask, value)])
            extra.append({"names": ["socket"], "action": "SCMP_ACT_ALLOW",
                          "args": [{"index": 0, "value": AF_NETLINK, "valueTwo": 0, "op": "SCMP_CMP_EQ"},
                                   {"index": 2, "value": mask, "valueTwo": value, "op": "SCMP_CMP_MASKED_EQ"}]})
        add(eperm, "socket", [ArgCmp(0, OPS["SCMP_CMP_EQ"], AF_NETLINK, 0),
                              ArgCmp(2, meq, 0xFFFFFFFF, NETLINK_AUDIT)])
        extra.append({"names": ["socket"], "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EPERM,
                      "args": [{"index": 0, "value": AF_NETLINK, "valueTwo": 0, "op": "SCMP_CMP_EQ"},
                               {"index": 2, "value": 0xFFFFFFFF, "valueTwo": NETLINK_AUDIT, "op": "SCMP_CMP_MASKED_EQ"}]})
        for fam in range(AF_MAX):
            if fam in (AF_UNIX, AF_INET, AF_INET6, AF_NETLINK):
                continue
            add(eaf, "socket", [ArgCmp(0, OPS["SCMP_CMP_EQ"], fam, 0)])
            extra.append({"names": ["socket"], "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EAFNOSUPPORT,
                          "args": [{"index": 0, "value": fam, "valueTwo": 0, "op": "SCMP_CMP_EQ"}]})
        add(eaf, "socket", [ArgCmp(0, OPS["SCMP_CMP_GE"], AF_MAX, 0)])
        extra.append({"names": ["socket"], "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EAFNOSUPPORT,
                      "args": [{"index": 0, "value": AF_MAX, "valueTwo": 0, "op": "SCMP_CMP_GE"}]})

    fd = os.open(out_bpf, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    rc = lib.seccomp_export_bpf(ctx, fd)
    os.close(fd)
    lib.seccomp_release(ctx)
    if rc != 0:
        sys.exit(f"export failed: {rc}")

    rules = [{"names": allowed, "action": "SCMP_ACT_ALLOW"}]
    rules += [{"names": r["names"], "action": "SCMP_ACT_ALLOW", "args": r["args"]} for r in cond]
    rules.append({"names": denied, "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EPERM})
    rules.append({"names": ["clone"], "action": "SCMP_ACT_ALLOW",
                  "args": [{"index": 0, "value": CLONE_NEWUSER, "valueTwo": 0, "op": "SCMP_CMP_MASKED_EQ"}]})
    rules.append({"names": ["clone"], "action": "SCMP_ACT_ERRNO", "errnoRet": errno.EPERM,
                  "args": [{"index": 0, "value": CLONE_NEWUSER, "valueTwo": CLONE_NEWUSER,
                            "op": "SCMP_CMP_MASKED_EQ"}]})
    rules += extra
    out = {"defaultAction": "SCMP_ACT_ERRNO", "defaultErrnoRet": errno.ENOSYS,
           "archMap": [{"architecture": "SCMP_ARCH_X86_64", "subArchitectures": []}],
           "syscalls": rules}
    with open(out_json, "w") as fh:
        json.dump(out, fh, indent=1)

    print(f"allowlist_allowed_plain={len(allowed)}")
    print(f"allowlist_allowed_conditional={sum(len(r['names']) for r in cond)}")
    print(f"allowlist_tightened_eperm={len(denied)}")
    print(f"allowlist_names_unknown_to_libseccomp={len(skipped)}")
    print(f"allowlist_io_uring_allowed={'io_uring_setup' in allowed}")
    print(f"allowlist_trim={trim}")
    print(f"allowlist_trimmed={len(trimmed)}")
    print(f"allowlist_ioctl_allow_rules={len(ioctl_allow) if trim else 0}")
    print(f"allowlist_bpf_bytes={os.path.getsize(out_bpf)}")


if __name__ == "__main__":
    main()
