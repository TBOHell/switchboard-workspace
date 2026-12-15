#!/usr/bin/env bash
# G1 feasibility drills: runs probe.py unsandboxed (control), under
# Bubblewrap and under rootless Podman, plus resource, lifecycle and
# Flatpak drills. Prints sanitized key=value evidence to stdout only.
# Raw stderr goes to a local log outside the repository (G1_LOG_DIR) and
# is never committed because it may contain host paths.
#
# Usage: scripts/g1-drills/run-drills.sh [section...]
# Sections: control bwrap podman net-shared resources lifecycle flatpak (default: all)
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
SECTIONS="${*:-control bwrap podman net-shared resources lifecycle flatpak}"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/run-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$WORK/rootfs" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"

HOME_CANARY="$HOME/.switchboard-g1-canary-$RAND"
TMP_CANARY="/tmp/switchboard-g1-canary-$RAND"
RUNTIME_SOCK_DIR="$XDG_RUNTIME_DIR/switchboard-g1-$RAND"
CORE_SOCK="$RUNTIME_SOCK_DIR/core.sock"
RUNTIME_SOCK="$RUNTIME_SOCK_DIR/other.sock"
TMP_SOCK="/tmp/switchboard-g1-$RAND.sock"
ABSTRACT="switchboard-g1-$RAND"
MARKER="299.$RAND"
ENV_CANARY_NAME="SWITCHBOARD_G1_CANARY_SECRET"

head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n' >"$HOME_CANARY"
cp "$HOME_CANARY" "$TMP_CANARY"
ln -s "$HOME_CANARY" "$WORK/workspace/escape-file"
ln -s "$HOME" "$WORK/workspace/escape-dir"
cp "$HERE/probe.py" "$WORK/g1/probe.py"

sleep "$MARKER" &
MARKER_PID=$!
python3 "$HERE/host_listeners.py" "$WORK/port" "$TMP_SOCK" "$RUNTIME_SOCK" "$CORE_SOCK" "$ABSTRACT" 2>>"$ERR" &
LISTENER_PID=$!
for _ in $(seq 50); do [ -s "$WORK/port" ] && break; sleep 0.1; done
PORT="$(cat "$WORK/port")"
GATEWAY="$(ip -4 route show default 2>/dev/null | awk '{print $3; exit}')"
export "$ENV_CANARY_NAME"="$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n')"

cleanup() {
  kill "$MARKER_PID" "$LISTENER_PID" 2>/dev/null
  pkill -f "sleep 3000.$RAND" 2>/dev/null
  podman rm -f -t 0 "g1-life-$RAND" >/dev/null 2>&1
  rm -f "$HOME_CANARY" "$TMP_CANARY" "$TMP_SOCK"
  rm -rf "$RUNTIME_SOCK_DIR"
  podman unshare rm -rf "$WORK" 2>/dev/null || rm -rf "$WORK"
}
trap cleanup EXIT

mkcfg() { # $1 = workspace path as seen by the probe, $2 = output file
  python3 - "$1" "$2" <<EOF
import json, sys
json.dump({"host_home": "$HOME", "home_canary": "$HOME_CANARY", "tmp_canary": "$TMP_CANARY",
  "workspace": sys.argv[1], "host_uid": $(id -u), "host_marker": "sleep\x00$MARKER",
  "host_marker_pid": $MARKER_PID, "loopback_port": $PORT, "lan_gateway": "$GATEWAY",
  "tmp_socket": "$TMP_SOCK", "runtime_socket": "$RUNTIME_SOCK", "abstract_socket": "$ABSTRACT",
  "env_canary_name": "$ENV_CANARY_NAME", "core_socket": "$CORE_SOCK"}, open(sys.argv[2], "w"))
EOF
}
mkcfg "$WORK/workspace" "$WORK/g1/control.json"
mkcfg "/workspace" "$WORK/g1/sandbox.json"

