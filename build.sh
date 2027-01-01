#!/usr/bin/env bash
# Builds SuperSIM for Linux or macOS (the OS you run it on).
#   ./build.sh         build/bin/SuperSIM
#   ./build.sh test    the tests, with the same settings
# Needs Go 1.26+ and Node.js, and
#   Linux: GTK 3, WebKitGTK 4.1 (or 4.0) and pkg-config
#     Arch:   sudo pacman -S --needed base-devel git go nodejs npm gtk3 webkit2gtk-4.1 android-tools
#     Debian: libgtk-3-dev libwebkit2gtk-4.1-dev pkg-config unzip
#   macOS: the Wails CLI (go install github.com/wailsapp/wails/v2/cmd/wails@latest)
# SYSTEM_ADB=1 (Linux) uses the adb of the system instead of bundling Google's.
set -euo pipefail
cd "$(dirname "$0")"

OS=$(go env GOOS)

# sing-box needs these tags and -checklinkname=0 (see its release/LDFLAGS).
TAGS="with_gvisor badlinkname tfogo_checklinkname0"
LDFLAGS='-s -w -checklinkname=0 -X internal/godebug.defaultGODEBUG=multipathtcp=0'
if [ "$OS" = linux ]; then
  TAGS="$TAGS desktop production"
  if pkg-config --exists webkit2gtk-4.1; then
    TAGS="$TAGS webkit2_41" # Arch, Ubuntu 24.04+ and Debian 13 ship only 4.1
  fi
  if [ "${SYSTEM_ADB:-}" = 1 ]; then TAGS="$TAGS systemadb"; fi
fi

# Google platform-tools (adb) for this OS are bundled into the binary.
if [ "${SYSTEM_ADB:-}" != 1 ] && [ ! -f "assets/adb/$OS/adb" ]; then
  tmp=$(mktemp -d)
  curl -fsSL -o "$tmp/pt.zip" "https://dl.google.com/android/repository/platform-tools-latest-$OS.zip"
  unzip -q "$tmp/pt.zip" -d "$tmp"
  mkdir -p "assets/adb/$OS"
  cp "$tmp/platform-tools/adb" "$tmp/platform-tools/NOTICE.txt" "assets/adb/$OS/"
  rm -rf "$tmp"
fi

pids=()
for a in arm64 arm amd64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a GOARM=7 \
    go build -trimpath -ldflags '-s -w' -o "assets/phone/supersim-$a" ./cmd/supersim-phone &
  pids+=($!)
done
for p in "${pids[@]}"; do wait "$p"; done

if [ "${1:-}" = test ]; then
  mkdir -p frontend/dist && touch frontend/dist/gitkeep # the app embeds this folder
  go test -tags "$TAGS" -ldflags '-checklinkname=0' . ./assets ./cmd/... ./internal/... ./mobile
  exit
fi

if [ "$OS" = linux ]; then
  # What "wails build" does, without needing its CLI.
  [ -d frontend/node_modules ] || npm --prefix frontend ci
  npm --prefix frontend run build
  mkdir -p build/bin
  go build -trimpath -tags "$TAGS" -ldflags "$LDFLAGS" -o build/bin/SuperSIM .
else
  wails build -clean -skipbindings -trimpath -tags "$TAGS" -ldflags "$LDFLAGS"
fi
echo "Done: build/bin"
