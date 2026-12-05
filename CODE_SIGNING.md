# Code signing policy

PDM's Windows installer (`PDM-Setup.exe`) is going to be signed through the free open-source
program of SignPath Foundation. The application has not been approved yet; until it is,
releases are not signed.

Once the application is approved: **Free code signing provided by [SignPath.io](https://about.signpath.io),
certificate by [SignPath Foundation](https://signpath.org).**

## What is signed

- Only files built from this repository's source code are signed.
- Every signed file is built automatically by the **Build** workflow
  ([`.github/workflows/build.yml`](.github/workflows/build.yml)) on GitHub Actions. Nothing built on
  a personal computer is signed.
- Each signing request is approved by hand before it is signed.
- The installer carries two upstream tools, unchanged and as published by their authors:
  [yt-dlp](https://github.com/yt-dlp/yt-dlp) and [aria2](https://github.com/aria2/aria2). They are
  not signed with PDM's certificate. See [THIRD_PARTY.md](THIRD_PARTY.md).

## Team roles

| Role | Members |
|---|---|
| Committers and reviewers | [Mehmet Onurlu (@mehmetonurlu)](https://github.com/mehmetonurlu) |
| Approvers | [Mehmet Onurlu (@mehmetonurlu)](https://github.com/mehmetonurlu) |

Changes from anyone else come in as pull requests and are reviewed before they are merged. All
team members use multi-factor authentication on GitHub and SignPath.

## Privacy policy

PDM does not collect, store or send any personal data or usage statistics. It has no server and
no account. Your settings and download list stay on your computer.

PDM connects to other systems only for these purposes:

- **The sites you download from**, when you start a download.
- **GitHub** (`api.github.com`, `github.com`), to check for and download new versions of PDM
  (can be turned off in Preferences → About) and to update or install its tools (yt-dlp, FFmpeg,
  Deno). See the [GitHub privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement).
- **Torrent trackers and peers**, only when you download a torrent or magnet link. PDM only
  downloads; it does not upload to other peers.
- **Microsoft**, only if the WebView2 Runtime is missing, to download it. See the
  [Microsoft privacy statement](https://privacy.microsoft.com/privacystatement).

The browser extension talks only to PDM on your own computer (`127.0.0.1`). It does not send
anything anywhere else.

Questions about this policy: open an [issue](https://github.com/mehmetonurlu/personal-download-manager/issues).
