#!/bin/sh
set -eu

REPO="mcqwyhud/unified-service-tool"
# Run from /opt to install into /opt/ust. INSTALL_DIR overrides this default.
INSTALL_DIR=${INSTALL_DIR:-"$PWD/ust"}
VERSION=${VERSION:-}

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in linux|darwin) ;; *) echo "Unsupported OS: $OS (use install.ps1 on Windows)." >&2; exit 1 ;; esac
MACHINE=$(uname -m)
case "$MACHINE" in x86_64|amd64) ARCH=amd64 ;; aarch64|arm64) ARCH=arm64 ;; *) echo "Unsupported architecture: $MACHINE" >&2; exit 1 ;; esac
ASSET="unified-service-tool_${OS}_${ARCH}.tar.gz"
if [ -n "$VERSION" ]; then URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"; else URL="https://github.com/$REPO/releases/latest/download/$ASSET"; fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT HUP INT TERM
LEGACY_ASSET="unified-cloud-buyer_${OS}_${ARCH}.tar.gz"
if command -v curl >/dev/null 2>&1; then
  if ! curl -fsSL "$URL" -o "$TMP/package.tar.gz"; then
    if [ -n "$VERSION" ]; then LEGACY_URL="https://github.com/$REPO/releases/download/$VERSION/$LEGACY_ASSET"; else LEGACY_URL="https://github.com/$REPO/releases/latest/download/$LEGACY_ASSET"; fi
    curl -fsSL "$LEGACY_URL" -o "$TMP/package.tar.gz"
  fi
elif command -v wget >/dev/null 2>&1; then
  if ! wget -q "$URL" -O "$TMP/package.tar.gz"; then
    if [ -n "$VERSION" ]; then LEGACY_URL="https://github.com/$REPO/releases/download/$VERSION/$LEGACY_ASSET"; else LEGACY_URL="https://github.com/$REPO/releases/latest/download/$LEGACY_ASSET"; fi
    wget -q "$LEGACY_URL" -O "$TMP/package.tar.gz"
  fi
else
  echo "curl or wget is required." >&2
  exit 1
fi

tar -xzf "$TMP/package.tar.gz" -C "$TMP"
if [ ! -f "$TMP/ust" ] || [ ! -d "$TMP/config" ]; then echo "Downloaded package is missing ust or config/." >&2; exit 1; fi
mkdir -p "$INSTALL_DIR"
INSTALL_DIR=$(cd "$INSTALL_DIR" && pwd)
mkdir -p "$INSTALL_DIR/config"
install -m 0755 "$TMP/ust" "$INSTALL_DIR/ust"
# Preserve existing provider definitions, credentials and runtime configuration.
cp -Rn "$TMP/config/." "$INSTALL_DIR/config/"
if [ ! -f "$INSTALL_DIR/ust.yaml" ]; then
  (cd "$INSTALL_DIR" && "$INSTALL_DIR/ust" init)
fi
printf 'Installed ust to %s/ust\n' "$INSTALL_DIR"
printf 'Configuration file: %s/ust.yaml\n' "$INSTALL_DIR"
printf 'SQLite database default: %s/data/state.db\n' "$INSTALL_DIR"
printf 'Run %s/ust <command>, or pass --config with an explicit path.\n' "$INSTALL_DIR"
