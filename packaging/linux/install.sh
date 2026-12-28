#!/usr/bin/env bash
# Installs SuperSIM from the tar.gz: binary, menu entry and icon.
# Run with: sudo ./install.sh   (remove with: sudo ./install.sh --uninstall)
set -euo pipefail
cd "$(dirname "$0")"
if [ "${1:-}" = "--uninstall" ]; then
  rm -f /usr/bin/supersim /usr/share/applications/supersim.desktop /usr/share/icons/hicolor/256x256/apps/supersim.png
  echo "SuperSIM removed."; exit 0
fi
install -Dm755 supersim /usr/bin/supersim
install -Dm644 supersim.desktop /usr/share/applications/supersim.desktop
install -Dm644 supersim.png /usr/share/icons/hicolor/256x256/apps/supersim.png
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q /usr/share/icons/hicolor || true
echo "SuperSIM installed. Open it from the app menu or run: supersim"
