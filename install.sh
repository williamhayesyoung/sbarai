#!/usr/bin/env bash
# Build sbarai and install it onto your PATH.
set -euo pipefail

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
  echo "error: Go is required to build sbarai (https://go.dev/dl/)" >&2
  exit 1
fi

# Prefer ~/.local/bin; fall back to /usr/local/bin (may prompt for sudo).
BIN_DIR="${SBARAI_BIN_DIR:-$HOME/.local/bin}"
mkdir -p "$BIN_DIR"

echo "Building sbarai…"
go build -o "$BIN_DIR/sbarai" .
echo "Installed $BIN_DIR/sbarai"

case ":$PATH:" in
  *":$BIN_DIR:"*)
    echo "Done. Run: sbarai"
    ;;
  *)
    echo
    echo "Note: $BIN_DIR is not on your PATH. Add it to your shell config:"
    echo "  echo 'export PATH=\"$BIN_DIR:\$PATH\"' >> ~/.zshrc && source ~/.zshrc"
    ;;
esac
