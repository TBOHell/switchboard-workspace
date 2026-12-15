#!/usr/bin/env bash
# G1 fifth follow-up drill, after the owner accepted ADR-0028 (2026-12-14).
# 1. Launcher RLIMIT pin regression: the rlimits probe under bwrap hardened +
#    the trimmed allow list, inside a systemd user scope, with inherited
#    limits and with the ADR-0028 pins (RTPRIO=0, NICE=0, explicit MEMLOCK)
#    set by prlimit just before bwrap, as the launcher would before exec.
# 2. The real workloads (Node, npm offline, Go, git, ripgrep) with the pins.
# 3. A SQLite workload (WAL, synchronous=FULL, concurrent reader, FTS5,
#    checkpoint, integrity check) with and without the filter.
# Prints key=value evidence only; raw stderr goes to a log outside the repo.
#
# Usage: scripts/g1-drills/run-followups5.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
NODE_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v node)")")")"
GO_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v go)")")")"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup5-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup5-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
trap 'rm -rf "$WORK"' EXIT
PODMAN_DEFAULT=/usr/share/containers/seccomp.json  # source data only; Podman is not run
MEMLOCK_PIN=65536  # drill candidate for the explicit MEMLOCK value (64 KiB)

cp "$HERE/node_workload.js" "$HERE/workloads.sh" "$HERE/probe.py" "$HERE/db_workload.py" "$WORK/g1/"
git -C "$REPO" bundle create "$WORK/g1/repo.bundle" HEAD 2>>"$ERR"
TRIM_BPF="$WORK/g1/allow-trim.bpf"

SCOPE=(systemd-run --user --scope --quiet -p MemoryMax=2G -p MemorySwapMax=0 -p TasksMax=512 -p CPUQuota=200%)
PINS=(prlimit --rtprio=0:0 --nice=0:0 "--memlock=$MEMLOCK_PIN:$MEMLOCK_PIN" --)
bwrap_cmd() {
  CMD=(bwrap --unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev --ro-bind /dev/null /proc/sysrq-trigger --tmpfs /tmp
    --unshare-user --disable-userns --assert-userns-disabled "$@"
    --ro-bind "$NODE_DIR" /opt/node --ro-bind "$GO_DIR" /opt/go
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
filt() { grep -E '^[a-z0-9_]+=' ; }
run() { if [ -n "${BPF:-}" ]; then "$@" 9<"$BPF"; else "$@"; fi; }
pre() { sed "s/^/$1_/"; }

echo "## tool versions"
echo "bwrap=$(bwrap --version | cut -d' ' -f2) systemd=$(systemctl --version | head -1 | cut -d' ' -f2) prlimit=$(prlimit --version | awk '{print $NF}') python=$(python3 -c 'import platform;print(platform.python_version())')"

echo; echo "## filter build"
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$TRIM_BPF" /dev/null --trim 2>>"$ERR" | sed 's/^/trim_/'

echo; echo "## host control (unsandboxed, inherited limits)"
python3 -I "$HERE/probe.py" rlimits 2>>"$ERR" | filt | pre host

BPF="$TRIM_BPF"; bwrap_cmd --seccomp 9
echo; echo "## scope + bwrap hardened + trimmed filter, inherited limits"
run "${SCOPE[@]}" "${CMD[@]}" python3 -I /g1/probe.py rlimits 2>>"$ERR" | filt | pre inherit
echo "inherit_exit_status=${PIPESTATUS[0]}"

echo; echo "## scope + pins + bwrap hardened + trimmed filter"
run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py rlimits 2>>"$ERR" | filt | pre pinned
echo "pinned_exit_status=${PIPESTATUS[0]}"

echo; echo "## workloads: scope + pins + trimmed filter"
rm -rf "$WORK/workspace/repo" "$WORK/workspace/npmpkg"; t0=$SECONDS
run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" sh /g1/workloads.sh pinned 2>>"$ERR" | filt
echo "pinned_work_exit_status=${PIPESTATUS[0]} pinned_work_wall_seconds=$((SECONDS - t0))"

echo; echo "## sqlite workload: bwrap hardened, no filter (baseline)"
BPF=""; bwrap_cmd
run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/db_workload.py /workspace/g1.sqlite 2>>"$ERR" | filt | pre nofilter
echo "nofilter_db_exit_status=${PIPESTATUS[0]}"

echo; echo "## sqlite workload: scope + pins + trimmed filter"
BPF="$TRIM_BPF"; bwrap_cmd --seccomp 9
run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/db_workload.py /workspace/g1.sqlite 2>>"$ERR" | filt | pre trim
echo "trim_db_exit_status=${PIPESTATUS[0]}"

echo; echo "stderr_bytes=$(wc -c < "$ERR")"
