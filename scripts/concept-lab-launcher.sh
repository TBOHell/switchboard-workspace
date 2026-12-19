#!/usr/bin/env bash
# Generate a separate entry for the packaged, sample-only concept lab.
set -euo pipefail
umask 077
kit="$(realpath -e -- "${1:?Supply the packaged preview directory}")"
[[ -x "$kit/start" && -x "$kit/preview-core" && "$kit" =~ ^/[A-Za-z0-9_./-]+$ ]]
set -C
cat >"$kit/Switchboard-Concept-Lab.desktop" <<ENTRY
[Desktop Entry]
Type=Application
Version=1.0
Name=Switchboard Concept Lab
Comment=Browse and read bundled samples in the separate Concept Lab
Exec="$kit/start" --concept-lab
Icon=$kit/assets/switchboard-rounded.png
Terminal=false
Categories=Office;
StartupNotify=false
Actions=Classic;

[Desktop Action Classic]
Name=Open classic view
Exec="$kit/start" --concept-lab --classic
ENTRY
desktop-file-validate "$kit/Switchboard-Concept-Lab.desktop"
chmod 700 "$kit/Switchboard-Concept-Lab.desktop"
