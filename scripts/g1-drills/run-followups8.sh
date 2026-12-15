#!/usr/bin/env bash
# G1 eighth follow-up drill: the installed Krita Flatpak against the
# ADR-0028 launcher duties. Flatpak runs its own bwrap, so this measures what
# `flatpak run` options give us and whether the launcher's outer layer
# (systemd user scope + RLIMIT pins + closed fds + minimal env) still holds
# when it wraps `flatpak run` rather than our own bwrap command.
#   1. launcher probe under default, tightened, and tightened + launcher
#      outer layer (sysrq mask, fds, env, sockets, seccomp, io_uring, userns);
#   2. syscall reachability under Flatpak's own seccomp filter;
#   3. cgroup placement: does the sandboxed process stay in our scope, and
#      does the scope's MemoryMax still stop it;
#   4. parent death: kill -9 the `flatpak run` process, with and without
#      `flatpak run --die-with-parent`, look for orphans;
#   5. headless PNG->JPEG export under the tightened configuration;
#   6. mitigations: `--clear-env`, a stacked io_uring-deny filter
#      (seccomp_stack.py) wrapped around `flatpak run`, and capping the
#      Flatpak app scope with `systemctl --user set-property` after launch.
# /proc/sysrq-trigger is only stat'ed or opened and closed, never written.
# Prints key=value evidence only; raw stderr goes to a log outside the repo.
#
# Usage: scripts/g1-drills/run-followups8.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
APP=org.kde.krita
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup8-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup8-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
MEMLOCK_PIN=65536
TAG="g1f8-$RAND"
RUNTIME_SOCK_DIR="$XDG_RUNTIME_DIR/switchboard-g1-$RAND"
ABSTRACT="switchboard-g1-$RAND"

cp "$HERE/probe.py" "$WORK/g1/"
: >"$WORK/g1/leak-target"

python3 "$HERE/host_listeners.py" "$WORK/port" "/tmp/switchboard-g1-$RAND.sock" \
  "$RUNTIME_SOCK_DIR/other.sock" "$RUNTIME_SOCK_DIR/core.sock" "$ABSTRACT" 2>>"$ERR" &
LISTENER_PID=$!
for _ in $(seq 50); do [ -s "$WORK/port" ] && break; sleep 0.1; done
cleanup() {
  kill "$LISTENER_PID" 2>/dev/null
  pkill -9 -f "$TAG" 2>/dev/null
  systemctl --user reset-failed "$TAG-*" 2>/dev/null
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

LIMITS=(-p MemoryMax=2G -p MemorySwapMax=0 -p TasksMax=512 -p CPUQuota=200%)
scope() { SCOPE=(systemd-run --user --scope --quiet --unit="$TAG-$1" "${LIMITS[@]}"); }
PINS=(prlimit --rtprio=0:0 --nice=0:0 "--memlock=$MEMLOCK_PIN:$MEMLOCK_PIN" --)
# Minimal launcher environment: what `flatpak run` itself needs, nothing else.
MINENV=(env -i "PATH=/usr/bin" "HOME=$HOME" "XDG_RUNTIME_DIR=$XDG_RUNTIME_DIR")
FP_G1=(--filesystem="$WORK/g1:ro" --filesystem="$WORK/workspace")
FP_TIGHT=(--unshare=network --unshare=ipc --nofilesystem=host --nofilesystem=home
  --nofilesystem=xdg-run/pipewire-0 --nosocket=x11 --nosocket=fallback-x11
  --nosocket=wayland --nosocket=pulseaudio --nosocket=session-bus --nosocket=system-bus
  --nodevice=dri --nodevice=all --no-talk-name=org.freedesktop.Flatpak)
filt() { grep -E '^[a-z0-9_]+=' ; }
pre() { sed "s/^/$1_/"; }
leak() { "$@" 7<"$WORK/g1/leak-target" 8<>/dev/null; }
closed() { "$@" 7<&- 8<&-; }
PROBE=(--command=python3 "$APP" -I "$WORK/g1/probe.py")

echo "## tool versions"
echo "flatpak=$(flatpak --version | cut -d' ' -f2) app_version=$(flatpak info "$APP" 2>/dev/null | awk '/Version:/{print $2}') runtime=$(flatpak info "$APP" 2>/dev/null | awk '/Runtime:/{print $2}' | cut -d/ -f1,3) systemd=$(systemctl --version | head -1 | cut -d' ' -f2)"

lc() { # name wrapper... -- flatpak-args...
  local name="$1"; shift
  echo; echo "## launcher probe: $name"
  "$@" launcher "$WORK/g1/launcher.json" 2>>"$ERR" | filt | pre "$name"
  echo "${name}_exit_status=${PIPESTATUS[0]}"
}
lc fp_default leak flatpak run "${FP_G1[@]}" "${PROBE[@]}"
lc fp_tight leak flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}"
scope lc1
lc fp_tight_outer closed "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}"
scope lc2
lc fp_clearenv_outer closed "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" flatpak run --clear-env "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}"
scope lc3
lc fp_stacked_outer closed "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" python3 -I "$HERE/seccomp_stack.py" flatpak run --clear-env "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}"

