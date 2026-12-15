#!/usr/bin/env bash
# Post-OS-update regression check for ADR-0028. SteamOS updates replace /usr,
# which can change bwrap, systemd, libseccomp and the kernel. ADR-0028 says the
# G1 drills must be re-run after each update. This re-runs the fourth follow-up
# (allow list, trimcheck including the libseccomp silent-drop ioctl rule, real
# workloads) and the sixth follow-up (every launcher duty with negative
# controls), then compares each key=value line with the committed evidence.
# It also compiles the agent seccomp policy (policy/seccomp/agent-x86_64.json)
# with scripts/seccomp/check_policy.sh, which compares the BPF and JSON
# digests with the pinned values and tests the filter's outcomes. Podman's
# host profile is compared for information only.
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

# Reference digests from docs/implementation/g1-seccomp-allowlist-review.md
# (Podman default profile and the --trim build with libseccomp 2.6.0). A
# mismatch means the policy input or the generated filter changed; a person
# must review it before trusting the launcher.
# The agent policy is our own file (policy/seccomp/agent-x86_64.json); its
# expected digests live beside it. Podman's host profile is only a comparison
# reference now: a change there is information, not a failure.
PODMAN_REF_SHA=9b755202516aee4b45d9d411ab800c20fe4f7af97166a93b7f07d5b16c1a4ecd
policy_check() {
  local src=/usr/share/containers/seccomp.json got ok=0 cmp=()
  echo "## agent seccomp policy"
  got=$(sha256sum "$src" 2>/dev/null | cut -d' ' -f1)
  if [ "$got" = "$PODMAN_REF_SHA" ]; then
    echo "info podman_reference_digest=unchanged"
  else
    echo "info podman_reference_digest=changed (compare below; review if anything is unreviewed)"
  fi
  [ -r "$src" ] && cmp=(--compare-podman="$src")
  "$HERE/../seccomp/check_policy.sh" "${cmp[@]}" >"$TMP/policy.out" 2>&1 || ok=1
  grep -v '^reference_' "$TMP/policy.out"
  sed -n 's/^reference_/info reference_/p' "$TMP/policy.out"
  if grep -q '^reference_podman_allows_unreviewed=.' "$TMP/policy.out"; then
    echo "info NOTE: Podman now allows calls this policy has not reviewed; consider a review entry"
  fi
  return "$ok"
}

failed_scopes() { systemctl --user list-units --all --no-legend --state=failed | grep -c 'run-' || true; }
before=$(failed_scopes)
fail=0
policy_check || fail=1
echo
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
