#!/usr/bin/env bash
# G1 seventh follow-up drill under the accepted ADR-0028 configuration
# (scope + RLIMIT pins + bwrap hardened + trimmed allow list):
#   1. agent CLI startup: the already-installed `claude` binary, bound
#      read-only, empty HOME, no credentials, loopback-only network;
#   2. scope limit enforcement: memory OOM, task limit, CPU quota and a
#      wall-time limit, each with a no-limit negative control;
#   3. a long-running session: workloads repeated in one sandbox for
#      LONG_SECONDS while the host samples the scope's cgroup.
# Prints key=value evidence only. Raw output (including agent CLI text) goes
# to a log outside the repo; agent output is classified, never copied.
#
# Usage: LONG_SECONDS=1200 scripts/g1-drills/run-followups7.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
NODE_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v node)")")")"
GO_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v go)")")")"
AGENT_BIN="$(readlink -f "$(command -v claude)")"
LONG_SECONDS="${LONG_SECONDS:-1200}"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup7-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup7-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
TAG="g1f7-$RAND"
cleanup() { pkill -9 -f "$TAG" 2>/dev/null; systemctl --user reset-failed "$TAG-*" 2>/dev/null; rm -rf "$WORK"; }
trap cleanup EXIT
PODMAN_DEFAULT=/usr/share/containers/seccomp.json  # source data only; Podman is not run
MEMLOCK_PIN=65536

cp "$HERE/node_workload.js" "$HERE/workloads.sh" "$HERE/probe.py" "$HERE/db_workload.py" "$HERE/longrun.sh" "$WORK/g1/"
git -C "$REPO" bundle create "$WORK/g1/repo.bundle" HEAD 2>>"$ERR"
TRIM_BPF="$WORK/g1/allow-trim.bpf"

