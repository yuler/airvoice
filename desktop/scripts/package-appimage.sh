#!/usr/bin/env bash
# Package the pure-Go MyGo Linux desktop binary into an AppImage.
set -euo pipefail

usage() {
  echo "Usage: $0 --binary PATH --version VERSION --output-dir DIR" >&2
  exit 1
}

BINARY=""
VERSION=""
OUTPUT_DIR=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --binary) BINARY="${2:-}"; shift 2 ;;
    --version) VERSION="${2:-}"; shift 2 ;;
    --output-dir) OUTPUT_DIR="${2:-}"; shift 2 ;;
    *) usage ;;
  esac
done

[[ -n "$BINARY" && -n "$VERSION" && -n "$OUTPUT_DIR" ]] || usage
[[ -f "$BINARY" ]] || { echo "binary not found: $BINARY" >&2; exit 1; }
command -v desktop-file-validate >/dev/null 2>&1 || {
  echo "desktop-file-validate not found; install desktop-file-utils" >&2
  exit 1
}

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DESKTOP_DIR="$(cd "$SCRIPT_DIR/../packaging/linux" && pwd)"
DESKTOP_FILE="$DESKTOP_DIR/Airvoice.desktop"
ICON_FILE="$DESKTOP_DIR/airvoice.png"
[[ -f "$DESKTOP_FILE" ]] || { echo "missing $DESKTOP_FILE" >&2; exit 1; }
[[ -f "$ICON_FILE" ]] || { echo "missing $ICON_FILE" >&2; exit 1; }

desktop-file-validate "$DESKTOP_FILE"

BINARY="$(cd "$(dirname "$BINARY")" && pwd)/$(basename "$BINARY")"
OUTPUT_DIR="$(mkdir -p "$OUTPUT_DIR" && cd "$OUTPUT_DIR" && pwd)"

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH=x86_64 ;;
  aarch64|arm64) ARCH=aarch64 ;;
  *) echo "unsupported arch: $ARCH" >&2; exit 1 ;;
esac

APPIMAGETOOL_VERSION="1.9.0"
case "$ARCH" in
  x86_64)  APPIMAGETOOL_SHA256="46fdd785094c7f6e545b61afcfb0f3d98d8eab243f644b4b17698c01d06083d1" ;;
  aarch64) APPIMAGETOOL_SHA256="04f45ea45b5aa07bb2b071aed9dbf7a5185d3953b11b47358c1311f11ea94a96" ;;
esac

WORK="$(mktemp -d "${TMPDIR:-/tmp}/airvoice-appimage.XXXXXX")"
cleanup() { rm -rf "$WORK"; }
trap cleanup EXIT

APPDIR="$WORK/Airvoice-$ARCH.AppDir"
mkdir -p "$APPDIR/usr/bin"
cp "$BINARY" "$APPDIR/usr/bin/Airvoice"
chmod +x "$APPDIR/usr/bin/Airvoice"
cp "$DESKTOP_FILE" "$APPDIR/Airvoice.desktop"
cp "$ICON_FILE" "$APPDIR/airvoice.png"
cp "$ICON_FILE" "$APPDIR/.DirIcon"

cat > "$APPDIR/AppRun" <<'EOF'
#!/bin/bash
set -euo pipefail
HERE="$(dirname "$(readlink -f "$0")")"
export APPDIR="$HERE"
exec "$HERE/usr/bin/Airvoice" "$@"
EOF
chmod +x "$APPDIR/AppRun"

APPIMAGETOOL="$WORK/appimagetool-$ARCH.AppImage"
curl -fsSL -o "$APPIMAGETOOL" \
  "https://github.com/AppImage/appimagetool/releases/download/${APPIMAGETOOL_VERSION}/appimagetool-$ARCH.AppImage"
echo "$APPIMAGETOOL_SHA256  $APPIMAGETOOL" | sha256sum -c - >/dev/null
chmod +x "$APPIMAGETOOL"

FINAL="$OUTPUT_DIR/Airvoice-Desktop-${VERSION}-Linux-${ARCH}.AppImage"
ARCH="$ARCH" APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGETOOL" "$APPDIR" "$FINAL"
chmod +x "$FINAL"
echo "Wrote $FINAL"
ls -lh "$FINAL"
