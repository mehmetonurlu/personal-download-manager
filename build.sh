#!/usr/bin/env bash
# Builds the Windows installer on Linux/macOS: dist/PDM-Setup.exe
# Needs Go 1.23+, unzip and curl. The tools are downloaded into build-cache/ (yt-dlp is refreshed every 3 days).
set -euo pipefail
cd "$(dirname "$0")"
export GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off CGO_ENABLED=0
VER=$(grep -oP 'AppVersion = "\K[^"]+' internal/core/types.go)
CACHE=${CACHE:-build-cache}
mkdir -p "$CACHE"
# yt-dlp changes often: a copy older than 3 days is fetched again, so every new installer
# brings a fresh one (aria2 stays as it is)
find "$CACHE" -maxdepth 1 -name yt-dlp.exe -mtime +3 -delete 2>/dev/null || true
[ -f "$CACHE/yt-dlp.exe" ] || curl -sSL -o "$CACHE/yt-dlp.exe" https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe
[ -f "$CACHE/aria2.zip" ] || curl -sSL -o "$CACHE/aria2.zip" https://github.com/aria2/aria2/releases/download/release-1.37.0/aria2-1.37.0-win-64bit-build1.zip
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
ls -la dist/payload dist/payload/tools dist/PDM-Setup.exe
