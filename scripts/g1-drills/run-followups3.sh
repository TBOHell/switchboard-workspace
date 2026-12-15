#!/usr/bin/env bash
# G1 third follow-up drill: real workloads (Node.js with libuv io_uring,
# npm offline, Go vet/build/test of this repository, git, ripgrep) under
# each seccomp filter in bwrap and Podman. Prints key=value evidence only.
# Node and Go are bound read-only at /opt/node and /opt/go so host paths
# stay out of the evidence. Raw stderr goes to a local log outside the repo.
#
# Usage: scripts/g1-drills/run-followups3.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(git -C "$HERE" rev-parse --show-toplevel)"
NODE_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v node)")")")"
GO_DIR="$(dirname "$(dirname "$(readlink -f "$(command -v go)")")")"
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
WORK="$HOME/.cache/switchboard-g1-drills/followup3-$RAND"
LOG_DIR="${G1_LOG_DIR:-$HOME/switchboard-evidence/g1-followup3-raw-$RAND}"
mkdir -p "$WORK/workspace" "$WORK/g1" "$WORK/rootfs" "$LOG_DIR"
ERR="$LOG_DIR/stderr.log"
cleanup() { podman unshare rm -rf "$WORK" 2>/dev/null || rm -rf "$WORK"; }
trap cleanup EXIT
PODMAN_DEFAULT=/usr/share/containers/seccomp.json

cp "$HERE/node_workload.js" "$HERE/workloads.sh" "$WORK/g1/"
git -C "$REPO" bundle create "$WORK/g1/repo.bundle" HEAD 2>>"$ERR"
DENY_BPF="$WORK/g1/deny.bpf"; DENY_IOU_BPF="$WORK/g1/deny-iou.bpf"
ALLOW_BPF="$WORK/g1/allow.bpf"; ALLOW_JSON="$WORK/g1/allow.json"

for d in usr tmp proc dev sys etc workspace g1 run opt/node opt/go; do mkdir -p "$WORK/rootfs/$d"; done
ln -s usr/bin "$WORK/rootfs/bin"; ln -s usr/lib "$WORK/rootfs/lib"
ln -s usr/lib64 "$WORK/rootfs/lib64"; ln -s usr/bin "$WORK/rootfs/sbin"

bwrap_cmd() {
  CMD=(bwrap --unshare-all --die-with-parent --new-session --clearenv --cap-drop ALL
    --setenv PATH /usr/bin --setenv HOME /workspace
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib
    --symlink usr/lib64 /lib64 --symlink usr/bin /sbin
    --proc /proc --dev /dev "$@" --tmpfs /tmp
    --ro-bind "$NODE_DIR" /opt/node --ro-bind "$GO_DIR" /opt/go
    --bind "$WORK/workspace" /workspace --ro-bind "$WORK/g1" /g1 --chdir /workspace)
}
podman_cmd() {
  CMD=(podman run --rm --userns=keep-id --cap-drop=all
    --security-opt no-new-privileges --read-only
    --tmpfs /tmp:rw,mode=1777,exec,nosuid,nodev "$@"
    --mount type=bind,src=/usr,dst=/usr,ro=true
    --mount type=bind,src="$NODE_DIR",dst=/opt/node,ro=true
    --mount type=bind,src="$GO_DIR",dst=/opt/go,ro=true
    --mount type=bind,src="$WORK/workspace",dst=/workspace
    --mount type=bind,src="$WORK/g1",dst=/g1,ro=true
    -w /workspace -e PATH=/usr/bin -e HOME=/workspace --rootfs "$WORK/rootfs")
}
HARD=(--unshare-user --disable-userns --assert-userns-disabled)
BMASK=(--ro-bind /dev/null /proc/sysrq-trigger)
PMASK=(--mount type=bind,src=/dev/null,dst=/proc/sysrq-trigger,ro=true)
filt() { grep -E '^[a-z0-9_]+=' ; }
run() { if [ -n "${BPF:-}" ]; then "$@" 9<"$BPF"; else "$@"; fi; }
work() { local p="$1"; shift
  podman unshare rm -rf "$WORK/workspace/repo" "$WORK/workspace/npmpkg" 2>/dev/null
  local t0=$SECONDS
  run "$@" sh /g1/workloads.sh "$p" 2>>"$ERR" | filt; echo "${p}_exit_status=${PIPESTATUS[0]}"
  echo "${p}_wall_seconds=$((SECONDS - t0))"; }

echo "## tool versions"
echo "node=$(node --version) npm=$(npm --version 2>/dev/null) go=$(go env GOVERSION) git=$(git --version | cut -d' ' -f3) rg=$(rg --version | head -1 | cut -d' ' -f2)"

echo; echo "## filter builds"
python3 "$HERE/seccomp_filter.py" "$DENY_BPF" 2>>"$ERR" | sed 's/^/deny_/'
python3 "$HERE/seccomp_filter.py" "$DENY_IOU_BPF" --deny-io-uring 2>>"$ERR" | sed 's/^/deny_iou_/'
python3 -I "$HERE/seccomp_allowlist.py" "$PODMAN_DEFAULT" "$ALLOW_BPF" "$ALLOW_JSON" 2>>"$ERR" >/dev/null
echo "allowlist_built=$([ -s "$ALLOW_BPF" ] && [ -s "$ALLOW_JSON" ] && echo yes || echo no)"

echo; echo "## bwrap hardened, no seccomp filter (baseline)"
BPF=""; bwrap_cmd "${HARD[@]}" "${BMASK[@]}"; work bwrap_nofilter "${CMD[@]}"

echo; echo "## bwrap hardened + deny-list filter (io_uring allowed)"
BPF="$DENY_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; work bwrap_deny "${CMD[@]}"

echo; echo "## bwrap hardened + deny-list filter + io_uring deny (EPERM)"
BPF="$DENY_IOU_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; work bwrap_deny_iou "${CMD[@]}"

echo; echo "## bwrap hardened + allow-list filter (io_uring ENOSYS)"
BPF="$ALLOW_BPF"; bwrap_cmd "${HARD[@]}" "${BMASK[@]}" --seccomp 9; work bwrap_allow "${CMD[@]}"

echo; echo "## podman default seccomp profile"
BPF=""; podman_cmd "${PMASK[@]}"; work podman_default "${CMD[@]}"

echo; echo "## podman custom allow-list profile"
podman_cmd "${PMASK[@]}" --security-opt seccomp="$ALLOW_JSON"; work podman_allow "${CMD[@]}"

echo; echo "## podman tmpfs defaults (harness finding)"
for opt in "/tmp" "/tmp:rw,mode=1777"; do
  CMD=(podman run --rm --userns=keep-id --cap-drop=all --read-only --tmpfs "$opt"
    --mount type=bind,src=/usr,dst=/usr,ro=true -e PATH=/usr/bin --rootfs "$WORK/rootfs")
  k="podman_tmpfs_$(echo "$opt" | tr -c 'a-z0-9\n' '_')"
  "${CMD[@]}" sh -c 'echo "mode=$(stat -c %a /tmp)"; touch /tmp/x 2>/dev/null && echo write=ok || echo write=denied;
    cp /usr/bin/true /tmp/t 2>/dev/null && { /tmp/t 2>/dev/null && echo exec=ok || echo exec=denied; } || echo exec=untested' \
    2>>"$ERR" | sed "s/^/${k}_/"
done
