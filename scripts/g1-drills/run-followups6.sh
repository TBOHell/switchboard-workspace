#!/usr/bin/env bash
# G1 sixth follow-up drill: launcher-duty regression checks for ADR-0028.
# Runs the `launcher` probe under the full accepted configuration (scope +
# RLIMIT pins + bwrap hardened + trimmed allow list, fds closed), then once
# per negative control with exactly one duty removed, to show each check
# notices the missing duty. Host-side checks cover --die-with-parent and the
# scope's cgroup limits. Prints key=value evidence only; raw stderr goes to
# a log outside the repo. Host paths stay in the probe config, never in output.
#
# Usage: scripts/g1-drills/run-followups6.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup6-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup6-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
PODMAN_DEFAULT=/usr/share/containers/seccomp.json  # source data only; Podman is not run
MEMLOCK_PIN=65536
TAG="g1hold-$RAND"
RUNTIME_SOCK_DIR="$XDG_RUNTIME_DIR/switchboard-g1-$RAND"
ABSTRACT="switchboard-g1-$RAND"

cp "$HERE/probe.py" "$WORK/g1/"
TRIM_BPF="$WORK/g1/allow-trim.bpf"
: >"$WORK/g1/leak-target"

python3 "$HERE/host_listeners.py" "$WORK/port" "/tmp/switchboard-g1-$RAND.sock" \
  "$RUNTIME_SOCK_DIR/other.sock" "$RUNTIME_SOCK_DIR/core.sock" "$ABSTRACT" 2>>"$ERR" &
LISTENER_PID=$!
for _ in $(seq 50); do [ -s "$WORK/port" ] && break; sleep 0.1; done
cleanup() {
  kill "$LISTENER_PID" 2>/dev/null
  pkill -f "$TAG" 2>/dev/null
  rm -rf "$WORK" "$RUNTIME_SOCK_DIR" "/tmp/switchboard-g1-$RAND.sock"
}
trap cleanup EXIT

python3 - "$WORK/g1/launcher.json" <<PYEOF
import json, os, sys
rt = os.environ["XDG_RUNTIME_DIR"]
socks = {"drill_runtime": "$RUNTIME_SOCK_DIR/other.sock",
         "session_bus": os.path.join(rt, "bus"),
         "wayland": os.path.join(rt, "wayland-0"),
         "pipewire": os.path.join(rt, "pipewire-0")}
if os.environ.get("SSH_AUTH_SOCK"):
    socks["ssh_agent"] = os.environ["SSH_AUTH_SOCK"]
json.dump({"host_home": os.environ["HOME"], "runtime_dir": rt, "sockets": socks,
           "host_port": int(open("$WORK/port").read()), "abstract_socket": "$ABSTRACT",
           "external_ip": "1.1.1.1", "allowed_env": ["PATH", "HOME", "PWD", "LC_CTYPE"]},
          open(sys.argv[1], "w"))
PYEOF

SCOPE=(systemd-run --user --scope --quiet -p MemoryMax=2G -p MemorySwapMax=0 -p TasksMax=512 -p CPUQuota=200%)
PINS=(prlimit --rtprio=0:0 --nice=0:0 "--memlock=$MEMLOCK_PIN:$MEMLOCK_PIN" --)

