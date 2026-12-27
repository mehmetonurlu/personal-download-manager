# PDM — developer guide

Personal Download Manager (PDM) is a free, IDM-style video and file download manager for
Windows 10/11 (64-bit). Plain files are downloaded by PDM's own multi-connection engine;
videos use **yt-dlp** (extraction), **aria2** (multi-connection), **FFmpeg** (merging / MP3)
and **Deno** (YouTube signature decoding). Torrents use PDM's own download-only client.

PDM was called **Hızlı İndir** up to version 1.0.8. See "Renaming" below for what that means
for existing installations.

## Quick start

1. **Install Go:** <https://go.dev/dl/> → the Windows `.msi` (1.24 or newer). Open a new terminal afterwards.
2. Double-click **`build.bat`** in this folder.
   - The first time, yt-dlp and aria2 are downloaded into `build-cache\` (needs internet).
   - Output: **`dist\PDM-Setup.exe`**
3. To try the app without installing it while you develop: run **`build.bat -Run`** in a terminal.
   - The app is built into `dev\` with a console, so errors show in the terminal.
   - If an installed PDM is running, exit it from the tray icon first (only one copy runs at a time).
   - If FFmpeg/Deno are missing, the app downloads them into `dev\tools\` when it starts.

Nothing else needs to be installed. All Go dependencies are in `third_party\` and build offline.
On Linux/macOS, `./build.sh` builds the same installer.

## Developing the interface in a browser (fastest)

```
go run ./cmd/devserver
```

Then open <http://127.0.0.1:41730>. Edit the files in `ui\` and refresh the page; no build needed.
It really downloads (tools come from `dev\tools\`; run `build.bat -Run` once first). Windows-only
actions such as picking a folder or opening a file are only printed to the terminal.

## Folder layout

| Path | Contents |
|---|---|
| `ui/` | The app's interface: `index.html`, `app.css` (colours, theme), `app.js` (every screen) |
| `extension/` | Browser extension (Chrome/Edge/Brave/Opera/Vivaldi, Manifest V3) |
| `internal/httpdl/` | **PDM engine**: multi-connection HTTP downloader (see below) |
| `internal/core/` | Download manager — independent of Windows, testable |
| `internal/torrent/` | Download-only BitTorrent client |
| `internal/win/` | Windows-specific code: tray icon, folder picker, registry, shortcuts, finding browsers |
| `cmd/app/` | The app (`PDM.exe`): window + engine + tray |
| `cmd/setup/` | The installer (`setup.html` interface, `main.go` install steps) |
| `cmd/devserver/` | Runs the interface without a window, in a browser |
| `cmd/mkres/` | Embeds the icon, version information and manifest into the exe files |
| `cmd/mkpayload/` | Builds the zip that goes inside the installer |
| `cmd/mkext/` | Packs the extension for the browsers' add-on sites (Chrome and Firefox zips) |
| `assets/` | Logo (`logo.svg`) and icon (`app.ico`) |
| `third_party/` | Dependencies (some with small changes, see below) |

### internal/core

- `types.go` — version number (`AppVersion`), settings, download record fields, port (41730)
- `native.go` — runs plain http(s) files with the PDM engine; falls back to aria2 / yt-dlp
- `manager.go` — queue, start/pause/delete, saving (`downloads.json` in the data folder), `Relink`
- `runner.go` — yt-dlp / aria2 command lines and reading progress from their output
- `analyze.go` — link analysis (qualities, size estimates, file links, `ftp://` links)
- `components.go` — downloading and updating yt-dlp/aria2/FFmpeg/Deno
- `server_extra.go` — several links at once, checksums, installing the extension by dragging, pairing
- `proxy.go` — which proxy PDM, yt-dlp and aria2 use (Windows settings, none, or the user's own)
- `i18n.go` — Turkish texts outside the web interface (tray, notifications, installer)
- `appupdate.go` — updates of PDM itself from GitHub Releases (see "Publishing a release")
- `server.go` — the local HTTP API used by the interface and the extension (`/api/...`)
- `scheduler.go` — scheduler (time window, days) and "When done" (sleep / shut down, 60 s countdown)
- `theme.go` — colour palettes (`Palettes`); the interface and the extension take their colours from here
- `links.go` — whether a copied link is worth offering to download (`LooksDownloadable`)
- `torrent.go` — connects torrents to the app: magnet / .torrent parsing, the download job,
  "Just watch" (temporary folder `izle` in the data folder), deleting files
- `server_media.go` — the player's back end: `/api/stream` (with Range), `/api/probe` (ffprobe
  information and how to play it), `/api/play` (on-the-fly FFmpeg: `remux` = container/audio only,
  `transcode` = H.264, `h264_nvenc` if NVIDIA), `/api/subs` (.srt → WebVTT; Windows-1254 Turkish
  subtitles are converted to UTF-8)
