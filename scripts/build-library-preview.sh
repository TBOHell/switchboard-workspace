#!/usr/bin/env bash
# Build a separate bundled-document trial without changing production dependencies.
set -euo pipefail
umask 077
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
kit="$(mktemp -d "$root/build/desktop-preview-XXXXXXXX")"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
mkdir -p "$kit/internal/core"
cp --parents scripts/rehearse-library.py scripts/library-browser.py scripts/lab-actions.py scripts/lab-selector.py scripts/qwen-trial.py scripts/library-theme.py assets/switchboard-rounded.png docs/implementation/roadmap.md docs/vision/foundational-principles.md tests/fixtures/schemas/valid/project-manifest-assets.json "$kit/"
# Optional pinned Linux Tk file-drop extension. Never fetch during a build.
wheel="$root/build/tkinterdnd2-0.4.3.whl"
if [[ -f "$wheel" ]]; then
  echo "8804f5d2e2a99713ec93e85384397fec6bf66fdf2065e3750938d55018971c4a  $wheel" | sha256sum --check --status
  mkdir "$kit/tkdnd"
  unzip -jq "$wheel" 'tkinterdnd2/tkdnd/linux-x64/*' 'tkinterdnd2-0.4.3.dist-info/LICENSE' -d "$kit/tkdnd"
fi
cp -R internal policy schemas go.mod go.sum "$work/"
(
  cd "$work"
  export CGO_ENABLED=0 GOWORK=off GOPROXY=off
  # One provisional driver just for this isolated desktop rehearsal.
  go get modernc.org/sqlite@v1.64.0
  printf 'package core\nimport _ "modernc.org/sqlite"\n' >internal/core/candidate_test.go
  go test -c -trimpath -tags rehearsal -o "$kit/preview-core" ./internal/core
)
cat > "$kit/start" <<'SH'
#!/bin/sh
umask 077
cd "$(dirname "$0")" || exit 1
if ! /usr/bin/python3 -I scripts/rehearse-library.py "$@"; then
  /usr/bin/kdialog --error 'Switchboard Preview stopped. Check for another open preview or an unavailable sample Library. Existing data has been left in place.'
  exit 1
fi
SH
chmod 700 "$kit/start"
cat > "$kit/Switchboard.desktop" <<ENTRY
[Desktop Entry]
Type=Application
Version=1.0
Name=Switchboard Preview
Comment=Search saved copies of bundled Switchboard documents offline
Exec="$kit/start"
Icon=$kit/assets/switchboard-rounded.png
Terminal=false
Categories=Office;
StartupNotify=false
ENTRY
desktop-file-validate "$kit/Switchboard.desktop"
echo "$kit"
