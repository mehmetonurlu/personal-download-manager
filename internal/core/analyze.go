package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

type QualityOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Badge string `json:"badge,omitempty"`
	Size  int64  `json:"size"`
}

type Analysis struct {
	Kind        string          `json:"kind"` // media | playlist | file
	URL         string          `json:"url"`
	Title       string          `json:"title"`
	Thumbnail   string          `json:"thumbnail,omitempty"`
	Site        string          `json:"site,omitempty"`
	Uploader    string          `json:"uploader,omitempty"`
	Duration    float64         `json:"duration,omitempty"`
	IsLive      bool            `json:"isLive,omitempty"`
	Qualities   []QualityOption `json:"qualities,omitempty"`
	AudioSize   int64           `json:"audioSize,omitempty"`
	InPlaylist  bool            `json:"inPlaylist,omitempty"`
	Count       int             `json:"count,omitempty"`
	Entries     []string        `json:"entries,omitempty"`
	FileName    string          `json:"fileName,omitempty"`
	Size        int64           `json:"size,omitempty"`
	ContentType string          `json:"contentType,omitempty"`
	CookieID    string          `json:"cookieId,omitempty"`
	TorrentID   string          `json:"torrentId,omitempty"`
	Files       []TorFile       `json:"files,omitempty"`
}

