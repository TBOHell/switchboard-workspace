#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  printf 'Formatting follow-up required for:\n%s\n' "$unformatted" >&2
fi

go test -race ./...
go vet ./...

bin="$(mktemp)"
tmp="$(mktemp -d)"
cleanup() {
  if [[ -n "${server_pid:-}" ]]; then
    kill -TERM "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
  rm -f "$bin"
  rm -rf "$tmp"
}
trap cleanup EXIT

go build -o "$bin" ./cmd/sb
export SWITCHBOARD_HOME="$tmp/home"
"$bin" check
"$bin" serve >"$tmp/core.log" 2>&1 &
server_pid=$!
ready=0
for _ in $(seq 1 50); do
  if "$bin" status >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.1
done
if [[ "$ready" != 1 ]]; then
  cat "$tmp/core.log" >&2
  echo "Core did not become ready" >&2
  exit 1
fi
"$bin" status

# Simulate an unclean process exit. The OS releases flock but leaves the socket.
kill -KILL "$server_pid"
wait "$server_pid" 2>/dev/null || true
server_pid=""
if [[ ! -S "$SWITCHBOARD_HOME/runtime/core.sock" ]]; then
  echo "Expected a stale socket after forced termination" >&2
  exit 1
fi

# The next Core start must prove the socket is stale before removing it.
"$bin" serve >"$tmp/core-restart.log" 2>&1 &
server_pid=$!
ready=0
for _ in $(seq 1 50); do
  if "$bin" status >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.1
done
if [[ "$ready" != 1 ]]; then
  cat "$tmp/core-restart.log" >&2
  echo "Core did not recover from stale socket" >&2
  exit 1
fi
"$bin" status
kill -TERM "$server_pid"
wait "$server_pid"
server_pid=""
if [[ -e "$SWITCHBOARD_HOME/runtime/core.sock" ]]; then
  echo "Core socket was not cleaned up after shutdown" >&2
  exit 1
fi
printf 'M0 verification passed.\n'
