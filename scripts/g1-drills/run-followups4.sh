#!/usr/bin/env bash
# G1 fourth follow-up drill: the owner chose bwrap with io_uring blocked and
# the allow list as the starting filter (2026-12-14). This re-runs the real
# workloads (Node.js, npm offline, Go vet/build/test, git, ripgrep) and the
# trimcheck probe under bwrap only, comparing: no filter, the allow list as
# drilled in follow-up 3, and the allow list with the candidate review trims
# (seccomp_allowlist.py --trim). Prints key=value evidence only. Node and Go
# are bound read-only at /opt/node and /opt/go so host paths stay out of the
# evidence. Raw stderr goes to a local log outside the repo.
#
# Usage: scripts/g1-drills/run-followups4.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
NODE_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v node)")")")"
GO_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v go)")")")"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup4-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup4-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
trap 'rm -rf "$WORK"' EXIT
PODMAN_DEFAULT=/usr/share/containers/seccomp.json  # source data only; Podman is not run

cp "$HERE/node_workload.js" "$HERE/workloads.sh" "$HERE/probe.py" "$WORK/g1/"
git -C "$REPO" bundle create "$WORK/g1/repo.bundle" HEAD 2>>"$ERR"
ALLOW_BPF="$WORK/g1/allow.bpf"; TRIM_BPF="$WORK/g1/allow-trim.bpf"

bwrap_cmd() {
  CMD=(bwrap --unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev "$@" --tmpfs /tmp
    --ro-bind "$NODE_DIR" /opt/node --ro-bind "$GO_DIR" /opt/go
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
HARD=(--unshare-user --disable-userns --assert-userns-disabled)
BMASK=(--ro-bind /dev/null /proc/sysrq-trigger)
filt() { grep -E '^[a-z0-9_]+=' ; }
run() { if [ -n "${BPF:-}" ]; then "$@" 9<"$BPF"; else "$@"; fi; }
work() { local p="$1"; shift
  rm -rf "$WORK/workspace/repo" "$WORK/workspace/npmpkg"
  local t0=$SECONDS
  run "$@" sh /g1/workloads.sh "$p" 2>>"$ERR" | filt; echo "${p}_exit_status=${PIPESTATUS[0]}"
  echo "${p}_wall_seconds=$((SECONDS - t0))"; }
probe() { local p="$1"; shift
  run "$@" python3 -I /g1/probe.py trimcheck 2>>"$ERR" | filt | sed "s/^tc_/${p}_tc_/"; }

echo "## tool versions"
echo "node=$(node --version) npm=$(npm --version 2>/dev/null) go=$(go env GOVERSION) git=$(git --version | cut -d' ' -f3) rg=$(rg --version | head -1 | cut -d' ' -f2) bwrap=$(bwrap --version | cut -d' ' -f2)"
echo "host_legacy_tiocsti=$(cat /proc/sys/dev/tty/legacy_tiocsti 2>/dev/null || echo unreadable)"

echo; echo "## filter builds"
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$ALLOW_BPF" /dev/null 2>>"$ERR" | sed 's/^/base_/'
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$TRIM_BPF" /dev/null --trim 2>>"$ERR" | sed 's/^/trim_/'

echo; echo "## bwrap hardened, no seccomp filter (baseline)"
BPF=""; bwrap_cmd "${HARD[@]}" "${BMASK[@]}"
probe bwrap_nofilter "${CMD[@]}"; work bwrap_nofilter "${CMD[@]}"

echo; echo "## bwrap hardened + allow list (follow-up 3 candidate)"
BPF="$ALLOW_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9
probe bwrap_allow "${CMD[@]}"; work bwrap_allow "${CMD[@]}"

echo; echo "## bwrap hardened + allow list with candidate review trims"
BPF="$TRIM_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9
probe bwrap_trim "${CMD[@]}"; work bwrap_trim "${CMD[@]}"
