#!/usr/bin/env bash
# Separate KWin, Xwayland and D-Bus session. Never send input to the host display.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
kit=$(realpath -e -- "${1:?Supply a packaged Concept Lab directory}")
suffix=${2:-md}
[[ "$suffix" == md || "$suffix" == txt ]]
temp=$(mktemp -d /var/tmp/sb-virtual-XXXXXXXX)
mkdir -m 700 "$temp/runtime"
touch "$temp/isolated"
cat >"$temp/test-kate" <<'SESSION'
#!/bin/bash
set -eu
exec >"$HOME/result" 2>&1
: "${DISPLAY:?Missing isolated Xwayland display}"
unset WAYLAND_DISPLAY
export XDG_SESSION_TYPE=x11
exec /usr/bin/python3 -I "$TEST_ROOT/tests/verify_kate.py" "$TEST_KIT" "$TEST_SUFFIX"
SESSION
chmod 700 "$temp/test-kate"
echo "Disposable Kate session $temp"
env -i PATH=/usr/bin:/bin LANG=C.UTF-8 HOME="$temp" USER="$(id -un)" XDG_RUNTIME_DIR="$temp/runtime" LIBGL_ALWAYS_SOFTWARE=1 KWIN_COMPOSE=Q TEST_SUFFIX="$suffix" TEST_KIT="$kit" TEST_ROOT="$root" timeout 65s dbus-run-session -- kwin_wayland --virtual --no-lockscreen --no-global-shortcuts --xwayland --exit-with-session "$temp/test-kate" >"$temp/kwin.log" 2>&1 || { cat "$temp/result" || tail "$temp/kwin.log"; exit 1; }
cat "$temp/result"
grep -q '^PASS Kate save' "$temp/result"
