#!/usr/bin/env bash
# G1 second follow-up drills: io_uring reachability, an io_uring-denying
# variant of the deny-list filter, an allow-list filter derived from the
# host Podman default profile (BPF for bwrap, JSON for Podman), each with
# the syscall probe and the functional checks. Prints key=value evidence
# only. Raw stderr goes to a local log outside the repository.
#
# Usage: scripts/g1-drills/run-followups2.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup2-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup2-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$WORK/rootfs" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
cleanup() { podman unshare rm -rf "$WORK" 2>/dev/null || rm -rf "$WORK"; }
trap cleanup EXIT
PODMAN_DEFAULT=/usr/share/containers/seccomp.json

cp "$HERE/probe.py" "$WORK/g1/probe.py"
DENY_BPF="$WORK/g1/deny.bpf"; DENY_IOU_BPF="$WORK/g1/deny-iou.bpf"
ALLOW_BPF="$WORK/g1/allow.bpf"; ALLOW_JSON="$WORK/g1/allow.json"

for d in usr tmp proc dev sys etc workspace g1 run; do mkdir -p "$WORK/rootfs/$d"; done
ln -s usr/bin "$WORK/rootfs/bin"; ln -s usr/lib "$WORK/rootfs/lib"
ln -s usr/lib64 "$WORK/rootfs/lib64"; ln -s usr/bin "$WORK/rootfs/sbin"

bwrap_cmd() {
  CMD=(bwrap --unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev "$@" --tmpfs /tmp
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
podman_cmd() {
  CMD=(podman run --rm --userns=keep-id --cap-drop=all
    --security-opt no-new-privileges --read-only --tmpfs /tmp "$@"
    --mount type=bind,src=/usr,dst=/usr,ro=true
    --mount type=bind,src="$WORK/workspace",dst=/workspace
    --mount type=bind,src="$WORK/g1",dst=/g1,ro=true
    -w /workspace -e PATH=/usr/bin -e HOME=/workspace --rootfs "$WORK/rootfs")
}
HARD=(--unshare-user --disable-userns --assert-userns-disabled)
BMASK=(--ro-bind /dev/null /proc/sysrq-trigger)
PMASK=(--mount type=bind,src=/dev/null,dst=/proc/sysrq-trigger,ro=true)
filt() { grep -E '^[a-z0-9_]+=' ; }
# $BPF, when set, is fed to bwrap on fd 9.
run() { if [ -n "${BPF:-}" ]; then "$@" 9<"$BPF"; else "$@"; fi; }
probe() { run "$@" python3 /g1/probe.py syscalls 2>>"$ERR" | filt; echo "exit_status=${PIPESTATUS[0]}"; }
functional() {
  local p="$1"; shift
  fn() { rm -rf "$WORK/workspace/r" "$WORK/workspace/t.tgz" 2>/dev/null
    run "$@" sh -c "$CHECK" >/dev/null 2>>"$ERR"; echo "${p}_$NAME=$([ $? -eq 0 ] && echo ok || echo fail)"; }
  CHECK='git init -q r && cd r && echo x >f && git add f && git -c user.name=t -c user.email=t@t commit -qm t' NAME=fn_git_commit fn "$@"
  CHECK='python3 -c "import multiprocessing as m; p=m.Pool(2); assert p.map(abs,[-1,-2])==[1,2]"' NAME=fn_python_multiprocessing fn "$@"
  CHECK='printf "a\nb\n" | sort | uniq | wc -l' NAME=fn_shell_pipeline fn "$@"
  CHECK='mkdir -p r && echo x > r/f && tar czf t.tgz r && tar tzf t.tgz' NAME=fn_tar_gzip fn "$@"
  CHECK='timeout 1 sleep 5; [ $? -eq 124 ]' NAME=fn_timeout_signal fn "$@"
  CHECK='python3 -c "import asyncio; asyncio.run(asyncio.sleep(0))"' NAME=fn_python_asyncio fn "$@"
  CHECK='python3 -c "import socket; a,b=socket.socketpair(); a.send(b\"x\"); assert b.recv(1)==b\"x\""' NAME=fn_socketpair fn "$@"
}
pick() { grep -E '^(sc_seccomp_mode|sc_io_uring|sc_unshare|sc_clone|sc_keyctl|sc_add_key|sc_ptrace|sc_process_vm|sc_bpf|sc_perf|sc_userfaultfd|sc_name_to|sc_mount|sc_personality|sc_x32|sc_subprocess|sc_thread|sc_proc_sysrq|exit_status)'; }

echo "## filter builds"
python3 "$HERE/seccomp_filter.py" "$DENY_BPF" 2>>"$ERR" | sed 's/^/deny_/'
python3 "$HERE/seccomp_filter.py" "$DENY_IOU_BPF" --deny-io-uring 2>>"$ERR" | sed 's/^/deny_iou_/'
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$ALLOW_BPF" "$ALLOW_JSON" 2>>"$ERR"
echo "allowlist_json_rules=$(python3 -c 'import json,sys; print(len(json.load(open(sys.argv[1]))["syscalls"]))' "$ALLOW_JSON")"

echo; echo "## control (no sandbox)"
(cd "$WORK/workspace" && python3 "$WORK/g1/probe.py" syscalls 2>>"$ERR" | filt | pick)

echo; echo "## bwrap hardened + deny-list filter (previous drill's filter)"
BPF="$DENY_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; probe "${CMD[@]}" | pick

echo; echo "## bwrap hardened + deny-list filter + io_uring deny"
BPF="$DENY_IOU_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; probe "${CMD[@]}" | pick
functional bwrap_deny_iou "${CMD[@]}"

echo; echo "## bwrap hardened + allow-list filter"
BPF="$ALLOW_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; probe "${CMD[@]}" | pick
functional bwrap_allow "${CMD[@]}"

echo; echo "## podman default seccomp profile"
BPF=""; podman_cmd "${PMASK[@]}"; probe "${CMD[@]}" | pick
functional podman_default "${CMD[@]}"

echo; echo "## podman custom allow-list profile"
podman_cmd "${PMASK[@]}" --security-opt seccomp="$ALLOW_JSON"; probe "${CMD[@]}" | pick
functional podman_allow "${CMD[@]}"
