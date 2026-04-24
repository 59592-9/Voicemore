#!/usr/bin/env bash
# Builds build/darwin/icon.icns from build/app_icon.png (run on macOS).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="$ROOT/build/app_icon.png"
ICONSET="$ROOT/build/darwin/Voicemore.iconset"
OUT="$ROOT/build/darwin/icon.icns"
[[ -f "$SRC" ]] || { echo "missing $SRC"; exit 1; }
if [[ -f "$OUT" ]] && [[ "$OUT" -nt "$SRC" ]]; then
  exit 0
fi
rm -rf "$ICONSET"
mkdir -p "$ICONSET"
sips -z 16 16     "$SRC" --out "$ICONSET/icon_16x16.png"       >/dev/null
sips -z 32 32     "$SRC" --out "$ICONSET/icon_16x16@2x.png"    >/dev/null
sips -z 32 32     "$SRC" --out "$ICONSET/icon_32x32.png"       >/dev/null
sips -z 64 64     "$SRC" --out "$ICONSET/icon_32x32@2x.png"    >/dev/null
sips -z 128 128   "$SRC" --out "$ICONSET/icon_128x128.png"     >/dev/null
sips -z 256 256   "$SRC" --out "$ICONSET/icon_128x128@2x.png"  >/dev/null
sips -z 256 256   "$SRC" --out "$ICONSET/icon_256x256.png"     >/dev/null
sips -z 512 512   "$SRC" --out "$ICONSET/icon_256x256@2x.png"  >/dev/null
sips -z 512 512   "$SRC" --out "$ICONSET/icon_512x512.png"     >/dev/null
sips -z 1024 1024 "$SRC" --out "$ICONSET/icon_512x512@2x.png" >/dev/null
rm -f "$OUT"
iconutil -c icns "$ICONSET" -o "$OUT"
rm -rf "$ICONSET"
echo "Updated $OUT"