LIMITS=(-p MemoryMax=2G -p MemorySwapMax=0 -p TasksMax=512 -p CPUQuota=200%)
scope() { SCOPE=(systemd-run --user --scope --quiet --unit="$TAG-$1" "${LIMITS[@]}" "${@:2}"); }
PINS=(prlimit --rtprio=0:0 --nice=0:0 "--memlock=$MEMLOCK_PIN:$MEMLOCK_PIN" --)
bwrap_cmd() {
  CMD=(bwrap --unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev --ro-bind /dev/null /proc/sysrq-trigger --tmpfs /tmp
    --unshare-user --disable-userns --assert-userns-disabled "$@"
    --ro-bind "$NODE_DIR" /opt/node --ro-bind "$GO_DIR" /opt/go
    --ro-bind "$AGENT_BIN" /opt/agent/claude
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
filt() { grep -E '^[a-z0-9_]+=' ; }
pre() { sed "s/^/$1_/"; }
run() { if [ -n "${BPF:-}" ]; then "$@" 9<"$BPF"; else "$@"; fi; }

echo "## tool versions"
echo "bwrap=$(bwrap --version | cut -d' ' -f2) systemd=$(systemctl --version | head -1 | cut -d' ' -f2) python=$(python3 -c 'import platform;print(platform.python_version())') agent_cli=$("$AGENT_BIN" --version 2>/dev/null | grep -oE '^[0-9]+\.[0-9]+\.[0-9]+')"
echo; echo "## filter build"
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$TRIM_BPF" /dev/null --trim 2>>"$ERR" | sed 's/^/trim_/'

# ---------------------------------------------------------------- agent CLI
# classify FILE: reduce agent CLI output to a category; never copy the text.
classify() {
  if grep -qiE 'bad system call|seccomp|SIGSYS' "$1"; then echo sigsys
  elif head -1 "$1" | grep -qE '^Usage:'; then echo usage_text
  elif grep -qiE 'not logged in|/login|api key|authenticat|log ?in' "$1"; then echo auth_required
  elif grep -qiE 'ENOTFOUND|ENETUNREACH|ECONNREFUSED|EAI_AGAIN|network|connect|fetch failed|unable to' "$1"; then echo network_unavailable
  elif [ ! -s "$1" ]; then echo empty
  else echo other; fi
}
agent() { # name filter(0|1) timeout args...
  local name="$1" f="$2" to="$3"; shift 3
  local raw="$LOG_DIR/agent-$name.txt" t0=$SECONDS rc
  if [ "$f" = 1 ]; then BPF="$TRIM_BPF"; bwrap_cmd --seccomp 9 "${AGENT_ENV[@]}"
  else BPF=""; bwrap_cmd "${AGENT_ENV[@]}"; fi
  scope "agent-$name"
  run timeout -k 5 "$to" "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" /opt/agent/claude "$@" </dev/null >"$raw" 2>&1
  rc=$?
  echo "agent_${name}_exit_status=$rc"
  echo "agent_${name}_wall_seconds=$((SECONDS - t0))"
  echo "agent_${name}_output_bytes=$(wc -c <"$raw")"
  echo "agent_${name}_output_class=$(classify "$raw")"
  case "$1" in --version)
    echo "agent_${name}_version_ok=$(grep -qE '^[0-9]+\.[0-9]+\.[0-9]+' "$raw" && echo yes || echo no)";;
  esac
}
AGENT_ENV=(--setenv DISABLE_AUTOUPDATER 1 --setenv CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC 1
  --setenv TERM dumb --setenv TMPDIR /tmp)
echo; echo "## agent CLI startup (no credentials, loopback-only network)"
agent nofilter_version 0 60 --version
agent version 1 60 --version
agent help 1 60 --help
agent nofilter_print 0 90 -p "Reply with the word ok."
agent print 1 90 -p "Reply with the word ok."

# ------------------------------------------------------- limit enforcement
BPF="$TRIM_BPF"; bwrap_cmd --seccomp 9
enforce() { # name scope_extra_args(as one string or "none") probe args...
  local name="$1" extra="$2" raw="$LOG_DIR/enf-$1.txt" t0 rc; shift 2
  t0=$SECONDS
  if [ "$extra" = none ]; then
    run "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py "$@" >"$raw" 2>>"$ERR"
  else
    scope "enf-$name" $extra
    run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py "$@" >"$raw" 2>>"$ERR"
  fi
  rc=$?
  if [ "$extra" != none ]; then
    local u="$TAG-enf-$name.scope"
    echo "${name}_unit_load_state=$(systemctl --user show -P LoadState "$u" 2>/dev/null)"
    echo "${name}_unit_active_state=$(systemctl --user show -P ActiveState "$u" 2>/dev/null)"
    echo "${name}_unit_result=$(systemctl --user show -P Result "$u" 2>/dev/null)"
  fi
  grep -vE '^mem_progress_mib=' "$raw" | filt | pre "$name"
  grep -E '^mem_progress_mib=' "$raw" | tail -1 | sed "s/^/${name}_last_/"
  echo "${name}_exit_status=$rc"
  echo "${name}_wall_seconds=$((SECONDS - t0))"
}
echo; echo "## limit enforcement (scope limits: 2G memory, no swap, 512 tasks, 200% CPU)"
enforce mem_scoped "" mem 3072
enforce mem_unscoped none mem 2560
enforce spawn_scoped "" spawn 600
enforce spawn_unscoped none spawn 600
enforce cpu_scoped "" cpu 10 4
echo "cpu_scoped_workers=4"
enforce cpu_unscoped none cpu 10 4
echo "cpu_unscoped_workers=4"
enforce wall_scoped "-p RuntimeMaxSec=5" hold 30 "$TAG-wall"
enforce wall_no_runtime_limit "" hold 8 "$TAG-wall2"
echo "units_left_after_enforcement=$(systemctl --user list-units --all --no-legend "$TAG-*" 2>/dev/null | wc -l)"
systemctl --user reset-failed "$TAG-*" 2>/dev/null
echo "units_left_after_reset_failed=$(systemctl --user list-units --all --no-legend "$TAG-*" 2>/dev/null | wc -l)"

# ---------------------------------------------------------- long session
echo; echo "## long-running session (${LONG_SECONDS}s, one sandbox)"
rm -rf "$WORK/workspace/repo" "$WORK/workspace/npmpkg"
scope long
t0=$SECONDS
run "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" sh /g1/longrun.sh "$LONG_SECONDS" >"$LOG_DIR/long.txt" 2>>"$ERR" &
bg=$!
CG=""
for _ in $(seq 100); do
  CG="/sys/fs/cgroup$(systemctl --user show -P ControlGroup "$TAG-long.scope" 2>/dev/null)"
  [ -f "$CG/memory.current" ] && break; sleep 0.1
done
samples=0 mmin="" mmax=0 pmax=0 pfirst="" plast=0 mlast=0
while kill -0 "$bg" 2>/dev/null; do
  if [ -f "$CG/memory.current" ]; then
    m=$(cat "$CG/memory.current" 2>/dev/null) p=$(cat "$CG/pids.current" 2>/dev/null)
    if [ -n "$m" ] && [ -n "$p" ]; then
      samples=$((samples + 1)); mlast=$m; plast=$p
      [ -z "$mmin" ] || [ "$m" -lt "$mmin" ] && mmin=$m
      [ "$m" -gt "$mmax" ] && mmax=$m
      [ "$p" -gt "$pmax" ] && pmax=$p
      [ -z "$pfirst" ] && pfirst=$p
      ev="$(tr '\n' ' ' <"$CG/memory.events" 2>/dev/null)"
    fi
  fi
  sleep 15
done
wait "$bg"; rc=$?
filt <"$LOG_DIR/long.txt"
echo "long_exit_status=$rc long_wall_seconds=$((SECONDS - t0))"
echo "long_samples=$samples"
echo "long_memory_current_min_mib=$(( ${mmin:-0} / 1048576 )) long_memory_current_max_mib=$(( mmax / 1048576 )) long_memory_current_last_mib=$(( mlast / 1048576 ))"
echo "long_pids_first=${pfirst:-0} long_pids_max=$pmax long_pids_last=$plast"
echo "long_memory_events_last=$(echo "${ev:-}" | sed 's/ $//; s/ /,/g')"
sleep 1
echo "long_scope_left_after_exit=$(systemctl --user list-units --all --no-legend "$TAG-long.scope" 2>/dev/null | wc -l)"
echo "long_processes_left_after_exit=$(pgrep -fc "/g1/longrun.sh" || true)"

echo; echo "stderr_bytes=$(wc -c < "$ERR")"