echo; echo "## home visibility: canary next to the work dir (only its parents are bound)"
CANARY="$(dirname "$WORK")/canary-$RAND"; : >"$CANARY"
CHK='import os,sys; print("home_canary_visible=" + ("yes" if os.path.exists(sys.argv[1]) else "no")); print("home_entries_visible=%d" % len(os.listdir(sys.argv[2])))'
for v in fp_default fp_tight; do
  if [ $v = fp_tight ]; then X=("${FP_TIGHT[@]}"); else X=(); fi
  flatpak run "${X[@]}" "${FP_G1[@]}" --command=python3 "$APP" -I -c "$CHK" "$CANARY" "$HOME" 2>>"$ERR" | filt | pre "$v"
done
rm -f "$CANARY"

echo; echo "## syscall reachability under Flatpak's own seccomp (tightened)"
flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}" syscalls 2>>"$ERR" | filt | pre fp_tight
echo "fp_tight_syscalls_exit_status=${PIPESTATUS[0]}"
echo; echo "## syscall reachability with the stacked io_uring-deny filter"
python3 -I "$HERE/seccomp_stack.py" flatpak run --clear-env "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}" syscalls 2>>"$ERR" | filt | pre fp_stacked
echo "fp_stacked_syscalls_exit_status=${PIPESTATUS[0]}"

echo; echo "## cgroup placement: sandboxed process inside our scope?"
# Reports only whether the cgroup path names our scope or a Flatpak app scope.
cg_report() { # name pid
  local cg; cg="$(cat "/proc/$2/cgroup" 2>/dev/null)"
  echo "$1_cgroup_in_our_scope=$(grep -q "$TAG" <<<"$cg" && echo yes || echo no)"
  echo "$1_cgroup_in_flatpak_app_scope=$(grep -q 'app-flatpak-' <<<"$cg" && echo yes || echo no)"
}
find_py() { pgrep -f "probe.py hold [0-9.]+ $TAG" | while read -r p; do
  [ "$(cat /proc/$p/comm 2>/dev/null)" = python3 ] && echo "$p"; done | head -1; }
for variant in session_bus no_session_bus; do
  scope "cg-$variant"
  if [ "$variant" = session_bus ]; then ENVW=(env); else ENVW=("${MINENV[@]}"); fi
  closed "${SCOPE[@]}" "${PINS[@]}" "${ENVW[@]}" flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" \
    "${PROBE[@]}" hold 8 "$TAG" >/dev/null 2>>"$ERR" &
  OUTER=$!
  PY=""; for _ in $(seq 40); do PY="$(find_py)"; [ -n "$PY" ] && break; sleep 0.1; done
  if [ -n "$PY" ]; then cg_report "$variant" "$PY"; else echo "${variant}_sandbox_process=not-found"; fi
  wait "$OUTER"; echo "${variant}_exit_status=$?"
done

echo; echo "## scope MemoryMax=2G against a 2560 MiB allocation inside the Flatpak"
for variant in session_bus no_session_bus; do
  scope "mem-$variant"
  if [ "$variant" = session_bus ]; then ENVW=(env); else ENVW=("${MINENV[@]}"); fi
  closed "${SCOPE[@]}" "${PINS[@]}" "${ENVW[@]}" flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" \
    "${PROBE[@]}" mem 2560 2>>"$ERR" | grep -E '^mem_(allocated|result)' | tail -2 | pre "mem_$variant"
  echo "mem_${variant}_exit_status=${PIPESTATUS[0]}"
  echo "mem_${variant}_unit_result=$(systemctl --user show -p Result --value "$TAG-mem-$variant.scope" 2>/dev/null || echo none)"
  systemctl --user reset-failed "$TAG-mem-$variant.scope" 2>/dev/null
done
echo; echo "## mitigation: cap the Flatpak app scope after launch (probe waits 2 s first)"
scope mem-capped
closed "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" flatpak run "${FP_TIGHT[@]}" "${FP_G1[@]}" \
  --command=sh "$APP" -c 'sleep 2; exec python3 -I "$1" mem 2560' "$TAG" "$WORK/g1/probe.py" \
  >"$WORK/mem-capped.out" 2>>"$ERR" &
OUTER=$!
T0=$(date +%s%N); SH=""
for _ in $(seq 100); do
  SH="$(pgrep -f "sleep 2; exec python3" | while read -r p; do grep -q "$TAG" /proc/$p/cmdline 2>/dev/null && [ "$(cat /proc/$p/comm)" = sh ] && echo "$p"; done | head -1)"
  [ -n "$SH" ] && break; sleep 0.02
done
UNIT="$(sed -n 's#.*/\(app-flatpak-[^/]*\.scope\).*#\1#p' "/proc/$SH/cgroup" 2>/dev/null | head -1)"
if [ -n "$UNIT" ] && systemctl --user set-property --runtime "$UNIT" MemoryMax=2G MemorySwapMax=0 TasksMax=512 CPUQuota=200%; then
  echo "mem_capped_set_property=ok"
  echo "mem_capped_ms_from_launch_to_cap=$(( ($(date +%s%N) - T0) / 1000000 ))"
  echo "mem_capped_app_scope_memory_max=$(systemctl --user show -p MemoryMax --value "$UNIT")"