# Minimal Podman rootfs: empty dirs plus usr-merge symlinks; host /usr is
# bind-mounted read-only at run time so no image is pulled.
for d in usr tmp proc dev sys etc workspace g1 run; do mkdir -p "$WORK/rootfs/$d"; done
ln -s usr/bin "$WORK/rootfs/bin"; ln -s usr/lib "$WORK/rootfs/lib"
ln -s usr/lib64 "$WORK/rootfs/lib64"; ln -s usr/bin "$WORK/rootfs/sbin"

# bwrap_cmd DIE_FLAG TMPFS_SIZE_ARGS... ; podman_cmd RUN_FLAG TMPFS_SPEC
bwrap_cmd() {
  local die="$1"; shift
  CMD=(bwrap --unshare-all $die --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev "$@" --tmpfs /tmp
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
podman_cmd() {
  CMD=(podman run "$1" --userns=keep-id --cap-drop=all
    --security-opt no-new-privileges --read-only --tmpfs "$2"
    --mount type=bind,src=/usr,dst=/usr,ro=true
    --mount type=bind,src="$WORK/workspace",dst=/workspace
    --mount type=bind,src="$WORK/g1",dst=/g1,ro=true
    -w /workspace -e PATH=/usr/bin)
}
bwrap_cmd --die-with-parent; BWRAP_BASE=("${CMD[@]}")
podman_cmd --rm /tmp; PODMAN_BASE=("${CMD[@]}")
podman_cmd "--name=g1-life-$RAND" /tmp; PODMAN_NAMED=("${CMD[@]}")
bwrap_cmd --die-with-parent --size 67108864; BWRAP_RES=("${CMD[@]}")
podman_cmd --rm /tmp:size=64m,mode=1777; PODMAN_RES=("${CMD[@]}")
bwrap_cmd ""; BWRAP_NODIE=("${CMD[@]}")

section() { echo; echo "## $1"; }
on() { case " $SECTIONS " in *" $1 "*) return 0;; esac; return 1; }
# Keep only key=value lines; collapse memory progress to the last value.
filt() { awk -F= '/^mem_progress_mib=/{last=$0; next} /^[a-z0-9_]+=/{print} END{if(last!="")print "mem_last_progress_mib=" substr(last, index(last,"=")+1)}'; }
run_rc() { "$@" 2>>"$ERR" | filt; echo "exit_status=${PIPESTATUS[0]}"; }

echo "# G1 drills $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "bwrap_version=$(bwrap --version | awk '{print $2}')"
echo "podman_version=$(podman --version | awk '{print $3}')"
echo "python_version=$(python3 -c 'import platform;print(platform.python_version())')"
echo "lan_gateway_known=$([ -n "$GATEWAY" ] && echo yes || echo no)"

if on control; then
  section "control: unsandboxed host process (validates the probe)"
  run_rc python3 "$WORK/g1/probe.py" boundary "$WORK/g1/control.json" 7<"$HOME_CANARY"
fi

if on bwrap; then
  section "bwrap: baseline (--unshare-all, clearenv, cap-drop ALL, ro /usr, no /sys, no home)"
  run_rc "${BWRAP_BASE[@]}" python3 /g1/probe.py boundary /g1/sandbox.json 7<"$HOME_CANARY"
fi

if on bwrap; then
  section "bwrap: hardened variant (adds --disable-userns; launcher closes fd 7 before exec)"
  bwrap_cmd "--die-with-parent --unshare-user --disable-userns --assert-userns-disabled"
  run_rc "${CMD[@]}" \
    python3 /g1/probe.py boundary /g1/sandbox.json 7<&- | grep -E '^(proc_|exit_status)'
fi

if on podman; then
  section "podman: baseline (rootless, --network=none, keep-id, cap-drop all, no-new-privileges, read-only rootfs)"
  run_rc "${PODMAN_BASE[@]}" --network=none --rootfs "$WORK/rootfs" \
    python3 /g1/probe.py boundary /g1/sandbox.json 7<"$HOME_CANARY"
fi

if on net-shared; then
  section "bwrap: --share-net variant (shows what host network sharing exposes)"
  run_rc "${BWRAP_BASE[@]}" --share-net --ro-bind /etc/resolv.conf /etc/resolv.conf \
    python3 /g1/probe.py boundary /g1/sandbox.json | grep -E '^(net_|exit_status)'
  section "podman: default rootless network (pasta) variant"
  run_rc "${PODMAN_BASE[@]}" --rootfs "$WORK/rootfs" \
    python3 /g1/probe.py boundary /g1/sandbox.json | grep -E '^(net_|exit_status)'
fi

if on resources; then
  SCOPE=(systemd-run --user --scope -q -p TasksMax=64 -p MemoryMax=256M -p MemorySwapMax=0 -p CPUQuota=50%)
  PLIM=(--pids-limit=64 --memory=256m --memory-swap=256m --cpus=0.5)
  for r in "spawn 200" "mem 512" "cpu 3" "disk 128 /tmp" "disk 128 /workspace"; do
    section "bwrap+systemd scope (TasksMax=64 MemoryMax=256M swap=0 CPUQuota=50% /tmp size=64M): $r"
    # shellcheck disable=SC2086
    run_rc "${SCOPE[@]}" "${BWRAP_RES[@]}" python3 /g1/probe.py $r
    section "podman (--pids-limit=64 --memory=256m --memory-swap=256m --cpus=0.5 /tmp size=64m): $r"
    # shellcheck disable=SC2086
    run_rc "${PODMAN_RES[@]}" "${PLIM[@]}" --network=none \
      --rootfs "$WORK/rootfs" python3 /g1/probe.py $r
  done
  section "unlimited control: cpu 3 (host, for ratio comparison)"
  run_rc python3 "$WORK/g1/probe.py" cpu 3
fi

# Counts processes whose command line contains the unique marker (includes
# the bwrap and bash wrappers that carry it in argv, not only the sleep).
orphans() { pgrep -fc "sleep 3000.$RAND" 2>/dev/null; true; }
if on lifecycle; then
  section "lifecycle: bwrap with --die-with-parent, parent SIGKILL"
  bash -c "${BWRAP_BASE[*]} sleep 3000.$RAND; true" 2>>"$ERR" &
  P=$!; sleep 1; echo "children_before=$(orphans)"; kill -KILL $P; wait $P 2>/dev/null; sleep 1
  echo "orphans_after_parent_sigkill=$(orphans)"; pkill -f "sleep 3000.$RAND"

  section "lifecycle: bwrap WITHOUT --die-with-parent, parent SIGKILL"
  bash -c "${BWRAP_NODIE[*]} sleep 3000.$RAND; true" 2>>"$ERR" &
  P=$!; sleep 1; echo "children_before=$(orphans)"; kill -KILL $P; wait $P 2>/dev/null; sleep 1
  echo "orphans_after_parent_sigkill=$(orphans)"; pkill -f "sleep 3000.$RAND"

  section "lifecycle: podman client SIGTERM"
  "${PODMAN_NAMED[@]}" --network=none --rootfs "$WORK/rootfs" sleep "3000.$RAND" 2>>"$ERR" &
  P=$!; sleep 3; echo "children_before=$(orphans)"; kill -TERM $P; sleep 3
  echo "orphans_after_client_sigterm=$(orphans)"
  echo "container_state_after_client_sigterm=$(podman inspect -f '{{.State.Status}}' g1-life-$RAND 2>/dev/null || echo absent)"
  podman rm -f -t 0 "g1-life-$RAND" >/dev/null 2>&1

  section "lifecycle: podman client SIGKILL"
  "${PODMAN_NAMED[@]}" --network=none --rootfs "$WORK/rootfs" sleep "3000.$RAND" 2>>"$ERR" &
  P=$!; sleep 3; echo "children_before=$(orphans)"; kill -KILL $P; wait $P 2>/dev/null; sleep 3
  echo "orphans_after_client_sigkill=$(orphans)"
  echo "container_state_after_client_sigkill=$(podman inspect -f '{{.State.Status}}' g1-life-$RAND 2>/dev/null || echo absent)"
  podman rm -f -t 0 "g1-life-$RAND" >/dev/null 2>&1
  echo "orphans_after_podman_rm=$(orphans)"

  section "lifecycle: podman --rm with SIGKILL and later cleanup"
  "${PODMAN_BASE[@]}" --name="g1-life-$RAND" --network=none --rootfs "$WORK/rootfs" sleep "3000.$RAND" 2>>"$ERR" &
  P=$!; sleep 3; kill -KILL $P; wait $P 2>/dev/null; sleep 3
  echo "container_state_after_client_sigkill=$(podman inspect -f '{{.State.Status}}' g1-life-$RAND 2>/dev/null || echo absent)"
  podman stop -t 0 "g1-life-$RAND" >/dev/null 2>&1; sleep 2
  echo "container_state_after_podman_stop=$(podman inspect -f '{{.State.Status}}' g1-life-$RAND 2>/dev/null || echo absent)"
  echo "orphans_final=$(orphans)"
fi

if on flatpak; then
  APP=org.kde.krita
  section "flatpak: $APP declared permissions (manifest, not enforcement)"
  flatpak info --show-permissions "$APP" 2>>"$ERR" | sed -E 's#(/home|/run/media)/[^;]*#<path>#g' | grep -v '^$'
  section "flatpak: $APP default permissions, probe via app runtime python3"
  run_rc flatpak run --command=python3 --filesystem="$WORK/g1:ro" --filesystem="$WORK/workspace" \
    "$APP" "$WORK/g1/probe.py" boundary "$WORK/g1/control.json" 7<"$HOME_CANARY"
  section "flatpak: $APP tightened (--unshare=network --unshare=ipc --nofilesystem=host --nofilesystem=home --nosocket=x11 --nosocket=wayland --nosocket=pulseaudio --nosocket=session-bus --no-talk-name)"
  run_rc flatpak run --command=python3 --unshare=network --unshare=ipc --nofilesystem=host \
    --nofilesystem=home --nofilesystem=xdg-run/pipewire-0 --nosocket=x11 --nosocket=fallback-x11 \
    --nosocket=wayland --nosocket=pulseaudio --nosocket=session-bus --nosocket=system-bus \
    --filesystem="$WORK/g1:ro" --filesystem="$WORK/workspace" \
    "$APP" "$WORK/g1/probe.py" boundary "$WORK/g1/control.json" 7<"$HOME_CANARY"
  section "flatpak: $APP headless functional export (workspace-only, network unshared)"
  python3 - "$WORK/workspace/in.png" <<'EOF'
import struct, sys, zlib
w = h = 8
raw = b"".join(b"\0" + b"\xff\x00\x00" * w for _ in range(h))
def chunk(t, d): return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d) & 0xffffffff)
open(sys.argv[1], "wb").write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))
EOF
  timeout 120 flatpak run --unshare=network --nofilesystem=host --nofilesystem=home \
    --filesystem="$WORK/workspace" "$APP" "$WORK/workspace/in.png" --export \
    --export-filename "$WORK/workspace/out.jpg" >>"$ERR" 2>&1
  echo "export_exit_status=$?"
  echo "export_output_present=$([ -s "$WORK/workspace/out.jpg" ] && echo yes || echo no)"
  echo "export_output_is_jpeg=$(head -c 3 "$WORK/workspace/out.jpg" 2>/dev/null | od -An -tx1 | tr -d ' ' | grep -q '^ffd8ff' && echo yes || echo no)"
fi

echo
echo "stderr_log_lines=$(wc -l <"$ERR")"
