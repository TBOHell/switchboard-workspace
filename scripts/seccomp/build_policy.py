#!/usr/bin/env python3
"""Compile the agent sandbox seccomp policy into BPF and an OCI JSON profile.

Usage: build_policy.py POLICY_JSON OUT_BPF OUT_JSON [--compare-podman=PROFILE]

POLICY_JSON is the reviewed policy source, policy/seccomp/agent-x86_64.json.
It is the only input. OUT_BPF is classic BPF for `bwrap --seccomp FD`; OUT_JSON
is an OCI profile for `podman run --security-opt seccomp=FILE`.

--compare-podman=PROFILE prints, for information only, which calls a Podman
default profile allows that this policy does not, and the other way round.
The Podman profile never changes the output.

The compiler refuses to build when:
  - the policy has unknown keys, kinds or errno names;
  - a listed call is unknown to libseccomp for the native arch (a silent skip
    would change the filter between hosts);
  - a call has both plain and argument-checked rules (libseccomp 2.6.0 drops
    the argument-checked rules silently);
  - a call is listed twice, or a never_allow call is allowed in any form;
  - an "allow except" expansion does not cover exactly the right values.

Rules are added in a fixed order (plain allows sorted, refusals sorted, then
argument rules in file order) so that libseccomp exports the same bytes for
the same policy. Int-typed arguments are compared on the low 32 bits when the
policy says width 32, since the kernel truncates them.
"""
import ctypes
import ctypes.util
import errno
import json
import os
import sys

SCMP_ACT_ALLOW = 0x7FFF0000
SCMP_ARCH_X86_64 = 0xC000003E
OPS = {"SCMP_CMP_EQ": 4, "SCMP_CMP_GE": 5, "SCMP_CMP_MASKED_EQ": 7}
ERRNOS = {"EPERM": errno.EPERM, "ENOSYS": errno.ENOSYS, "EAFNOSUPPORT": errno.EAFNOSUPPORT}
TOP_KEYS = {"policy", "format", "arch", "status", "credit", "compiler", "default",
            "allow", "refuse", "argument_rules", "never_allow"}


def SCMP_ACT_ERRNO(e):
    return 0x00050000 | (e & 0xFFFF)


def fail(msg):
    sys.exit(f"build_policy: {msg}")


def num(v):
    return int(v, 0) if isinstance(v, str) else int(v)


def errno_of(name):
    if name not in ERRNOS:
        fail(f"unsupported errno {name!r}")
    return ERRNOS[name]