type ytFormat struct {
	FormatID       string  `json:"format_id"`
	Vcodec         string  `json:"vcodec"`
	Acodec         string  `json:"acodec"`
	Width          float64 `json:"width"`
	Height         float64 `json:"height"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
	Tbr            float64 `json:"tbr"`
	Abr            float64 `json:"abr"`
	Protocol       string  `json:"protocol"`
}

type ytInfo struct {
	Type          string     `json:"_type"`
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Thumbnail     string     `json:"thumbnail"`
	WebpageURL    string     `json:"webpage_url"`
	ExtractorKey  string     `json:"extractor_key"`
	Extractor     string     `json:"extractor"`
	Uploader      string     `json:"uploader"`
	Duration      float64    `json:"duration"`
	IsLive        bool       `json:"is_live"`
	Formats       []ytFormat `json:"formats"`
	Vcodec        string     `json:"vcodec"`
	Height        float64    `json:"height"`
	Width         float64    `json:"width"`
	Filesize      float64    `json:"filesize"`
	FilesizeApprx float64    `json:"filesize_approx"`
	PlaylistCount int        `json:"playlist_count"`
	Entries       []struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	} `json:"entries"`
	Thumbnails []struct {
		URL string `json:"url"`
	} `json:"thumbnails"`
}

var directExts = map[string]bool{
	".zip": true, ".rar": true, ".7z": true, ".exe": true, ".msi": true, ".iso": true, ".pdf": true,
	".apk": true, ".dmg": true, ".tar": true, ".gz": true, ".xz": true, ".bz2": true, ".docx": true,
	".xlsx": true, ".pptx": true, ".doc": true, ".xls": true, ".ppt": true, ".txt": true, ".csv": true,
	".blend": true, ".fbx": true, ".obj": true, ".stl": true, ".psd": true, ".jpg": true, ".jpeg": true,
	".png": true, ".gif": true, ".webp": true, ".torrent": true, ".bin": true, ".img": true, ".epub": true,
}

func isYouTube(u string) bool {
	pu, err := url.Parse(u)
	if err != nil {
		return false
	}
	h := strings.ToLower(pu.Hostname())
	return strings.HasSuffix(h, "youtube.com") || h == "youtu.be" || strings.HasSuffix(h, "youtube-nocookie.com")
}

func hasPlaylistParam(u string) bool {
	pu, err := url.Parse(u)
	if err != nil {
		return false
	}
	return pu.Query().Get("list") != "" && (pu.Query().Get("v") != "" || strings.Contains(pu.Path, "/watch"))
}

// Analyze inspects a URL with yt-dlp (or a HEAD request for plain files).
func (m *Manager) Analyze(ctx context.Context, rawURL string, playlist bool, cookieID string) (*Analysis, error) {
	rawURL = strings.TrimSpace(rawURL)
	if IsTorrentLink(rawURL) {
		return m.AnalyzeTorrent(ctx, rawURL, cookieID)
	}
	pu, err := url.Parse(rawURL)
	if err == nil && pu.Scheme == "ftp" && pu.Host != "" {
		return ftpAnalysis(pu), nil
	}
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") || pu.Host == "" {
		return nil, errors.New("Enter a valid link (http, https or ftp).")
	}
	ext := strings.ToLower(path.Ext(pu.Path))
	if directExts[ext] {
		return probeFile(ctx, rawURL)
	}
	if !fileExists(m.comps.Tools().YtDlp()) {
		return nil, errors.New("yt-dlp is not installed. Install it in Preferences > Components.")
	}
	cookieFile := ""
	if cookieID != "" && !isYouTube(rawURL) {
		cookieFile = m.cookiePath(cookieID)
	}
	info, stderr, err := m.runInfo(ctx, rawURL, playlist, cookieFile)
	if err != nil && cookieID != "" && cookieFile == "" {
		low := strings.ToLower(stderr)
		if strings.Contains(low, "sign in") || strings.Contains(low, "login") || strings.Contains(low, "age") {
			cookieFile = m.cookiePath(cookieID)
			info, stderr, err = m.runInfo(ctx, rawURL, playlist, cookieFile)
		}
	}
	if err != nil {
		if strings.Contains(stderr, "Unsupported URL") || strings.Contains(stderr, "No video formats found") {
			a, perr := probeFile(ctx, rawURL)
			if perr == nil && !strings.Contains(a.ContentType, "text/html") {
				return a, nil
			}
			return nil, errors.New("No downloadable video was found on this page.")
		}
		msg := lastErrorLine(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(FriendlyError(msg))
	}

	a := &Analysis{
		URL:       firstNonEmpty(info.WebpageURL, rawURL),
		Title:     info.Title,
		Thumbnail: info.Thumbnail,
		Site:      firstNonEmpty(info.ExtractorKey, info.Extractor),
		Uploader:  info.Uploader,
		Duration:  info.Duration,
		IsLive:    info.IsLive,
		CookieID:  cookieID,
	}
	if a.Thumbnail == "" && len(info.Thumbnails) > 0 {
		a.Thumbnail = info.Thumbnails[len(info.Thumbnails)-1].URL
	}
	if strings.EqualFold(a.Site, "Generic") || strings.EqualFold(a.Site, "HTML5MediaEmbed") {
		a.Site = pu.Hostname()
	}
	if info.Type == "playlist" || info.Type == "multi_video" {
		a.Kind = "playlist"
		a.URL = rawURL
		a.Count = info.PlaylistCount
		if a.Count == 0 {
			a.Count = len(info.Entries)
		}
		for i, e := range info.Entries {
			if i >= 200 {
				break
			}
			a.Entries = append(a.Entries, firstNonEmpty(e.Title, e.URL))
		}
		return a, nil
	}
	a.Kind = "media"
	a.InPlaylist = !playlist && hasPlaylistParam(rawURL)
	a.Qualities, a.AudioSize = qualityOptions(info)
	return a, nil
}

func (m *Manager) runInfo(ctx context.Context, rawURL string, playlist bool, cookieFile string) (*ytInfo, string, error) {
	t := m.comps.Tools()
	args := []string{"-J", "--flat-playlist", "--no-warnings", "--encoding", "utf-8"}
	if playlist {
		args = append(args, "--yes-playlist")
	} else {
		args = append(args, "--no-playlist")
	}
	if fileExists(t.Deno()) {
		args = append(args, "--js-runtimes", "deno:"+t.Deno())
	}
	if cookieFile != "" {
		args = append(args, "--cookies", cookieFile)
	}
	if p, set := childProxy(rawURL); set {
		args = append(args, "--proxy", p)
	}
	args = append(args, "--", rawURL)
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	cmd := execCommand(ctx, t.YtDlp(), args...)
	cmd.Env = m.childEnv()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, errb.String(), errors.New("Analysis timed out.")
	}
	if err != nil {
		return nil, errb.String(), err
	}
	var info ytInfo
	if jerr := json.Unmarshal(out.Bytes(), &info); jerr != nil {
		return nil, errb.String(), fmt.Errorf("could not read yt-dlp output: %v", jerr)
	}
	return &info, errb.String(), nil
}

func lastErrorLine(stderr string) string {
	lines := strings.Split(stderr, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if strings.HasPrefix(l, "ERROR:") {
			return strings.TrimSpace(strings.TrimPrefix(l, "ERROR:"))
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func fsize(f ytFormat) int64 {
	if f.Filesize > 0 {
		return int64(f.Filesize)
	}
	return int64(f.FilesizeApprox)
}

// fsizeEst falls back to bitrate × duration when the site gives no size.
func fsizeEst(f ytFormat, dur float64) int64 {
	if s := fsize(f); s > 0 {
		return s
	}
	br := f.Tbr
	if br <= 0 {
		br = f.Abr
	}
	if br > 0 && dur > 0 {
		return int64(br * 1000 / 8 * dur)
	}
	return 0
}

func resOf(w, h float64) int {
	if w > 0 && h > 0 && w < h {
		return int(w)
	}
	return int(h)
}

var resBadges = map[int]string{2160: "4K", 1440: "2K", 1080: "Full HD", 720: "HD"}

func qualityOptions(info *ytInfo) ([]QualityOption, int64) {
	dur := info.Duration
	var bestAudio int64
	var bestAbr float64
	for _, f := range info.Formats {
		if f.Vcodec == "none" && f.Acodec != "none" && f.Acodec != "" {
			if f.Abr >= bestAbr {
				bestAbr = f.Abr
				if s := fsizeEst(f, dur); s > 0 {
					bestAudio = s
				}
			}
		}
	}
	type pick struct {
		size     int64
		tbr      float64
		combined bool
	}
	byRes := map[int]pick{}
	for _, f := range info.Formats {
		if f.Vcodec == "none" || f.Height <= 0 {
			continue
		}
		if strings.HasPrefix(f.Protocol, "mhtml") {
			continue
		}
		r := resOf(f.Width, f.Height)
		if r <= 0 {
			continue
		}
		cur, ok := byRes[r]
		combined := f.Acodec != "none" && f.Acodec != ""
		if !ok || f.Tbr > cur.tbr {
			byRes[r] = pick{fsizeEst(f, dur), f.Tbr, combined}
		}
	}
	if len(byRes) == 0 && info.Height > 0 {
		byRes[resOf(info.Width, info.Height)] = pick{size: int64(info.Filesize + info.FilesizeApprx), combined: true}
	}
	var resList []int
	for r := range byRes {
		resList = append(resList, r)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(resList)))
	var opts []QualityOption
	seen := map[string]bool{}
	for _, r := range resList {
		std := standardRes(r)
		id := fmt.Sprint(std)
		if seen[id] {
			continue
		}
		seen[id] = true
		p := byRes[r]
		size := p.size
		if !p.combined && size > 0 && bestAudio > 0 {
			size += bestAudio
		}
		opts = append(opts, QualityOption{ID: id, Label: fmt.Sprintf("%dp", std), Badge: resBadges[std], Size: size})
	}
	return opts, bestAudio
}

func standardRes(r int) int {
	std := []int{4320, 2160, 1440, 1080, 720, 480, 360, 240, 144}
	for _, s := range std {
		if r >= s-s/12 {
			return s
		}
	}
	return r
}

// probeFile asks the server about a plain file (name, size, type).
func probeFile(ctx context.Context, rawURL string) (*Analysis, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Range", "bytes=0-0")
	resp, err := plainClient.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach the server: " + err.Error())
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("The server returned an error (HTTP %d).", resp.StatusCode)
	}
	// the link itself is kept, not the address it redirects to: that one is often signed and
	// expires, and a download resumed the next day would fail
	a := &Analysis{Kind: "file", URL: rawURL, ContentType: resp.Header.Get("Content-Type")}
	if cr := resp.Header.Get("Content-Range"); cr != "" {
		if i := strings.LastIndex(cr, "/"); i >= 0 {
			fmt.Sscan(cr[i+1:], &a.Size)
		}
	} else if resp.ContentLength > 1 {
		a.Size = resp.ContentLength
	}
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			a.FileName = params["filename"]
		}
	}
	if a.FileName == "" {
		base := path.Base(resp.Request.URL.Path)
		if dec, err := url.PathUnescape(base); err == nil {
			base = dec
		}
		if base == "/" || base == "." || base == "" {
			base = "download"
		}
		a.FileName = base
	}
	a.FileName = SanitizeFileName(a.FileName)
	a.Title = a.FileName
	a.Site = resp.Request.URL.Hostname()
	return a, nil
}

// writeNetscapeCookies stores extension cookies in the format yt-dlp reads.
func writeNetscapeCookies(p string, cookies []ExtCookie) error {
	var b strings.Builder
	b.WriteString("# Netscape HTTP Cookie File\n")
	for _, c := range cookies {
		domain := c.Domain
		incl := "TRUE"
		if c.HostOnly {
			incl = "FALSE"
			domain = strings.TrimPrefix(domain, ".")
		} else if !strings.HasPrefix(domain, ".") {
			domain = "." + domain
		}
		sec := "FALSE"
		if c.Secure {
			sec = "TRUE"
		}
		exp := int64(c.ExpirationDate)
		if exp == 0 {
			exp = time.Now().Add(24 * time.Hour).Unix()
		}
		p := c.Path
		if p == "" {
			p = "/"
		}
		if strings.ContainsAny(c.Name+c.Value, "\t\n") {
			continue
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%d\t%s\t%s\n", domain, incl, p, sec, exp, c.Name, c.Value)
	}
	return os.WriteFile(p, []byte(b.String()), 0o600)
}

// ftpAnalysis describes an ftp:// file (downloaded by aria2). The size is learned while downloading.
func ftpAnalysis(pu *url.URL) *Analysis {
	base := path.Base(pu.Path)
	if dec, err := url.PathUnescape(base); err == nil {
		base = dec
	}
	if base == "/" || base == "." || base == "" {
		base = "download"
	}
	name := SanitizeFileName(base)
	return &Analysis{Kind: "file", URL: pu.String(), FileName: name, Title: name, Site: pu.Hostname()}
}
