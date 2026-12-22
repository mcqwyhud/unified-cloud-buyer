#!/bin/sh
set -eu

PREFIX=${PREFIX:-/usr/local}
BINDIR=${BINDIR:-"$PREFIX/bin"}
DATADIR=${DATADIR:-"$PREFIX/share/unified-cloud-buyer"}

command -v go >/dev/null 2>&1 || {
  echo "Go 1.23 or newer is required to build unified-cloud-buyer." >&2
  exit 1
}

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TMP_BINARY=$(mktemp)
trap 'rm -f "$TMP_BINARY"' EXIT HUP INT TERM

cd "$ROOT"
go build -trimpath -ldflags="-s -w" -o "$TMP_BINARY" ./cmd/buyer
install -d "$BINDIR" "$DATADIR"
install -m 0755 "$TMP_BINARY" "$BINDIR/buyer"
rm -rf "$DATADIR/config"
cp -R "$ROOT/config" "$DATADIR/config"

printf 'Installed buyer to %s/buyer\n' "$BINDIR"
printf 'Installed configuration to %s/config\n' "$DATADIR"
