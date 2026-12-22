#!/bin/sh
set -eu

REPO="mcqwyhud/unified-service-tool"
PREFIX=${PREFIX:-"$HOME/.local"}
BINDIR=${BINDIR:-"$PREFIX/bin"}
# Keep the data directory in the standard location relative to BINDIR so the
# CLI can discover it without requiring shell-profile changes.
BINDIR_PARENT=$(dirname "$BINDIR")
DATADIR=${DATADIR:-"$BINDIR_PARENT/share/unified-service-tool"}
VERSION=${VERSION:-}

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in
  linux|darwin) ;;
  *) echo "Unsupported OS: $OS (use install.ps1 on Windows)." >&2; exit 1 ;;
esac

MACHINE=$(uname -m)
case "$MACHINE" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $MACHINE" >&2; exit 1 ;;
esac

ASSET="unified-service-tool_${OS}_${ARCH}.tar.gz"
if [ -n "$VERSION" ]; then
  URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"
else
  URL="https://github.com/$REPO/releases/latest/download/$ASSET"
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT HUP INT TERM
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$URL" -o "$TMP/package.tar.gz"
elif command -v wget >/dev/null 2>&1; then
  wget -q "$URL" -O "$TMP/package.tar.gz"
else
  echo "curl or wget is required." >&2
  exit 1
fi

tar -xzf "$TMP/package.tar.gz" -C "$TMP"
if [ ! -f "$TMP/ust" ] || [ ! -d "$TMP/config" ]; then
  echo "Downloaded package is missing ust or config/." >&2
  exit 1
fi

install -d "$BINDIR" "$DATADIR/config"
install -m 0755 "$TMP/ust" "$BINDIR/ust"
# -n preserves existing user configuration and credentials on upgrades.
cp -Rn "$TMP/config/." "$DATADIR/config/"
printf 'Installed ust to %s/ust\n' "$BINDIR"
printf 'Configuration directory: %s/config\n' "$DATADIR"
printf 'Ensure %s is in your PATH.\n' "$BINDIR"
