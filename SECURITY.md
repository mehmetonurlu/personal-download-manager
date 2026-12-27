# Security policy

## Supported versions

Only the [latest release](https://github.com/mehmetonurlu/personal-download-manager/releases/latest) gets
security fixes. PDM updates itself unless this was switched off in Preferences → About.

## Reporting a problem

Please do not describe the problem in a public issue. On GitHub, open the repository's **Security** tab
and choose **Report a vulnerability**. If that button is not there, open an issue that only says that you
have found a security problem, without any details, and you will be contacted.

Useful in a report: the PDM version, what an attacker can do, and the steps to show it. You will get an
answer as soon as possible; please allow time for a fixed release before publishing the details.

## What counts

- Web pages, other browser extensions or other computers that can control PDM or read its data
  (its server on `127.0.0.1`, `pdm://` links, the pairing of the extension).
- Files written outside the download folder, by a download name or a torrent.
- Weaknesses in how PDM updates itself or installs its tools.

How PDM protects these is described under "How it works" in [DEVELOPMENT.md](DEVELOPMENT.md). Problems in
yt-dlp, aria2, FFmpeg or Deno are best reported to those projects.
