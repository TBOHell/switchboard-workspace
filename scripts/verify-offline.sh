#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if ! command -v unshare >/dev/null 2>&1; then
  echo "Cannot prove offline operation: unshare is unavailable." >&2
  exit 77
fi
if ! unshare --user --map-root-user --net true >/dev/null 2>&1; then
  echo "Cannot prove offline operation: this host cannot create an unprivileged network namespace." >&2
  exit 77
fi
exec unshare --user --map-root-user --net bash -c '
  set -euo pipefail
  cache="$(mktemp -d)"
  trap '\''rm -rf "$cache"'\'' EXIT
  export GOCACHE="$cache"
  export GOPROXY=off GOSUMDB=off
  bash "$1"
' bash "$ROOT/scripts/verify.sh"
