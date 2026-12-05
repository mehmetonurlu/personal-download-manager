# Personal Download Manager (PDM) — Windows build script
#   build.bat          -> dist\PDM-Setup.exe (the installer)
#   build.bat -Run     -> builds the app into dev\ and runs it with a console (for debugging)
param([switch]$Run)
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host 'Go was not found. Install it from https://go.dev/dl/ and open a new terminal.' -ForegroundColor Red
    exit 1
}
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:GOFLAGS = '-mod=mod'
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'

function Go-Run {
    & go @args
    if ($LASTEXITCODE -ne 0) { throw "go $($args -join ' ') failed" }
}

$ver = [regex]::Match((Get-Content internal\core\types.go -Raw -Encoding UTF8), 'AppVersion = "([^"]+)"').Groups[1].Value
Write-Host "== PDM $ver" -ForegroundColor Cyan

# --- tools (downloaded once; yt-dlp is refreshed every 3 days) ---
$cache = Join-Path $PSScriptRoot 'build-cache'
New-Item -ItemType Directory -Force $cache | Out-Null
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$ProgressPreference = 'SilentlyContinue'
function Get-Tool($url, $name, $maxDays = 0) {
    $p = Join-Path $cache $name
    # yt-dlp changes often: an old copy is fetched again so every new installer brings a fresh one
    if ($maxDays -gt 0 -and (Test-Path $p) -and (Get-Item $p).LastWriteTime -lt (Get-Date).AddDays(-$maxDays)) {
        Remove-Item $p -Force
    }
    if (-not (Test-Path $p)) {
        Write-Host "   downloading: $name"
        Invoke-WebRequest $url -OutFile $p -UseBasicParsing
    }
    return $p
}
$ytdlp = Get-Tool 'https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe' 'yt-dlp.exe' 3
$ariaZip = Get-Tool 'https://github.com/aria2/aria2/releases/download/release-1.37.0/aria2-1.37.0-win-64bit-build1.zip' 'aria2.zip'
$aria = Join-Path $cache 'aria2c.exe'
if (-not (Test-Path $aria)) {
    $x = Join-Path $cache 'aria2-tmp'
    Expand-Archive $ariaZip $x -Force
    Copy-Item (Get-ChildItem $x -Recurse -Filter aria2c.exe | Select-Object -First 1).FullName $aria
    Remove-Item $x -Recurse -Force
}

# --- icon + version information ---
Write-Host '== Resources'
Go-Run run ./cmd/mkres -o cmd/app/rsrc_windows_amd64.syso -ico assets/app.ico -desc 'Personal Download Manager' -name App -ver $ver -orig PDM.exe
Go-Run run ./cmd/mkres -o cmd/setup/rsrc_windows_amd64.syso -ico assets/app.ico -desc 'Personal Download Manager Setup' -name Setup -ver $ver -orig PDM-Setup.exe

if ($Run) {
    # console build: log.Print output shows in the terminal
    Write-Host '== Development build (dev\PDM.exe)'
    New-Item -ItemType Directory -Force dev\tools | Out-Null
    Go-Run build -o dev/PDM.exe ./cmd/app
    if (-not (Test-Path dev\tools\yt-dlp.exe)) { Copy-Item $ytdlp dev\tools\yt-dlp.exe }
    if (-not (Test-Path dev\tools\aria2c.exe)) { Copy-Item $aria dev\tools\aria2c.exe }
    Write-Host 'Running... (if the installed PDM is open, exit it from the tray first)' -ForegroundColor Yellow
    & .\dev\PDM.exe
    exit 0
}

# --- app + installer ---
Write-Host '== App'
if (Test-Path dist) { Remove-Item dist -Recurse -Force }
New-Item -ItemType Directory -Force dist\payload\tools | Out-Null
Go-Run build -trimpath -ldflags '-H windowsgui -s -w' -o dist/payload/PDM.exe ./cmd/app
Copy-Item $ytdlp dist\payload\tools\yt-dlp.exe
Copy-Item $aria dist\payload\tools\aria2c.exe

Write-Host '== Installer'
Go-Run run ./cmd/mkpayload dist/payload cmd/setup/payload.zip
Go-Run build -trimpath -ldflags '-H windowsgui -s -w' -o dist/PDM-Setup.exe ./cmd/setup
Remove-Item dist\payload -Recurse -Force
Write-Host ''
Write-Host 'Ready: dist\PDM-Setup.exe' -ForegroundColor Green
