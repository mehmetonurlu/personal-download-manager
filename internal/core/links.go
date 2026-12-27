package core

import (
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// mediaHosts are sites whose links usually point at a downloadable video or song.
// Only links of these sites (or links to files) trigger the clipboard question,
// so copying an ordinary web address never bothers the user.
var mediaHosts = []struct {
	host  string
	paths []string // the link must contain one of these (empty: any path but "/")
}{
	{"youtube.com", []string{"/watch", "/shorts/", "/live/", "/playlist", "/embed/"}},
	{"youtu.be", nil},
	{"instagram.com", []string{"/p/", "/reel/", "/reels/", "/tv/", "/stories/"}},
	{"tiktok.com", []string{"/video/", "/t/", "/photo/"}},
	{"vm.tiktok.com", nil},
	{"twitter.com", []string{"/status/"}},
	{"x.com", []string{"/status/"}},
	{"facebook.com", []string{"/watch", "/videos/", "/reel/", "/share/v/", "/share/r/"}},
	{"fb.watch", nil},
	{"vimeo.com", nil},
	{"dailymotion.com", []string{"/video/"}},
	{"dai.ly", nil},
	{"twitch.tv", []string{"/videos/", "/clip/"}},
	{"clips.twitch.tv", nil},
	{"reddit.com", []string{"/comments/"}},
	{"v.redd.it", nil},
	{"soundcloud.com", nil},
	{"kick.com", []string{"/videos/", "/clips/", "?clip="}},
	{"pinterest.com", []string{"/pin/"}},
	{"pin.it", nil},
	{"bilibili.com", []string{"/video/"}},
	{"ok.ru", []string{"/video/"}},
	{"vk.com", []string{"/video", "/clip"}},
	{"rumble.com", nil},
	{"streamable.com", nil},
	{"puhutv.com", nil},
	{"blutv.com", nil},
}

var mediaFileExts = map[string]bool{
	".mp4": true, ".mkv": true, ".webm": true, ".mov": true, ".avi": true, ".m4v": true, ".flv": true,
	".mp3": true, ".m4a": true, ".flac": true, ".wav": true, ".ogg": true, ".opus": true, ".m3u8": true,
}

// LooksDownloadable decides whether copied text is a link worth offering to download.
func LooksDownloadable(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if len(text) > 2048 || strings.ContainsAny(text, " \t\r\n") {
		return "", false
	}
	u, err := url.Parse(text)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	h = strings.TrimPrefix(h, "m.")
	if h == "127.0.0.1" || h == "localhost" {
		return "", false
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if directExts[ext] || mediaFileExts[ext] {
		if !imageExt(ext) { // copying image links is common and rarely means "download"
			return u.String(), true
		}
	}
	if isMediaPage(u) {
		return u.String(), true
	}
	return "", false
}

// isMediaPage tells whether u is a video or song page of a site in mediaHosts.
func isMediaPage(u *url.URL) bool {
	h := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), "m.")
	full := u.Path + "?" + u.RawQuery
	for _, m := range mediaHosts {
		if h != m.host && !strings.HasSuffix(h, "."+m.host) {
			continue
		}
		if len(m.paths) == 0 {
			if u.Path != "" && u.Path != "/" {
				return true
			}
			continue
		}
		for _, p := range m.paths {
			if strings.Contains(full, p) {
				return true
			}
		}
	}
	return false
}

func imageExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".ico", ".avif":
		return true
	}
	return false
}

var manifestVersionRe = regexp.MustCompile(`"version"\s*:\s*"[^"]*"`)

// setManifestVersion writes the program's version into the extension's manifest.json.
func setManifestVersion(b []byte) []byte {
	var probe map[string]interface{}
	if json.Unmarshal(b, &probe) != nil {
		return b
	}
	done := false
	return manifestVersionRe.ReplaceAllFunc(b, func(m []byte) []byte {
		if done {
			return m
		}
		done = true
		return []byte(`"version": "` + AppVersion + `"`)
	})
}
