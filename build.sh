#!/usr/bin/env bash
# Builds the Windows installer on Linux/macOS: dist/PDM-Setup.exe
# Needs Go 1.24+, unzip and curl. The tools are downloaded into build-cache/ (yt-dlp is refreshed every 3 days).
set -euo pipefail
cd "$(dirname "$0")"
export GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off CGO_ENABLED=0
VER=$(grep -oP 'AppVersion = "\K[^"]+' internal/core/types.go)
CACHE=${CACHE:-build-cache}
mkdir -p "$CACHE"
# yt-dlp changes often: a copy older than 3 days is fetched again, so every new installer
# brings a fresh one (aria2 stays as it is)
find "$CACHE" -maxdepth 1 -name yt-dlp.exe -mtime +3 -delete 2>/dev/null || true
sha() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
# fetch <file> <url> <sha256>: these programs go into the installer, so a wrong checksum stops the build
fetch() {
  curl -fsSL -o "$1.part" "$2"
  if [ "$(sha "$1.part")" != "$3" ]; then rm -f "$1.part"; echo "Checksum of $2 does not match" >&2; exit 1; fi
  mv "$1.part" "$1"
}
if [ ! -f "$CACHE/yt-dlp.exe" ]; then
  # one fixed version, so that the file and the checksum list belong together
  TAG=$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://github.com/yt-dlp/yt-dlp/releases/latest)
  URL=https://github.com/yt-dlp/yt-dlp/releases/download/${TAG##*/}
  SUM=$(curl -fsSL "$URL/SHA2-256SUMS" | awk '$2 == "yt-dlp.exe" { print $1 }')
  fetch "$CACHE/yt-dlp.exe" "$URL/yt-dlp.exe" "$SUM"
fi
[ -f "$CACHE/aria2.zip" ] || fetch "$CACHE/aria2.zip" https://github.com/aria2/aria2/releases/download/release-1.37.0/aria2-1.37.0-win-64bit-build1.zip 67d015301eef0b612191212d564c5bb0a14b5b9c4796b76454276a4d28d9b288
rm -rf dist && mkdir -p dist/payload/tools

echo "== resources (icon, version information)"
go run ./cmd/mkres -o cmd/app/rsrc_windows_amd64.syso -ico assets/app.ico -desc "Personal Download Manager" -name App -ver "$VER" -orig PDM.exe
go run ./cmd/mkres -o cmd/setup/rsrc_windows_amd64.syso -ico assets/app.ico -desc "Personal Download Manager Setup" -name Setup -ver "$VER" -orig PDM-Setup.exe

echo "== app"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o dist/payload/PDM.exe ./cmd/app

echo "== tools"
cp "$CACHE/yt-dlp.exe" dist/payload/tools/yt-dlp.exe
unzip -j -o -q "$CACHE/aria2.zip" '*/aria2c.exe' -d dist/payload/tools/
go run ./cmd/mkpayload dist/payload cmd/setup/payload.zip

echo "== installer"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o dist/PDM-Setup.exe ./cmd/setup

echo "== extension packages (for the browsers' add-on sites)"
go run ./cmd/mkext -o dist
ls -la dist/payload dist/payload/tools dist/PDM-Setup.exe
