<p align="center">
  <img src="docs/img/logo-128.png" width="96" alt="PDM logo">
</p>

<h1 align="center">Personal Download Manager (PDM)</h1>

<p align="center">
  <b>A free, open-source download manager for Windows.</b><br>
  Download any video from your browser in one click, speed up big files with many connections, and download torrents without sharing.
</p>

<p align="center">
  <a href="https://github.com/mehmetonurlu/personal-download-manager/releases/latest/download/PDM-Setup.exe"><b>⬇ Download PDM (Windows 10/11, 64-bit)</b></a>
  &nbsp;·&nbsp;
  <a href="https://mehmetonurlu.github.io/personal-download-manager/">Website</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/mehmetonurlu/personal-download-manager/releases">All releases</a>
</p>

<p align="center">
  <img src="docs/img/main.png" alt="PDM main window: download list, speed graph and details panel">
</p>

## Features

- **A download button on every video.** The browser extension (Chrome, Edge, Brave, Opera, Vivaldi) puts a small button on videos: click it, pick a quality, done. **Alt+D** works too while the mouse is over a video. The extension popup also lists the media it found on the page.
- **1000+ sites.** YouTube, Instagram, X, SoundCloud and many more (via [yt-dlp](https://github.com/yt-dlp/yt-dlp)). Up to 4K, audio as MP3, subtitles.
- **Its own fast download engine.** Files are written straight into one file over many connections. A connection that finishes early takes over half of the slowest remaining piece, and **auto boost** adds connections for as long as they make the download faster.
- **Pause and resume, safely.** Progress is saved every second. When the connection is lost, PDM waits and goes on by itself. If the file on the server changes in the meantime, PDM notices and starts again instead of giving you a broken file.
- **Change link.** A download link expired? Right-click → *Change link…*, paste a fresh one and keep what is already downloaded.
- **Catches browser downloads.** When a download starts in the browser, PDM takes it over before a save dialog even appears.
- **Torrents, download only.** Magnet links and .torrent files. PDM never uploads a single byte.
- **Watch while it downloads.** For torrents with video: *Just watch*, *Watch and download* or *Just download*. The built-in player converts MKV, HEVC, AC-3/DTS on the fly, with audio track and subtitle choice.
- **Several links at once.** Paste a whole list; PDM finds out which are files and which are videos.
- **Check files.** Compare the SHA-256 (or SHA-1, MD5) of a finished download with the one on its website.
- **HTTP, HTTPS and FTP** links, through the proxy of Windows or your own (HTTP or SOCKS5).
- **English and Turkish.** The interface, the installer and the browser extension.
- **Scheduler and "When done".** Leave downloads to the night hours; put the computer to sleep or shut it down when everything is finished.
- **Updates itself.** New versions are found within 15 minutes, downloaded in the background and installed with one click (*Restart and update*); unfinished downloads continue afterwards.
- **Clipboard detection, per-download speed limits, statistics, colour themes** (8 palettes or your own colour, dark and light).

<p align="center">
  <img src="docs/img/speed.png" width="720" alt="Preferences, Speed tab: multi-connection downloading, auto boost and connections per file">
</p>

## Install

1. Download [**PDM-Setup.exe**](https://github.com/mehmetonurlu/personal-download-manager/releases/latest/download/PDM-Setup.exe) and run it.
2. The app is not code-signed yet (a free certificate from SignPath Foundation has been applied for, see the [code signing policy](CODE_SIGNING.md)), so Windows SmartScreen may warn you: click **More info → Run anyway**.
3. In PDM, open **Preferences → Browser extensions → Install extension**. PDM adds the extension to the browser by itself; if that does not work, drag the tile it shows onto the browser window.

Installing over an older version updates it and keeps your settings and download list.

**Coming from Hızlı İndir?** PDM is the same app with a new name. Just run the installer: it replaces Hızlı İndir and keeps your settings, download list and browser extension. Restart your browser once afterwards.

> **Note:** DRM-protected platforms (Netflix, Disney+, Prime Video…) are not supported. Only download content you have the right to download.

## Build from source

All you need is [Go](https://go.dev/dl/) 1.24 or newer. Every Go dependency is in `third_party/`, so it builds offline.

```bat
git clone https://github.com/mehmetonurlu/personal-download-manager.git
cd personal-download-manager
build.bat
```

The installer appears in `dist\PDM-Setup.exe`. On Linux or macOS use `./build.sh`. Run the tests with `go test ./internal/...`.

For the folder layout, how the engine works, developing the interface in a browser and the release notes, see **[DEVELOPMENT.md](DEVELOPMENT.md)**.

## Reporting problems

Found a bug or have an idea? Open an [issue](https://github.com/mehmetonurlu/personal-download-manager/issues). Mention your version (Preferences → About) and what kind of link you were downloading.

Security problems: see [SECURITY.md](SECURITY.md). Want to help? See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Copyright © 2026 Mehmet Onurlu. PDM is free software under the [GNU General Public License v3.0](LICENSE), with the additional terms in [NOTICE.md](NOTICE.md): forks must keep the author credit, must be marked as modified, and must use a different name and logo. The open-source components it uses and their licenses are listed in [THIRD_PARTY.md](THIRD_PARTY.md).

**[Code signing policy and privacy policy](CODE_SIGNING.md)**: PDM collects no data.

The download techniques of the PDM engine were inspired by [Ghost Downloader 3](https://github.com/XiaoYouChR/Ghost-Downloader-3); PDM's engine is its own code, written in Go.

<p align="center"><sub>Made by Mehmet Onurlu with Claude.</sub></p>
