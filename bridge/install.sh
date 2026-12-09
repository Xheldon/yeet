#!/usr/bin/env bash
set -euo pipefail

# One-line installer for yeet-bridge (Antigravity desktop plugin)
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/Xheldon/yeet/main/bridge/install.sh | bash

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go (1.22+) is required to build yeet-bridge from source."
  echo "Install Go from https://go.dev/dl/ or via Homebrew: brew install go"
  exit 1
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Cloning Xheldon/yeet (bridge)..."
git clone --depth 1 https://github.com/Xheldon/yeet.git "$TMP_DIR/yeet" >/dev/null
bash "$TMP_DIR/yeet/bridge/scripts/build.sh"

echo ""
echo "yeet-bridge installed successfully."
echo "Next steps:"
echo "  1. Restart Antigravity so the yeet-bridge plugin loads."
echo "  2. Open http://127.0.0.1:27125/pair (or ask Antigravity for the Yeet pairing QR code)."
echo "  3. In Yeet on iPhone/iPad: Settings -> Models & Devices -> Scan QR to connect."
