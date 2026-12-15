#!/usr/bin/env bash
# G1 ninth follow-up drill (ADR-0029 evidence): an agent-operated headless
# Chromium under the unchanged ADR-0028 launcher, with no network, driven
# over --remote-debugging-pipe, saving a file into an outbox that becomes a
# sealed staging submission. See chromium-offline/main.go for the steps.
#
# The launcher refuses /var and hidden home folders as mount sources, so the
# installed Flatpak files are copied into a non-hidden drill folder first.
# The copy and the drill folder are removed at the end.
# Prints key=value evidence only (home path shown as "~").
#
# Usage: scripts/g1-drills/run-followups9.sh
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
APP=org.chromium.Chromium
RAND="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
ROOT="$HOME/switchboard-g1-drills/followup9-$RAND"
FILES="$(flatpak info --show-location "$APP" 2>/dev/null)/files"
cleanup() { rm -rf "$ROOT"; rmdir "$HOME/switchboard-g1-drills" 2>/dev/null || true; }
trap cleanup EXIT

echo "drill=g1-followup9-chromium-offline"
echo "date=$(date -u +%Y-%m-%d)"
echo "host=steamdeck"
echo "kernel=$(uname -r)"
echo "bwrap=$(bwrap --version 2>/dev/null)"
echo "systemd=$(systemctl --version | head -1)"
echo "app=$APP $(flatpak info "$APP" 2>/dev/null | awk -F': *' '/Version:/{print $2; exit}')"
echo "app_files_location=$(echo "$FILES" | sed "s#^$HOME#~#")"
echo "app_files_size=$(du -sh "$FILES" | cut -f1)"
echo "chrome_missing_libs_on_host_usr=$(ldd "$FILES/chromium/chrome" | grep -c 'not found')"
echo "chrome_max_glibc_needed=$(objdump -T "$FILES/chromium/chrome" 2>/dev/null | grep -o 'GLIBC_[0-9.]*' | sort -Vu | tail -1)"
echo "host_glibc=$(ldd --version | head -1 | awk '{print $NF}')"

mkdir -p "$ROOT"
t0=$(date +%s)
cp -a "$FILES" "$ROOT/app"
echo "app_copy_seconds=$(( $(date +%s) - t0 ))"

cd "$REPO" && go run ./scripts/g1-drills/chromium-offline \
  -root "$ROOT" -app "$ROOT/app" -flatpak-files "$FILES"
echo "drill_exit=$?"
