#!/usr/bin/env bash
# G1 follow-up drills: syscall-surface probe under each profile, with and
# without a compiled seccomp filter, plus /proc/sysrq-trigger masking and a
# Podman nested-userns restriction attempt. Prints key=value evidence only.
# Raw stderr goes to a local log outside the repository.
#
# Usage: scripts/g1-drills/run-followups.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$WORK/rootfs" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
cleanup() { podman unshare rm -rf "$WORK" 2>/dev/null || rm -rf "$WORK"; }
trap cleanup EXIT

cp "$HERE/probe.py" "$WORK/g1/probe.py"
FILTER="$WORK/g1/seccomp.bpf"
python3 "$HERE/seccomp_filter.py" "$FILTER" >/dev/null 2>>"$ERR"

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
    -w /workspace -e PATH=/usr/bin --rootfs "$WORK/rootfs")
}
HARD=(--unshare-user --disable-userns --assert-userns-disabled)
MASK=(--ro-bind /dev/null /proc/sysrq-trigger)
filt() { grep -E '^[a-z0-9_]+=' ; }
probe() { "$@" python3 /g1/probe.py syscalls 2>>"$ERR" | filt; echo "exit_status=${PIPESTATUS[0]}"; }

echo "## filter"
python3 "$HERE/seccomp_filter.py" "$WORK/check.bpf" 2>>"$ERR" | filt

echo; echo "## control (no sandbox)"
(cd "$WORK/workspace" && python3 "$WORK/g1/probe.py" syscalls 2>>"$ERR" | filt)

echo; echo "## bwrap baseline (no filter)"
bwrap_cmd; probe "${CMD[@]}"

echo; echo "## bwrap hardened (no filter)"
bwrap_cmd "${HARD[@]}"; probe "${CMD[@]}"

echo; echo "## bwrap hardened + seccomp filter + sysrq mask"
bwrap_cmd "${HARD[@]}" "${MASK[@]}" --seccomp 9; probe "${CMD[@]}" 9<"$FILTER"

echo; echo "## bwrap hardened + seccomp filter + sysrq mask in systemd scope"
bwrap_cmd "${HARD[@]}" "${MASK[@]}" --seccomp 9
probe systemd-run --user --scope --quiet -p MemoryMax=512M -p TasksMax=64 "${CMD[@]}" 9<"$FILTER"

echo; echo "## podman baseline (default seccomp profile)"
podman_cmd; probe "${CMD[@]}"

echo; echo "## podman + sysctl user.max_user_namespaces=0"
podman_cmd --sysctl user.max_user_namespaces=0; probe "${CMD[@]}"
if tail -n 3 "$ERR" | grep -q "user.max_user_namespaces' is not allowed"; then
  echo "podman_sysctl_userns=rejected-by-podman"
fi

echo; echo "## podman + sysrq mask"
podman_cmd --mount type=bind,src=/dev/null,dst=/proc/sysrq-trigger,ro=true; probe "${CMD[@]}"

echo; echo "## functional check under bwrap hardened + filter (common tooling still works)"
bwrap_cmd "${HARD[@]}" "${MASK[@]}" --seccomp 9
fn() { "${CMD[@]}" sh -c "$1" >/dev/null 2>>"$ERR" 9<"$FILTER"; echo "$2=$([ $? -eq 0 ] && echo ok || echo fail)"; }
fn 'git init -q r && cd r && echo x >f && git add f && git -c user.name=t -c user.email=t@t commit -qm t' fn_git_commit
fn 'python3 -c "import multiprocessing as m; p=m.Pool(2); assert p.map(abs,[-1,-2])==[1,2]"' fn_python_multiprocessing
fn 'printf "a\nb\n" | sort | uniq | wc -l' fn_shell_pipeline
fn 'tar czf t.tgz r && tar tzf t.tgz' fn_tar_gzip
fn 'timeout 1 sleep 5; [ $? -eq 124 ]' fn_timeout_signal
