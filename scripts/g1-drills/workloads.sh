#!/bin/sh
# G1 real-workload drill, run inside a sandbox. Expects:
#   /opt/node  Node.js install (read-only), /opt/go  Go install (read-only),
#   /g1        drill scripts + repo.bundle (read-only), /workspace writable.
# Prints key=value lines only. No network beyond loopback; Go and npm run offline.
# Usage: sh /g1/workloads.sh PREFIX
P="$1"
export PATH=/opt/node/bin:/opt/go/bin:/usr/bin
export HOME=/workspace
export GOCACHE=/tmp/gocache GOPATH=/tmp/gopath GOMODCACHE=/tmp/gopath/pkg/mod
export GOFLAGS=-mod=mod GOPROXY=off GOTOOLCHAIN=local GOTELEMETRY=off CGO_ENABLED=0
export npm_config_cache=/tmp/npmcache npm_config_offline=true \
  npm_config_update_notifier=false npm_config_fund=false npm_config_audit=false
r() { name="$1"; shift
  if "$@" >/dev/null 2>&1; then echo "${P}_$name=ok"; else echo "${P}_$name=fail:$?"; fi; }

cd /workspace || exit 1
rm -rf repo npmpkg; : >/tmp/gotest.out

node /g1/node_workload.js "${P}_node"
UV_USE_IO_URING=1 node /g1/node_workload.js "${P}_node_iou1" | grep -E 'io_uring|fail'

mkdir npmpkg
r npm_version npm --version
r npm_init sh -c 'cd npmpkg && npm init -y'
r npm_pack sh -c 'cd npmpkg && echo "module.exports=1" > index.js && npm pack'
r npm_run_script sh -c 'cd npmpkg && npm pkg set scripts.t="node -e 0" && npm run -s t'

r git_clone_bundle git clone -q /g1/repo.bundle repo
r git_fsck git -C repo fsck --no-progress
r git_log git -C repo log --oneline -n 50
r git_grep git -C repo grep -q -e package -- '*.go'
r rg_search sh -c 'rg -q -e "func " repo'

r go_version go version
r go_vet sh -c 'cd repo && go vet ./...'
r go_build sh -c 'cd repo && go build ./...'
if (cd repo && go test -count=1 ./... >/tmp/gotest.out 2>&1); then echo "${P}_go_test=ok"; else echo "${P}_go_test=fail:$?"; fi
echo "${P}_go_test_pkgs_ok=$(grep -c '^ok' /tmp/gotest.out)"
echo "${P}_go_test_pkgs_fail=$(grep -c '^FAIL' /tmp/gotest.out)"
# Name the failing packages (module-relative, no host paths) and send the
# failure details to stderr, which the runners keep in a local raw log.
echo "${P}_go_test_failed_pkgs=$(sed -n 's/^FAIL[[:space:]]\{1,\}\([^[:space:]]\{1,\}\).*/\1/p' /tmp/gotest.out | tr '\n' ' ' | sed 's/ $//')"
grep -E '^(--- FAIL|FAIL|panic:)|_test\.go:[0-9]+:' /tmp/gotest.out >&2
r go_test_race_off_parallel sh -c 'cd repo && go test -count=1 -p 4 -cpu 1,4 ./...'
