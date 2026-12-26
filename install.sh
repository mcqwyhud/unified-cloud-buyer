#!/bin/sh
set -eu

REPO="mcqwyhud/unified-service-tool"
# By default install into the directory from which this installer is run.
INSTALL_DIR=${INSTALL_DIR:-"$PWD"}
VERSION=${VERSION:-}

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in linux|darwin) ;; *) echo "Unsupported OS: $OS (use install.ps1 on Windows)." >&2; exit 1 ;; esac
MACHINE=$(uname -m)
case "$MACHINE" in x86_64|amd64) ARCH=amd64 ;; aarch64|arm64) ARCH=arm64 ;; *) echo "Unsupported architecture: $MACHINE" >&2; exit 1 ;; esac
ASSET="unified-service-tool_${OS}_${ARCH}.tar.gz"
if [ -n "$VERSION" ]; then URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"; else URL="https://github.com/$REPO/releases/latest/download/$ASSET"; fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT HUP INT TERM
if command -v curl >/dev/null 2>&1; then curl -fsSL "$URL" -o "$TMP/package.tar.gz"
elif command -v wget >/dev/null 2>&1; then wget -q "$URL" -O "$TMP/package.tar.gz"
else echo "curl or wget is required." >&2; exit 1; fi

tar -xzf "$TMP/package.tar.gz" -C "$TMP"
if [ ! -f "$TMP/ust" ] || [ ! -d "$TMP/config" ]; then echo "Downloaded package is missing ust or config/." >&2; exit 1; fi
mkdir -p "$INSTALL_DIR" "$INSTALL_DIR/config"
install -m 0755 "$TMP/ust" "$INSTALL_DIR/ust"
# Preserve existing provider definitions, credentials and runtime configuration.
cp -Rn "$TMP/config/." "$INSTALL_DIR/config/"
if [ ! -f "$INSTALL_DIR/ust.yaml" ]; then
  if [ -f "$TMP/ust.yaml" ]; then cp "$TMP/ust.yaml" "$INSTALL_DIR/ust.yaml"
  else cat > "$INSTALL_DIR/ust.yaml" <<'YAML'
schema_version: 1
paths:
  provider_config_dir: config
  database: ~/.local/state/ust/state.db
YAML
  fi
  chmod 600 "$INSTALL_DIR/ust.yaml"
fi
printf 'Installed ust to %s/ust\n' "$INSTALL_DIR"
printf 'Configuration file: %s/ust.yaml\n' "$INSTALL_DIR"
printf 'Run commands from %s, or pass --config with an explicit path.\n' "$INSTALL_DIR"
