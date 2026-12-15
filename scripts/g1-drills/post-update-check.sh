#!/usr/bin/env bash
# Post-OS-update regression check for ADR-0028. SteamOS updates replace /usr,
# which can change bwrap, systemd, libseccomp and the kernel. ADR-0028 says the
# G1 drills must be re-run after each update. This re-runs the fourth follow-up
# (allow list, trimcheck including the libseccomp silent-drop ioctl rule, real
# workloads) and the sixth follow-up (every launcher duty with negative
# controls), then compares each key=value line with the committed evidence.
#
# Output: one line per difference (key, expected, got) and a summary. Keys
# that vary between runs (timings, host environment counts, versions) are
# listed as "info" and never fail the check. Exit status 0 means every other
# key matched; 1 means at least one did not, so a person must read the diff
# before trusting the launcher on this OS build.
#
# Raw output and stderr go to a temporary directory that is removed on exit
# unless G1_KEEP=1. Nothing is written into the repository.
#
# Usage: scripts/g1-drills/post-update-check.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
EVID="$(cd "$HERE/../../evidence/g1" && pwd)"
TMP="$(mktemp -d)"
[ "${G1_KEEP:-0}" = 1 ] || trap 'rm -rf "$TMP"' EXIT

run() { # name script evidence
  local name="$1" script="$2" ref="$3"
  echo "## $name: running $script"
  G1_LOG_DIR="$TMP/$name-raw" "$HERE/$script" >"$TMP/$name.out" 2>"$TMP/$name.err"
  echo "${name}_script_exit=$?"
  python3 -I "$HERE/post_update_compare.py" "$EVID/$ref" "$TMP/$name.out" "$name"
}

echo "## host"
echo "kernel=$(uname -r | cut -d- -f1) bwrap=$(bwrap --version | cut -d' ' -f2) systemd=$(systemctl --version | head -1 | cut -d' ' -f2)"
echo "libseccomp=$(python3 -I -c 'import ctypes,ctypes.util;l=ctypes.CDLL(ctypes.util.find_library("seccomp"));
class V(ctypes.Structure):_fields_=[("a",ctypes.c_uint),("b",ctypes.c_uint),("c",ctypes.c_uint)]
l.seccomp_version.restype=ctypes.POINTER(V);v=l.seccomp_version().contents;print(f"{v.a}.{v.b}.{v.c}")')"
echo

failed_scopes() { systemctl --user list-units --all --no-legend --state=failed | grep -c 'run-' || true; }
before=$(failed_scopes)
fail=0
run allowlist_workloads run-followups4.sh g1-followup4-allowlist-trim-steamdeck-2026-12-14.txt || fail=1
echo
run launcher_duties run-followups6.sh g1-followup6-launcher-duties-steamdeck-2026-12-14.txt || fail=1
echo
leftover=$(( $(failed_scopes) - before ))
echo "new_failed_run_scopes=$leftover"
[ "$leftover" = 0 ] || fail=1
if [ "$fail" = 0 ]; then echo "RESULT=PASS"; else echo "RESULT=REVIEW"; fi
[ "${G1_KEEP:-0}" = 1 ] && echo "raw output kept in a temporary directory (G1_KEEP=1)"
exit "$fail"
