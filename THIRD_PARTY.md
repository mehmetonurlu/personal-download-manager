# Third-party components

PDM's own code is licensed under [GPL-3.0](LICENSE) with the additional terms in [NOTICE.md](NOTICE.md). The components below come with their own licenses.

## Go libraries included with the source (`third_party/`)

| Component | License | Source | Note |
|---|---|---|---|
| go-webview2 | MIT | <https://github.com/jchv/go-webview2> | With small changes (see DEVELOPMENT.md) |
| go-winloader | ISC | <https://github.com/jchv/go-winloader> | |
| rsrc | MIT | <https://github.com/akavel/rsrc> | Small addition for version information |
| golang.org/x/sys | BSD-3-Clause | <https://go.googlesource.com/sys> | Only the Windows packages that are used |

The full license text of each is in its own folder (`LICENSE`, `LICENSE.md`, `LICENSE.txt`).

## External tools the app uses

These run as separate programs and are not part of PDM's code. The installer carries yt-dlp and aria2; FFmpeg and Deno are downloaded from their official locations when needed.

| Tool | License | Source code |
|---|---|---|
| yt-dlp | Unlicense | <https://github.com/yt-dlp/yt-dlp> |
| aria2 1.37.0 | GPL-2.0-or-later | <https://github.com/aria2/aria2/releases/tag/release-1.37.0> |
| FFmpeg (yt-dlp/FFmpeg-Builds, GPL build) | GPL-3.0 | <https://github.com/yt-dlp/FFmpeg-Builds> · <https://ffmpeg.org/download.html> |
| Deno | MIT | <https://github.com/denoland/deno> |
| Microsoft Edge WebView2 Runtime | Microsoft software license | Comes with Windows 10/11 |

aria2 and FFmpeg are GPL licensed: the source code of the binaries carried or downloaded is available at the addresses above.

## Acknowledgements

The download techniques of the PDM engine (`internal/httpdl`) — writing in place without merging, work stealing between connections, open-ended range requests, auto boost and strict range checks — follow those of [Ghost Downloader 3](https://github.com/XiaoYouChR/Ghost-Downloader-3) by XiaoYouChR (GPL-3.0). PDM's engine was written independently in Go and contains none of its code.