def complement(blocked, width):
    """Return (mask, value) pairs whose union is every width-bit value except
    those in blocked. libseccomp has no masked not-equal, and it silently drops
    conditional rules for a call that also has an unconditional rule, so an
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


def check_complement(pairs, blocked, width):
    full = (1 << width) - 1
    covered = 0
    for mask, value in pairs:
        if mask & ~full or value & ~mask:
            fail("complement produced an out-of-range pair")
        if any(b & mask == value for b in blocked):
            fail("complement covers a blocked value")
        covered += 1 << (width - bin(mask).count("1"))
    # The pairs come from disjoint subtrees, so the count must be exact.
    if covered != (1 << width) - len(set(blocked)):
        fail("complement does not cover every other value")


class ArgCmp(ctypes.Structure):
    _fields_ = [("arg", ctypes.c_uint), ("op", ctypes.c_int),
                ("datum_a", ctypes.c_uint64), ("datum_b", ctypes.c_uint64)]


def jarg(index, op, a, b=0):
    return {"index": index, "value": a, "valueTwo": b, "op": op}


def expand(rule):
    """Turn one argument rule into an ordered list of (errno or None, [jarg])."""
    arg = rule["arg"]
    out = []
    mentioned = set()
    for case in rule["cases"]:
        kind = case["kind"]
        if kind == "flags_clear":
            flags = num(case["flags"])
            out.append((None, [jarg(arg, "SCMP_CMP_MASKED_EQ", flags, 0)]))
            out.append((errno_of(case["otherwise_errno"]),
                        [jarg(arg, "SCMP_CMP_MASKED_EQ", flags, flags)]))
        elif kind == "allow_equal":
            for v in case["values"]:
                mentioned.add(num(v["value"]))
                out.append((None, [jarg(arg, "SCMP_CMP_EQ", num(v["value"]))]))
        elif kind == "allow_except":
            width = case["width"]
            if width not in (32, 64):
                fail(f"{rule['syscall']}: width must be 32 or 64")
            prefix, target = [], arg
            if "when_equal" in case:
                w = num(case["when_equal"]["value"])
                mentioned.add(w)
                prefix = [jarg(arg, "SCMP_CMP_EQ", w)]
                target = case["arg"]
            blocked = [num(e["value"]) for e in case["except"]]
            pairs = complement(blocked, width)
            check_complement(pairs, blocked, width)
            full = (1 << width) - 1
            for mask, value in pairs:
                out.append((None, prefix + [jarg(target, "SCMP_CMP_MASKED_EQ", mask, value)]))
            for e in case["except"]:
                out.append((errno_of(e["errno"]),
                            prefix + [jarg(target, "SCMP_CMP_MASKED_EQ", full, num(e["value"]))]))
        elif kind == "refuse_other_values":
            below, e = num(case["below"]), errno_of(case["errno"])
            for v in range(below):
                if v not in mentioned:
                    out.append((e, [jarg(arg, "SCMP_CMP_EQ", v)]))
            out.append((e, [jarg(arg, "SCMP_CMP_GE", below)]))
        else:
            fail(f"{rule['syscall']}: unknown case kind {kind!r}")
    return out


def load(path):
    with open(path) as fh:
        pol = json.load(fh)
    extra = set(pol) - TOP_KEYS
    if extra:
        fail(f"unknown policy keys: {sorted(extra)}")
    if pol.get("format") != 1 or pol.get("arch") != "x86_64":
        fail("only format 1 on x86_64 is supported")
    allow = [n for names in pol["allow"].values() for n in names]
    refuse = [r["name"] for r in pol["refuse"]]
    argrules = [r["syscall"] for r in pol["argument_rules"]]
    listed = allow + refuse + argrules
    dupes = sorted({n for n in listed if listed.count(n) > 1})
    if dupes:
        # Also catches plain + argument-checked rules for one call.
        fail(f"calls listed more than once: {dupes}")
    never = {r["name"] for r in pol["never_allow"]}
    bad = sorted(never & set(allow + argrules))
    if bad:
        fail(f"never_allow calls are allowed: {bad}")
    for r in pol["refuse"]:
        if not r.get("reason"):
            fail(f"{r['name']}: refusal has no reason")
    return pol, sorted(allow), sorted(pol["refuse"], key=lambda r: r["name"])


def resolve_podman(path):
    """Names a Podman default profile allows on amd64 with no capabilities."""
    with open(path) as fh:
        profile = json.load(fh)
    names = set()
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
        names.update(r["names"])
    return names


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    opts = [a for a in sys.argv[1:] if a.startswith("--")]
    if len(args) != 3:
        fail(__doc__.split("\n\n")[1])
    src, out_bpf, out_json = args
    compare = None
    for o in opts:
        if o.startswith("--compare-podman="):
            compare = o.split("=", 1)[1]
        else:
            fail(f"unknown option {o}")
    pol, allow, refuse = load(src)

    lib = ctypes.CDLL(ctypes.util.find_library("seccomp") or "libseccomp.so.2")
    lib.seccomp_init.restype = ctypes.c_void_p
    lib.seccomp_init.argtypes = [ctypes.c_uint32]
    lib.seccomp_arch_native.restype = ctypes.c_uint32
    lib.seccomp_syscall_resolve_name.argtypes = [ctypes.c_char_p]
    lib.seccomp_rule_add_array.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_int,
                                           ctypes.c_uint, ctypes.POINTER(ArgCmp)]
    lib.seccomp_export_bpf.argtypes = [ctypes.c_void_p, ctypes.c_int]
    lib.seccomp_release.argtypes = [ctypes.c_void_p]
    lib.seccomp_version.restype = ctypes.POINTER(ctypes.c_uint * 3)
    if lib.seccomp_arch_native() != SCMP_ARCH_X86_64:
        fail("native arch is not x86_64")
    ver = ".".join(str(x) for x in lib.seccomp_version().contents)

    default_errno = errno_of(pol["default"]["errno"])
    ctx = lib.seccomp_init(SCMP_ACT_ERRNO(default_errno))
    if not ctx:
        fail("seccomp_init failed")

    def add(action, name, cmps=()):
        n = lib.seccomp_syscall_resolve_name(name.encode())
        if n < 0:
            fail(f"{name}: unknown to libseccomp {ver} on x86_64")
        arr = (ArgCmp * len(cmps))(*cmps) if cmps else None
        rc = lib.seccomp_rule_add_array(ctx, action, n, len(cmps), arr)
        if rc != 0:
            fail(f"rule {name} failed: {rc}")

    rules = []
    for n in allow:
        add(SCMP_ACT_ALLOW, n)
    rules.append({"names": allow, "action": "SCMP_ACT_ALLOW"})

    by_errno = {}
    for r in refuse:
        e = errno_of(r["errno"])
        add(SCMP_ACT_ERRNO(e), r["name"])
        by_errno.setdefault(e, []).append(r["name"])
    for e, names in sorted(by_errno.items()):
        rules.append({"names": names, "action": "SCMP_ACT_ERRNO", "errnoRet": e})

    arg_rule_count = 0
    for rule in pol["argument_rules"]:
        name = rule["syscall"]
        for e, jargs in expand(rule):
            cmps = [ArgCmp(a["index"], OPS[a["op"]], a["value"], a["valueTwo"]) for a in jargs]
            add(SCMP_ACT_ALLOW if e is None else SCMP_ACT_ERRNO(e), name, cmps)
            if e is None:
                rules.append({"names": [name], "action": "SCMP_ACT_ALLOW", "args": jargs})
            else:
                rules.append({"names": [name], "action": "SCMP_ACT_ERRNO", "errnoRet": e, "args": jargs})
            arg_rule_count += 1

    fd = os.open(out_bpf, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    rc = lib.seccomp_export_bpf(ctx, fd)
    os.close(fd)
    lib.seccomp_release(ctx)
    if rc != 0:
        fail(f"export failed: {rc}")

    out = {"defaultAction": "SCMP_ACT_ERRNO", "defaultErrnoRet": default_errno,
           "archMap": [{"architecture": "SCMP_ARCH_X86_64", "subArchitectures": []}],
           "syscalls": rules}
    with open(out_json, "w") as fh:
        json.dump(out, fh, indent=1)

    print(f"policy_libseccomp={ver}")
    print(f"policy_allowed_plain={len(allow)}")
    print(f"policy_refused={len(refuse)}")
    print(f"policy_argument_rules={arg_rule_count}")
    print(f"policy_never_allow={len(pol['never_allow'])}")
    print(f"policy_bpf_bytes={os.path.getsize(out_bpf)}")
    if compare:
        # Only native calls count; Podman lists names for every arch.
        podman = {n for n in resolve_podman(compare)
                  if lib.seccomp_syscall_resolve_name(n.encode()) >= 0}
        ours = set(allow) | {r["syscall"] for r in pol["argument_rules"]}
        reviewed = {r["name"] for r in refuse} | {r["name"] for r in pol["never_allow"]}
        print("reference_podman_allows_unreviewed=" + ",".join(sorted(podman - ours - reviewed)))
        print("reference_podman_allows_refused=" + ",".join(sorted((podman - ours) & reviewed)))
        print("reference_policy_allows_beyond_podman=" + ",".join(sorted(ours - podman)))


if __name__ == "__main__":
    main()
