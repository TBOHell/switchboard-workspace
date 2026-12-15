#!/usr/bin/env bash
# Compile the agent seccomp policy, compare the outputs with the pinned
# digests, and run the behavioural test under the compiled filter.
#
# Usage: check_policy.sh [--compare-podman=PROFILE]
#
# Fails (exit 1) when the build fails, the JSON digest differs, the BPF digest
# differs on the pinned libseccomp version, or a behavioural check fails.
# The Podman comparison is information only.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
POLICY="$ROOT/policy/seccomp/agent-x86_64.json"
DIGESTS="$ROOT/policy/seccomp/agent-x86_64.digests"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

want() { sed -n "s/^$1=//p" "$DIGESTS"; }
fail=0
if ! python3 -I "$HERE/build_policy.py" "$POLICY" "$TMP/agent.bpf" "$TMP/agent.json" "$@" >"$TMP/build.out" 2>"$TMP/build.err"; then
  echo "policy_build=FAILED"
  sed 's/^/  /' "$TMP/build.err"
  exit 1
fi
cat "$TMP/build.out"
ver=$(sed -n 's/^policy_libseccomp=//p' "$TMP/build.out")

got=$(sha256sum "$TMP/agent.json" | cut -d' ' -f1)
if [ "$got" = "$(want json_sha256)" ]; then echo "policy_json_digest=match"; else echo "policy_json_digest=DIFF"; fail=1; fi
got=$(sha256sum "$TMP/agent.bpf" | cut -d' ' -f1)
if [ "$got" = "$(want bpf_sha256)" ]; then
  echo "policy_bpf_digest=match"
elif [ "$ver" = "$(want bpf_libseccomp)" ]; then
  echo "policy_bpf_digest=DIFF"; fail=1
else
  echo "policy_bpf_digest=unpinned (libseccomp $ver; digest pinned for $(want bpf_libseccomp))"
fi

python3 -I "$HERE/test_policy.py" "$TMP/agent.bpf" >"$TMP/test.out" 2>&1 || fail=1
grep -E '^(FAIL|policy_test_failed=)' "$TMP/test.out"
[ -n "${POLICY_TEST_VERBOSE:-}" ] && cat "$TMP/test.out"
exit "$fail"
