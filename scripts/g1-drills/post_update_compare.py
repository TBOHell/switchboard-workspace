#!/usr/bin/env python3
"""Compare a fresh G1 drill run with its committed evidence file.

Usage: post_update_compare.py EVIDENCE OUTPUT PREFIX

Both files are read as key=value lines; comment lines and section headers
are ignored. A line holding several space-separated key=value pairs (the
tool-version lines) is split into its pairs. Keys matching VOLATILE are
expected to vary between runs and are reported as info only. Every other
key must be present in both files with the same value. Exit status is 1 if
any non-volatile key differs, is missing, or is new.
"""
import re
import sys

# Timings, sizes that depend on load, host environment details and tool
# versions. A version change is worth seeing, so it is printed, but the
# behaviour keys decide pass or fail.
VOLATILE = re.compile(
    r"(_seconds|_ms|_wall|_bytes_written|^stderr_bytes|_peak|_count_host|"
    r"^host_lc_env_|^neg_no_clearenv_lc_env_(count|unexpected_count)$|^(node|npm|go|git|rg|bwrap|systemd|python)$)"
)
PAIR = re.compile(r"([a-z0-9_]+)=(\S*)")


def load(path):
    out = {}
    with open(path) as f:
        for line in f:
            line = line.rstrip("\n")
            if not line or line.startswith("#"):
                continue
            pairs = PAIR.findall(line) if " " in line and line.count("=") > 1 else None
            if pairs:
                out.update(pairs)
            elif re.match(r"^[a-z0-9_]+=", line):
                k, v = line.split("=", 1)
                out[k] = v
    for k, v in out.items():
        # Interface names identify hardware; the evidence redacts every
        # non-loopback name to <if>, so do the same before comparing.
        if k.endswith("net_ifaces"):
            out[k] = ",".join(i if i in ("lo", "none") else "<if>" for i in v.split(","))
    return out


def main():
    ref, got, prefix = load(sys.argv[1]), load(sys.argv[2]), sys.argv[3]
    diffs = info = 0
    for k in sorted(set(ref) | set(got)):
        a, b = ref.get(k, "<missing>"), got.get(k, "<missing>")
        if a == b:
            continue
        if VOLATILE.search(k):
            info += 1
            print(f"{prefix}_info {k}: evidence={a} now={b}")
        else:
            diffs += 1
            print(f"{prefix}_DIFF {k}: evidence={a} now={b}")
    same = sum(1 for k in ref if ref.get(k) == got.get(k))
    print(f"{prefix}_keys_matched={same} {prefix}_diffs={diffs} {prefix}_info={info}")
    return 1 if diffs else 0


if __name__ == "__main__":
    sys.exit(main())
