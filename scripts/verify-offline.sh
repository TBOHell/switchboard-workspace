#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if ! command -v unshare >/dev/null 2>&1; then
  echo "Cannot prove offline operation: unshare is unavailable." >&2
  exit 77
fi
if ! unshare --net true >/dev/null 2>&1; then
  echo "Cannot prove offline operation: this host cannot create a network namespace." >&2
  exit 77
fi
exec unshare --net env GOPROXY=off GOSUMDB=off bash "$ROOT/scripts/verify.sh"