- Tests: `go test ./internal/...` (`manager_test.go` runs end to end with a fake yt-dlp script;
  `native_test.go` runs the PDM engine through the manager against a local server)

### PDM engine (`internal/httpdl/`)

PDM's own downloader for plain http(s) files. The techniques follow those of
[Ghost Downloader 3](https://github.com/XiaoYouChR/Ghost-Downloader-3); the code is written from
scratch in Go (none of its GPL code is used).

- **One file, no merging:** everything is written into one pre-allocated `name.pdmpart` at the
  right offsets and renamed when complete.
- **Opening request:** `Range: bytes=0-`. A `206` with a valid `Content-Range` means ranges work:
  the file is split between the starting connections. A `200` means one connection, no resume.
- **Open-ended requests:** each connection asks for "from my position to the end of the file".
  When it reaches the end of its piece and the next piece has not started, it just keeps reading
  and takes that piece over — no new request.
- **Work stealing:** a connection that finishes early splits the piece with the most bytes left
  and takes its second half, so a slow connection never holds the download back.
- **Auto boost:** once the speed is steady (5 samples within ±15%), 4 more connections are added;
  after 5 seconds, if the speed grew less than 80% as much as the connection count did, boosting
  stops. Limited to twice the "connections per file" setting (max 32). Off with a speed limit.
- **Strict checks:** status, `Content-Range` start and total size are checked on every response;
  `400/401/403/404/405/410/451` stop at once (no retries, no fallback). Other errors retry with
  back-off (8 times per connection); a connection that receives nothing for 30 s reconnects.
- **Lost connection:** when every connection has given up (about a minute), the download goes back
  into the queue with `RetryAt` and starts again by itself; the progress stays. Tries: every minute for
  a day without a connection, 10 when the server answers with errors, 5 when it cannot resume
  (`retryNativeLocked` in `native.go`).
- **A web page instead of the file** (sign-in page, "link expired") is an error (`ErrWebPage`), not a
  finished download, and does not touch the progress. The first bytes are looked at too, because some
  servers call every file `text/html`.
- **Machines that disagree:** big sites may give one file different ETags. If size and `Last-Modified`
  are the same, only the date is compared from then on; if the file still "changes", the third start
  uses one connection, and after five PDM gives up.
- **Expired links:** links are kept as they were before redirects (`OrigURL` for browser downloads), so
  a refused final address is replaced by a fresh one.
- **Resume:** progress is saved every second to `name.pdmstate` (JSON: total size, ETag /
  Last-Modified, unfinished pieces). Resumed requests send `If-Range`, so a file that changed on the
  server is detected (`ErrChanged`) and downloaded again from the beginning.
- **Change link** (`Manager.Relink`, right-click → *Change link…*): gives a paused or failed file
  download a new URL. The progress is kept when the new URL serves a file of the same size.
- **Speed limit:** a shared token bucket; changes apply immediately (no restart).
- HTTP/2 is turned off on purpose: with it, every "connection" would share one TCP connection.
- If the engine cannot even start a file, for any reason other than the server refusing it, the
  download is retried once with aria2 (then yt-dlp). `ftp://` links always use aria2.
- Tests: `go test ./internal/httpdl/` (multi-connection, boost, pause/resume, changed file, no
  range support, unknown length, 404, flaky server, speed limit, empty file).

### Torrent engine (`internal/torrent/`)

Our own small BitTorrent client that **only downloads**; no external library. It never uploads a
single byte: peer requests are ignored, nobody is unchoked, no port is listened on, and trackers
are told `uploaded=0`.

- `bencode.go` — bencode reading/writing
- `metainfo.go` — .torrent and magnet parsing; file paths are made safe (`..`, names like `CON`
  are blocked; nothing can be written outside the torrent's download folder)
- `tracker.go` — HTTP and UDP trackers · `dht.go` — read-only DHT (finding peers)
- `peer.go` — peer protocol, metadata for magnets (BEP 9), peer exchange (PEX)
- `torrent.go` — piece picking (while watching: in playback order from the playing position;
  otherwise rarest first), SHA-1 checks, writing to disk, resuming (`*.state` files), `Reader`
  (an `io.ReadSeeker` for the player that waits for pieces)
- `testseed.go` — a fake seed for tests (not part of the app); `go test ./internal/torrent/`

## How it works

```
Browser extension ──POST /api/ext/add──┐
                                        ▼
 WebView2 window (ui/) ◄──SSE──  local server 127.0.0.1:41730  ──► Manager ──► PDM engine / yt-dlp / aria2 / torrent
```

- The interface is a web page shown in Windows' built-in **WebView2**; it talks to the engine with
  `fetch` and `/api/events` (live events).
- **Security:** the server only listens on `127.0.0.1`. Every endpoint that changes something
  (`/api/quit`, `/api/add`…) only accepts **POST** with JSON; only read endpoints (the `readOnly`
  list) answer GET, so a web page cannot touch the app with tricks like `<img src=…/api/quit>`.
  Commands are accepted from the app's own page (same origin) and from whoever knows the **key**.
  The key is created once in `ext-key` in the data folder, given to the extension in `browser.json`
  and sent with every request in the `X-PDM-Key` header. Other extensions and sites don't know it.
  A keyless (old) extension makes the app show a "reload the extension" warning.
  The interface cannot be shown in a frame (`X-Frame-Options`), and requests a web page causes
  (`Sec-Fetch-Site: cross-site`) get nothing but `/api/ping`.
- **Pairing:** an extension installed from a browser's add-on site has no key. It asks with
  `POST /api/ext/pair` and a 4-digit code; PDM shows the same code and hands out the key only when the
  user allows it in PDM's own window.
- **Files from the internet:** finished files and torrents get Windows' `Zone.Identifier` mark, as in a
  browser, so SmartScreen and Office can warn.
- **Tools** (yt-dlp, aria2, FFmpeg, Deno) are only installed when their SHA-256 matches the list their
  authors publish (`compSpec.sums`; aria2's is fixed in the code).
- When the app is closed, the extension starts it with a `pdm://add?url=...` link (the installer
  registers the protocol). `pdm://` links (any web page can open one) always show the New download
  window; downloads from our own extension (with the key) can be added immediately ("Quick add").
- **Catching browser downloads** (`extension/background.js` → `onDeterminingFilename` / `takeOver`):
  while the browser decides a file's name and place (before any save dialog), the extension asks the
  app with `/api/ext/download/check` whether it wants it. If not (or the app is closed), the browser
  carries on as if nothing happened. If yes, the browser's download is cancelled before it starts,
  no save dialog appears, and the app shows its confirmation window (`/api/ext/download` →
  `external` event). Nothing is paused and no file is downloaded twice.
  Answers to forms (POST) stay in the browser, because PDM can only repeat a download with GET.
  Firefox has no such question: there the download is cancelled as soon as PDM wants it (`onCreated`).
- **Multi-connection switch:** each download has its own setting (`Download.Single`). Off by default
  for YouTube (it slows multiple connections down), otherwise it follows Preferences → Speed
  (`SegmentedDefault`).
- The same link is not added twice while an unfinished copy is in the list (for videos: same type
  and quality).
- **Blank-window protection** (`cmd/app/main.go`): when the window hides to the tray, WebView2 stops
  drawing (`SetVisible(false)`) and starts again when shown. If a WebView2 process crashes
  (`ProcessFailedHandler`) the page reloads; if the browser process is gone the app restarts itself
  with `--relaunch`. Each time the window opens, `checkAlive` makes sure the interface is connected.
- **Scheduler:** downloads left to the scheduler (`Download.Scheduled`) only run in the chosen hours;
  when the time is up they pause and continue in the next window.
- **When done:** the status-bar button. When everything has finished, a cancellable 60-second
  countdown appears. Deliberately not saved: after a restart it is back to "nothing".
- **Clipboard:** a copied link to a video page of a known site, or to a file, shows a "Download this?"
  notification (`internal/win/power.go` → `WatchClipboard`).

## Renaming (Hızlı İndir → PDM)

Up to 1.0.8 the app was **Hızlı İndir** (`HizliIndir.exe`, data in `%LOCALAPPDATA%\HizliIndir`,
`hizliindir://` links). From 1.1.0:

- The installer finds the old installation (`win.RemoveLegacy`), closes it politely (it still
  understands the old key header), and removes its program folder, shortcuts, `Run` entry,
  `hizliindir://` protocol and magnet/.torrent registration (magnet links go back to their previous
  owner). It shows itself as an **update**.
- The old **data folder is kept and used** (`core.DefaultDataDir`): the browsers load the unpacked
  extension from its `eklenti` subfolder, so moving it would break the extension. New installations
  use `%LOCALAPPDATA%\PDM`. The subfolder names inside (`eklenti`, `cerez`, `izle`, `torrents`) are
  kept for the same reason.
- On start, the app rewrites the extension files in place; the browser picks up the new (PDM)
  extension after a restart or a click on its reload icon. Until then the server still accepts the
  old `X-HZ-Key` header.

## Common changes

- **New version:** raise `AppVersion` in `internal/core/types.go`, run `build.bat`. The extension's
  `manifest.json` version is set to the same at install time. The installer installs over the old
  version as an "Update"; settings and the list are kept.
- **Colours / theme:** the `:root` (dark) and `html.light` variables at the top of `ui/app.css` are
  the default (Ocean) look. To add a palette, add a line to `Palettes` in `internal/core/theme.go`;
  the interface and the extension pick it up.
- **New setting:** a field in the `Settings` struct in `types.go` + `DefaultSettings`; in `ui/app.js`
  add an `opt(...)` line to the right tab in `openPrefs`. `sw('fieldName')` adds a switch that saves
  itself.
- **yt-dlp options:** `runner.go` → `ytdlpArgs`.
- **New browser:** `internal/win/browsers.go` → `browserDefs`; colour/letter in `ui/app.js` →
  `BROWSER_STYLE`.
- **Automatic extension install:** `internal/win/extauto.ps1` (which buttons to press in the browser;
  the names of the buttons in other languages are in `$devRx` and `$loadRx`). Chromium browsers ignore
  `chrome://` addresses on the command line, so `extauto.go` types the address into the address bar.
- **Dragging the extension into the browser:** `internal/win/dragext.go`. The page's `dragstart` calls
  `POST /api/ext/drag`, and the app starts a native drag of the extension's folder on the window's
  thread. The extensions page accepts folders only while Developer mode is on;
  `PrepareExtensionPage` switches it on.
- **Texts and translations:** English is the source everywhere. In the interface, every text goes
  through `t('…')` with an entry in `TR` (`ui/i18n.js`); messages that come from the engine have their
  entries in `TR_ENGINE`, palettes in `PALETTE_NAMES` (`app.js`). Turkish: `ui/i18n.js` (interface),
  `internal/core/i18n.go` (tray, notifications, installer), `extension/_locales/` (extension).
- **The button on videos:** `extension/content.js` (style, size, default position: `spot()`). After
  changing it, press PDM's **reload** (↻) icon on the browser's extensions page.

## Publishing a release (automatic updates)

Installed copies of PDM (1.2.0 and later) look at the **latest release** of
`mehmetonurlu/personal-download-manager` on GitHub 20 seconds after they start and then every
**15 minutes** (Preferences → About → *Check for updates automatically*; the tray menu and the
*Check for updates* button check at once). When the release is newer than the running version,
its `PDM-Setup.exe` is downloaded in the background into `update\` in the data folder and checked
(size, `MZ` header and the SHA-256 GitHub lists for the asset). The user then sees a banner:
**Restart and update** runs the installer with `--update --dir <install folder>`; it waits for PDM
to close (the list is saved, running downloads stop), installs with the current options (desktop
icon, start with Windows) without asking anything, and starts PDM again with `--updated`.
Unfinished downloads resume by themselves.

To publish a version:

1. Raise `AppVersion` in `internal/core/types.go` (e.g. `1.2.1`) and run `build.bat`.
2. On GitHub: **Releases → Draft a new release**. Tag: **`v1.2.1`** (the same number, `v` in
   front is fine). Title and notes are free; the notes appear in the app under *What's new*.
3. Attach **`dist\PDM-Setup.exe`** with exactly that name (the name the app looks for).
   Other files (a source zip…) may be attached too.
4. Publish. Drafts and pre-releases are ignored, so you can prepare a release safely.

Within 15 minutes every running PDM shows "PDM 1.2.1 is ready to install". A copy that is not
the installed one (`dev\PDM.exe`) does not install updates. GitHub allows 60 unauthenticated
API calls an hour per IP; PDM sends `If-None-Match`, so unchanged answers don't count.

## Code signing (SignPath)

The installer is to be signed through SignPath Foundation's free open-source program (see
`CODE_SIGNING.md`). Only builds made by the **Build** workflow (`.github/workflows/build.yml`) can be
signed, so a signed release goes like this:

1. Raise `AppVersion`, commit, push, then push the tag (`git tag v1.2.2 && git push origin v1.2.2`).
2. The workflow tests and builds `PDM-Setup.exe` and sends it to SignPath.
3. Approve the signing request on app.signpath.io (you get an email).
4. Download **PDM-Setup-signed** from the workflow run (Actions → Build → the run → Artifacts),
   unzip it and attach `PDM-Setup.exe` to the release by hand.

Signing switches on when the repository has the variable `SIGNPATH_ORGANIZATION_ID` and the secret
`SIGNPATH_API_TOKEN` (Settings → Secrets and variables → Actions). The SignPath project slug is
`personal-download-manager` and the signing policy slug `release-signing`.

## Changes in third_party

- `go-webview2/webview.go`: `CloseHandler` (hide to tray on close), `WindowOptions.Hidden` (start
  hidden), an `ExtraWndProc` hook, `FullScreenHandler` (the page asked for full screen); status bar
  and zoom turned off.
- `go-webview2/pkg/edge`: the `ContainsFullScreenElementChanged` event
  (`ICoreWebView2ContainsFullScreenElementChangedEventHandler.go`, `Chromium.FullScreenCallback`).
- `rsrc/rsrc/rsrc.go`: a small addition to embed version information (`ExtraResources`).
- `sys/`: only the Windows packages of golang.org/x/sys that are used.

## Notes

- The exe files are not code-signed, so Windows SmartScreen warns on first run ("More info → Run anyway").
- DRM-protected platforms (Netflix, Disney+, Prime Video…) are not supported.

- `.github/workflows/test.yml` also updates the last release to the new version on a real Windows, and
  `extension.yml` installs the extension into a real Chrome and Edge. Look at both before a release.
- The Windows glue has tests that also run in Wine; the commands are at the top of
  `internal/win/glue_windows_test.go`.

## Release notes

### 1.3.0
- **Lost connections:** a download no longer loses its progress when the connection is gone for a
  minute. It waits and goes on by itself; *Try now* does not wait.
- Fixed: a sign-in or "link expired" page could be saved as the finished file and replace the progress.
- Fixed: endless restarts with servers that give one file different ETags.
- Fixed: links that redirect to a signed address could not be resumed after it had expired.
- **Browser extension:** the automatic installation finds the extensions page again (browsers ignore
  its address on the command line). If it still does not work, PDM shows a tile to **drag onto the
  browser**, with the extensions page next to it and Developer mode already on.
- Fixed: the window that sometimes stayed blank after a start or an update. Windows took the Alt key
  PDM presses to come to the front for "open the window's menu" and waited for a choice.
- **Several links at once**, **Check file** (SHA-256, SHA-1, MD5) and **proxy** settings (Windows, none,
  own HTTP or SOCKS5 proxy).
- **Turkish** interface, installer, notifications and extension (Preferences → General → Language).
- **Firefox** version of the extension, ready for Mozilla's add-on site (`cmd/mkext`), and pairing for
  extensions installed from an add-on site.
- **Security:** web pages cannot show PDM in a frame; downloaded files are marked as coming from the
  internet; yt-dlp, aria2, FFmpeg and Deno are checked against their published SHA-256.
- yt-dlp is kept up to date while PDM runs, not only when it starts.
- Keyboard and screen reader support in the interface.

### 1.2.2
- **Torrents:** a magnet link could stay on "Getting torrent information…" until the time-out
  although the information had long arrived (pressing Cancel and adding it again showed it at once).
  The link was being read twice at the same time (pasted twice, Enter after pasting, the browser and
  Windows both handing it over); peers drop a second connection from the same client, so the second
  lookup, the one the window waited for, never got anything. Now every request for the same torrent
  shares one lookup, the window never starts a second one for the same link, and Cancel (or another
  link) stops the lookup. The waiting message shows the seconds passed.
- **Player:** full screen now really fills the screen. WebView2 only made the video fill the window;
  PDM now handles WebView2's full-screen event and makes the window cover the whole monitor.
  Esc leaves full screen without closing the player; the button shows whether you are in full screen.

### 1.2.1
- **License:** PDM moved from MIT to **GPL-3.0** with additional terms (see `NOTICE.md`): forks
  must keep the author credit, must be marked as modified and must use another name and logo.
  The About window and the exe's file properties show the copyright and the license.

### 1.2.0
- **Automatic updates:** PDM checks GitHub for a new version every 15 minutes, downloads it in the
  background and shows **Restart and update**. Check by hand in Preferences → About or from the tray
  menu. The installer has a silent update mode (`--update`) and starts PDM again by itself.
- Tray menu: *Check for updates*; "New download…" was still in Turkish.

### 1.1.0
- **New name:** Hızlı İndir is now **Personal Download Manager (PDM)**. The installer replaces the old
  installation and keeps your settings, download list and browser extension (see "Renaming").
- **English interface:** the app, the installer and the browser extension are now in English.
- **PDM engine** (`internal/httpdl`): plain files no longer go through aria2. Data is written straight
  into one file, a connection that finishes early takes over half of the slowest remaining piece,
  **auto boost** adds connections while that keeps the download getting faster, responses are checked
  strictly and refused files (403/404…) stop at once. Speed limits change instantly. aria2 stays as the
  fallback. New setting: Preferences → Speed → **Auto boost**.
- **Change link…** (right-click a paused or failed file download): give it a new URL (an expired link,
  a faster mirror) and keep what is already downloaded.
- **FTP:** `ftp://` links can be added (downloaded by aria2).
- A file that changed on the server while a download was paused is detected and downloaded again
  from the beginning instead of producing a broken file.
- Default subtitle language is now English (change it in Preferences → General).

### 1.0.8
- **Cookies are kept:** cookie files older than 24 hours are only deleted if no download in the list
  uses them (`cleanStaleCookies`). Before, a sign-in download resumed days later could fail with 403.
- **Safe saving:** `Save` runs one at a time (`saveMu`); the periodic save and the save on exit /
  "When done: shut down" can no longer write the same `.tmp` file together. Files are `Sync`ed before
  being moved into place; an unreadable `downloads.json` / `settings.json` is kept as
  `*.broken-<time>.bak` before being replaced.
- **No duplicates:** `Add` checks for a duplicate again under the same lock as adding.
- **Security:** `hizliindir://` links always open the New download window even with "Quick add" on;
  `/api/stream`, `/api/play` and `/api/subs` send `X-Content-Type-Options: nosniff` and
  `Content-Security-Policy: sandbox`, so a downloaded `.html`/`.svg` cannot run as a page on the app's
  address.

### 1.0.7
- **Automatic extension install:** Preferences → Browser extensions → **Install extension** opens the
  browser's extensions page, turns on **Developer mode**, clicks **Load unpacked** and picks the folder
  itself (Windows UI Automation). If that fails, the 4-step guide appears with the reason.
- Fixed: a **second video with the same name** showed "Completed" without downloading; it now gets its
  own file ("Video (1).mp4").
- Fixed: the **When done** countdown stops when a new download (or the player) starts and starts again
  later; it also starts when the last download fails.
- Fixed: **yt-dlp updates** no longer wait for running downloads or block the queue.
- Fixed: **Play** on a torrent no longer leaves it in "watch order" forever; "Just watch" files are
  not deleted while an external player is still reading them.
- Analysis cancelled or timed out also stops yt-dlp's child process; the scheduler no longer restarts
  scheduled downloads when switched off with the window open; several torrent fixes.

### 1.0.6
- **Per-download speed limit** (right-click → Speed limit); torrents change instantly.
- The global speed limit also applies to torrents.
- **Add trackers…** for torrents, including a one-click list of public trackers.
- **Statistics** for finished downloads: download time, average and top speed, merging time, pauses.

### 1.0.5
- **Torrents:** magnet links, .torrent links and files (pick, drag and drop, or double-click).
  Choose files. Never shares.
- **Watch:** "Just watch", "Watch and download", "Just download" for torrents with video.
- **Player** inside the app; MKV, AC-3/DTS and HEVC are converted on the fly by FFmpeg. Audio and
  subtitle choice, full screen, keyboard shortcuts, "External player".

### 1.0.4
- Fixed the window that sometimes stayed blank when opened from the tray.
- Security: state-changing endpoints are POST only; extension key; foreign extensions cannot send
  commands.
- Extension: icon-only button at the top centre of videos, draggable, **Alt+D**, theme colours.
- New: Appearance tab (8 palettes + your own colour, dark/light), Scheduler, When done, clipboard
  links, subtitle downloads, credits in About.