# bwrap_cmd [omit=FLAG ...] [extra bwrap args...]
# Builds the accepted hardened command; omit=X drops one duty for a negative control.
bwrap_cmd() {
  local die=--die-with-parent sess=--new-session clr=--clearenv cap=(--cap-drop ALL)
  local uns=(--disable-userns --assert-userns-disabled) sysrq=(--ro-bind /dev/null /proc/sysrq-trigger)
  local net=() sec=(--seccomp 9) extra=()
  for a in "$@"; do
    case "$a" in
      omit=die) die= ;; omit=session) sess= ;; omit=clearenv) clr= ;;
      omit=capdrop) cap=() ;; omit=disable-userns) uns=() ;; omit=sysrq) sysrq=() ;;
      omit=seccomp) sec=() ;; share-net) net=(--share-net) ;;
      *) extra+=("$a") ;;
    esac
  done
  CMD=(bwrap --unshare-all "${net[@]}" $die $sess $clr "${cap[@]}"
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev "${sysrq[@]}" --tmpfs /tmp
    --unshare-user "${uns[@]}" "${sec[@]}" "${extra[@]}"
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
  USE_BPF=1; [ ${#sec[@]} -eq 0 ] && USE_BPF=0
}
filt() { grep -E '^[a-z0-9_]+=' ; }
pre() { sed "s/^/$1_/"; }
# launch LEAK(0|1) cmd... : the launcher closes inherited fds unless LEAK=1.
# fd 7 (a file in the drill dir) and fd 8 (/dev/null, read-write) model
# descriptors a launcher process might hold.
launch() {
  local leak="$1"; shift
  if [ "$USE_BPF" = 1 ]; then
    if [ "$leak" = 1 ]; then "$@" 9<"$TRIM_BPF" 7<"$WORK/g1/leak-target" 8<>/dev/null
    else "$@" 9<"$TRIM_BPF" 7<&- 8<&-; fi
  else
    if [ "$leak" = 1 ]; then "$@" 7<"$WORK/g1/leak-target" 8<>/dev/null
    else "$@" 7<&- 8<&-; fi
  fi
}
probe() { # name leak bwrap_cmd-args...
  local name="$1" leak="$2"; shift 2
  bwrap_cmd "$@"
  echo; echo "## $name"
  launch "$leak" "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py launcher /g1/launcher.json 2>>"$ERR" | filt | pre "$name"
  echo "${name}_exit_status=${PIPESTATUS[0]}"
}

echo "## tool versions"
echo "bwrap=$(bwrap --version | cut -d' ' -f2) systemd=$(systemctl --version | head -1 | cut -d' ' -f2) python=$(python3 -c 'import platform;print(platform.python_version())')"
echo; echo "## filter build"
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$TRIM_BPF" /dev/null --trim 2>>"$ERR" | sed 's/^/trim_/'

echo; echo "## host control (unsandboxed, launcher fds open)"
python3 -I "$HERE/probe.py" launcher "$WORK/g1/launcher.json" 7<"$WORK/g1/leak-target" 8<>/dev/null 2>>"$ERR" | filt | pre host

probe full 0
probe neg_fd_leak 1
probe neg_no_seccomp 0 omit=seccomp
probe neg_no_capdrop 0 omit=capdrop
probe neg_no_disable_userns 0 omit=disable-userns
probe neg_no_disable_userns_no_seccomp 0 omit=disable-userns omit=seccomp
probe neg_no_sysrq_mask 0 omit=sysrq
probe neg_no_new_session 0 omit=session
probe neg_no_clearenv 0 omit=clearenv
probe neg_home_bound 0 --ro-bind "$HOME" "$HOME"
probe neg_runtime_dir_bound 0 --ro-bind "$XDG_RUNTIME_DIR" "$XDG_RUNTIME_DIR"
probe neg_share_net 0 share-net
echo; echo "## neg_no_pins"
bwrap_cmd
launch 0 "${SCOPE[@]}" "${CMD[@]}" python3 -I /g1/probe.py launcher /g1/launcher.json 2>>"$ERR" | filt | grep '^lc_rl_' | pre neg_no_pins

# --die-with-parent: a parent shell starts the sandbox and is SIGKILLed.
# Count surviving processes whose command line carries the tag.
die_check() { # name bwrap_cmd-args...
  local name="$1"; shift
  bwrap_cmd "$@"
  local tag="$TAG-$name"
  # The subshell execs into the parent sh, so $! is the process bwrap's
  # parent-death signal is tied to.
  if [ "$USE_BPF" = 1 ]; then
    ( exec sh -c '"$@" & wait' sh "${CMD[@]}" python3 -I /g1/probe.py hold 300 "$tag" >/dev/null 2>>"$ERR" 9<"$TRIM_BPF" ) &
  else
    ( exec sh -c '"$@" & wait' sh "${CMD[@]}" python3 -I /g1/probe.py hold 300 "$tag" >/dev/null 2>>"$ERR" ) &
  fi
  local parent=$!
  for _ in $(seq 50); do pgrep -f "probe.py hold 300 $tag" >/dev/null && break; sleep 0.1; done
  echo "${name}_running_before=$(pgrep -fc "$tag")"
  kill -9 "$parent" 2>/dev/null; wait "$parent" 2>/dev/null
  sleep 1
  echo "${name}_survivors_after_parent_kill=$(pgrep -fc "$tag")"
  pkill -9 -f "$tag" 2>/dev/null
}
echo; echo "## lifecycle: --die-with-parent"
die_check die_full
die_check neg_no_die omit=die

# Scope limits as seen from the host: read the sandbox's cgroup limits.
cg_check() { # name use_scope(0|1)
  local name="$1" scoped="$2" tag="$TAG-cg-$1"
  bwrap_cmd
  if [ "$scoped" = 1 ]; then
    launch 0 "${SCOPE[@]}" "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py hold 30 "$tag" >/dev/null 2>>"$ERR" &
  else
    launch 0 "${PINS[@]}" "${CMD[@]}" python3 -I /g1/probe.py hold 30 "$tag" >/dev/null 2>>"$ERR" &
  fi
  local bg=$! pid=""
  for _ in $(seq 50); do pid="$(pgrep -f "probe.py hold 30 $tag" | tail -1)"; [ -n "$pid" ] && break; sleep 0.1; done
  local cg; cg="$(sed -n 's/^0:://p' "/proc/$pid/cgroup")"
  local d="/sys/fs/cgroup$cg"
  echo "${name}_in_transient_scope=$(case "$cg" in */run-*.scope) echo yes;; *) echo no;; esac)"
  for f in memory.max memory.swap.max pids.max cpu.max; do
    echo "${name}_${f//./_}=$(tr ' ' '/' 2>/dev/null < "$d/$f" || echo absent)"
  done
  pkill -9 -f "$tag" 2>/dev/null; wait "$bg" 2>/dev/null
}
echo; echo "## scope limits (read from the host)"
cg_check scope_full 1
cg_check neg_no_scope 0

echo; echo "stderr_bytes=$(wc -c < "$ERR")"
