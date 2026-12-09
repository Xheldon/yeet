#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PLUGIN_SRC="$(cd "$SCRIPT_DIR/.." && pwd)"
INSTALL_DIR="${AGY_PLUGIN_INSTALL_DIR:-$HOME/.gemini/config/plugins/yeet-bridge}"

cd "$PLUGIN_SRC"
HOST_LDFLAGS=""
if [[ "$(uname -s)" == "Darwin" ]]; then
  HOST_LDFLAGS="-linkmode=external"
fi

echo "Running Go tests..."
go test -v -ldflags="$HOST_LDFLAGS" ./...

echo "Building yeet-bridge for current platform..."
mkdir -p "$INSTALL_DIR/sidecars/http-server" "$INSTALL_DIR/skills/yeet-pair" "$INSTALL_DIR/assets"
rm -f "$INSTALL_DIR/sidecars/http-server/yeet-bridge"
go build -ldflags="$HOST_LDFLAGS" -o "$INSTALL_DIR/sidecars/http-server/yeet-bridge" .
if [[ "$(uname -s)" == "Darwin" ]]; then
  codesign -s - --force "$INSTALL_DIR/sidecars/http-server/yeet-bridge" >/dev/null 2>&1
fi
cp "$PLUGIN_SRC/plugin.json" "$INSTALL_DIR/plugin.json"
cp "$PLUGIN_SRC/assets/logo.svg" "$INSTALL_DIR/assets/logo.svg"
cp "$PLUGIN_SRC/sidecars/http-server/sidecar.json" "$INSTALL_DIR/sidecars/http-server/sidecar.json"
cp "$PLUGIN_SRC/skills/yeet-pair/SKILL.md" "$INSTALL_DIR/skills/yeet-pair/SKILL.md"

if [[ "${BUILD_ALL:-0}" == "1" ]]; then
  DIST="$PLUGIN_SRC/dist"
  mkdir -p "$DIST"
  GOOS=darwin GOARCH=arm64 go build -ldflags="-linkmode=external" -o "$DIST/yeet-bridge-darwin-arm64" .
  GOOS=darwin GOARCH=amd64 go build -ldflags="-linkmode=external" -o "$DIST/yeet-bridge-darwin-amd64" .
  GOOS=windows GOARCH=amd64 go build -o "$DIST/yeet-bridge-windows-amd64.exe" .
  GOOS=linux GOARCH=amd64 go build -o "$DIST/yeet-bridge-linux-amd64" .
  echo "Cross-platform binaries written to $DIST"
fi

echo "Installed to $INSTALL_DIR"