else
  echo "mem_capped_set_property=failed"
fi
wait "$OUTER"; echo "mem_capped_exit_status=$?"
echo "mem_capped_allocation_lines=$(grep -c '^mem_allocated' "$WORK/mem-capped.out")"
grep -E '^mem_(allocated|result)' "$WORK/mem-capped.out" | tail -2 | pre mem_capped
if [ -n "$UNIT" ]; then
  echo "mem_capped_app_scope_result=$(systemctl --user show -p Result --value "$UNIT" 2>/dev/null || echo none)"
  systemctl --user reset-failed "$UNIT" 2>/dev/null
fi

echo; echo "## parent death: kill -9 the outer launcher-side process"
for variant in plain die_with_parent; do
  scope "die-$variant"
  if [ "$variant" = die_with_parent ]; then DWP=(--die-with-parent); else DWP=(); fi
  # exec chain: subshell -> systemd-run -> prlimit -> env -> flatpak run -> outer bwrap,
  # so $! ends as the outer bwrap that `flatpak run` execs into.
  ( exec 7<&- 8<&-; exec "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" flatpak run "${DWP[@]}" \
      "${FP_TIGHT[@]}" "${FP_G1[@]}" "${PROBE[@]}" hold 30 "$TAG" >/dev/null 2>>"$ERR" ) &
  OUTER=$!
  PY=""; for _ in $(seq 60); do PY="$(find_py)"; [ -n "$PY" ] && break; sleep 0.1; done
  echo "die_${variant}_outer_comm=$(cat /proc/$OUTER/comm 2>/dev/null || echo gone)"
  echo "die_${variant}_sandbox_found=$([ -n "$PY" ] && echo yes || echo no)"
  kill -9 "$OUTER" 2>/dev/null; wait "$OUTER" 2>/dev/null; sleep 2
  echo "die_${variant}_sandbox_alive_after_kill=$([ -n "$PY" ] && kill -0 "$PY" 2>/dev/null && echo yes || echo no)"
  echo "die_${variant}_tagged_procs_after_kill=$(pgrep -fc "$TAG" || true)"
  pkill -9 -f "probe.py hold 30 $TAG" 2>/dev/null; sleep 0.5
done

echo; echo "## headless export: tightened + outer layer + --clear-env; offscreen vs X11 socket"
python3 - "$WORK/workspace/in.png" <<'EOF'
import struct, sys, zlib
w = h = 8
raw = b"".join(b"\0" + b"\xff\x00\x00" * w for _ in range(h))
def chunk(t, d): return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d) & 0xffffffff)
open(sys.argv[1], "wb").write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))
EOF
DISPENV=()
[ -n "${DISPLAY:-}" ] && DISPENV+=("DISPLAY=$DISPLAY")
[ -n "${XAUTHORITY:-}" ] && DISPENV+=("XAUTHORITY=$XAUTHORITY")
for variant in offscreen x11; do
  scope "export-$variant"
  rm -f "$WORK/workspace/out.jpg"
  if [ $variant = x11 ]; then X=(--socket=x11); E=("${DISPENV[@]}"); else X=(--env=QT_QPA_PLATFORM=offscreen); E=(); fi
  T0=$(date +%s%N)
  closed timeout 180 "${SCOPE[@]}" "${PINS[@]}" "${MINENV[@]}" "${E[@]}" flatpak run --clear-env "${FP_TIGHT[@]}" \
    "${X[@]}" --filesystem="$WORK/workspace" "$APP" \
    "$WORK/workspace/in.png" --export --export-filename "$WORK/workspace/out.jpg" >>"$ERR" 2>&1
  echo "export_${variant}_exit_status=$?"
  echo "export_${variant}_seconds=$(awk -v a="$T0" -v b="$(date +%s%N)" 'BEGIN{printf "%.1f", (b-a)/1e9}')"
  echo "export_${variant}_output_is_jpeg=$(head -c 3 "$WORK/workspace/out.jpg" 2>/dev/null | od -An -tx1 | tr -d ' ' | grep -q '^ffd8ff' && echo yes || echo no)"
done

echo; echo "## leftovers"
for _ in $(seq 10); do flatpak ps --columns=application 2>/dev/null | grep -qx "$APP" || break; sleep 1; done
echo "tagged_procs_left=$(pgrep -fc "$TAG" || true)"
echo "units_left=$(systemctl --user list-units --all --no-legend "$TAG-*" 2>/dev/null | wc -l)"
echo "flatpak_instances_left=$(flatpak ps --columns=application 2>/dev/null | grep -cx "$APP" || true)"
echo "failed_krita_app_scopes_left=$(systemctl --user list-units --all --no-legend --state=failed "app-flatpak-$APP-*" 2>/dev/null | wc -l)"
echo "stderr_log_lines=$(wc -l <"$ERR")"
