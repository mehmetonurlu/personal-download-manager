package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const progressPrefix = "HZ|"

func outputTemplate(d *Download) string {
	if d.Playlist {
		return "%(playlist_title,playlist_id|Playlist).100B/%(playlist_index|0)03d - %(title).150B.%(ext)s"
	}
	if d.FileName != "" {
		name := strings.ReplaceAll(SanitizeFileName(d.FileName), "%", "%%")
		return name + ".%(ext)s"
	}
	return "%(title).180B.%(ext)s"
}

// ytdlpArgs builds the yt-dlp command line for a media download.
func ytdlpArgs(d *Download, s Settings, t Tools, useAria bool, cookieFile string) []string {
	conns := clampInt(s.Connections, 1, 16)
	a := []string{
		"--newline", "--no-colors", "--no-quiet", "--progress", "--no-simulate",
		"--encoding", "utf-8",
		"--progress-template", "download:" + progressPrefix +
			"%(progress.status)s|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s|%(progress.fragment_index)s|%(progress.fragment_count)s",
		"--print", "before_dl:HZSZ|%(requested_formats.:.filesize)j|%(requested_formats.:.filesize_approx)j|%(filesize)s|%(filesize_approx)s",
		"--print", "after_move:HZFILE|%(filepath)s",
		"-P", d.Dir,
		"-o", outputTemplate(d),
		"--no-mtime",
		"-N", strconv.Itoa(conns),
		"--retries", "10", "--fragment-retries", "10",
	}
	if d.Playlist {
		a = append(a, "--yes-playlist")
	} else {
		a = append(a, "--no-playlist")
	}
	if fileExists(t.FFmpeg()) {
		a = append(a, "--ffmpeg-location", t.FFmpegDir())
	}
	if fileExists(t.Deno()) {
		a = append(a, "--js-runtimes", "deno:"+t.Deno())
	}
	if lim := effLimitKB(d, s); lim > 0 {
		a = append(a, "-r", fmt.Sprintf("%dK", lim))
	}
	if d.Referer != "" {
		a = append(a, "--referer", d.Referer)
	}
	if cookieFile != "" {
		a = append(a, "--cookies", cookieFile)
	}
	if p, set := childProxy(d.URL); set {
		a = append(a, "--proxy", p) // yt-dlp hands it on to aria2; "" = no proxy
	}
	if useAria {
		a = append(a,
			"--downloader", t.Aria2(),
			"--downloader", "dash,m3u8:native",
			"--downloader-args", fmt.Sprintf("aria2c:-x%d -s%d -k1M", conns, conns),
		)
	}
	switch d.Mode {
	case "audio":
		a = append(a, "-f", "ba/b", "-x", "--audio-format", "mp3", "--audio-quality", "0")
	default:
		sort := []string{}
		if d.Quality != "" && d.Quality != "best" {
			sort = append(sort, "res:"+d.Quality)
		} else {
			sort = append(sort, "res")
		}
		if s.CompatMP4 {
			sort = append(sort, "vcodec:h264", "acodec:aac")
			a = append(a, "--merge-output-format", "mp4")
		} else {
			a = append(a, "--merge-output-format", "mp4/mkv")
		}
		a = append(a, "-f", "bv*+ba/b", "-S", strings.Join(sort, ","))
		if d.Subs && !d.NoSubs {
			// Turkish/English (or the chosen languages): manual subtitles first, YouTube's automatic
			// ones when there are none. Kept as .srt next to the video and also embedded into it.
			a = append(a, "--write-subs", "--write-auto-subs", "--sub-langs", subLangsArg(s.SubLangs),
				"--sub-format", "srt/vtt/best", "--convert-subs", "srt", "--embed-subs")
		}
	}
	url := d.URL
	a = append(a, "--", url)
	return a
}

func aria2DirectArgs(d *Download, s Settings, name, cookieFile string) []string {
	conns := clampInt(s.Connections, 1, 16)
	a := []string{
		"-x", strconv.Itoa(conns), "-s", strconv.Itoa(conns), "-k", "1M",
		"--continue=true", "--file-allocation=none", "--console-log-level=warn",
		"--summary-interval=0", "--show-console-readout=true", "--download-result=hide", "--auto-file-renaming=false",
		"--allow-overwrite=false", "--max-tries=10", "--retry-wait=2",
		"--user-agent=" + firstNonEmpty(d.UserAgent, userAgent),
		"--dir", d.Dir, "--out", name,
	}
	if cookieFile != "" {
		a = append(a, "--load-cookies="+cookieFile)
	}
	if lim := effLimitKB(d, s); lim > 0 {
		a = append(a, fmt.Sprintf("--max-download-limit=%dK", lim))
	}
	if d.Referer != "" {
		a = append(a, "--referer="+d.Referer)
	}
	if p, set := childProxy(d.URL); set {
		a = append(a, "--all-proxy="+p)
	}
	return append(a, "--", d.URL)
}

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

var winBad = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var winReserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true}

// SanitizeFileName makes s safe as a Windows file name: no forbidden characters,
// no reserved device names, at most 180 characters (the extension is kept).
func SanitizeFileName(s string) string {
	s = winBad.ReplaceAllString(s, "_")
	s = strings.TrimSpace(strings.TrimRight(s, ". "))
	if r := []rune(s); len(r) > 180 {
		ext := filepath.Ext(s)
		if n := len([]rune(ext)); n > 0 && n <= 12 {
			s = strings.TrimRight(string(r[:180-n]), ". ") + ext
		} else {
			s = strings.TrimRight(string(r[:180]), ". ")
		}
	}
	if s == "" {
		s = "download"
	}
	base := s
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	if winReserved[strings.ToUpper(strings.TrimSpace(base))] {
		s = "_" + s
	}
	return s
}

var (
	numSuffix = regexp.MustCompile(` \(\d+\)$`)
	fmtSuffix = regexp.MustCompile(`\.f[0-9a-zA-Z_-]+$`) // "name.f137" (one stream before merging)
)

// freeMediaName returns a base name (without extension) next to the existing file p that no
// file in that folder uses yet: "Video" -> "Video (1)", "Video (1)" -> "Video (2)".
func freeMediaName(p string) string {
	dir := filepath.Dir(p)
	base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	base = fmtSuffix.ReplaceAllString(base, "")
	base = numSuffix.ReplaceAllString(base, "")
	used := map[string]bool{}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			n := strings.ToLower(e.Name())
			if i := strings.LastIndexByte(n, '.'); i > 0 {
				n = n[:i]
			}
			used[fmtSuffix.ReplaceAllString(n, "")] = true
		}
	}
	for i := 1; i < 10000; i++ {
		c := fmt.Sprintf("%s (%d)", base, i)
		if !used[strings.ToLower(c)] {
			return c
		}
	}
	return base + " (" + newID()[:6] + ")"
}

// ---------- output parsing ----------

var (
	ariaRe = regexp.MustCompile(`\[#[0-9a-fA-F]+ ([\d.]+[KMGT]?i?B)/([\d.]+[KMGT]?i?B)\((\d+)%\)(?: CN:(\d+))?(?: DL:([\d.]+[KMGT]?i?B))?(?: ETA:([\dhms]+))?\]`)
	itemRe = regexp.MustCompile(`\[download\] Downloading (?:item|video) (\d+) of (\d+)`)
	// compiled once: these run for every progress line
	ariaSizeRe = regexp.MustCompile(`^([\d.]+)([KMGT]?)i?B$`)
	ariaETARe  = regexp.MustCompile(`(\d+)([hms])`)
	sizeMult   = map[string]float64{"": 1, "K": 1 << 10, "M": 1 << 20, "G": 1 << 30, "T": 1 << 40}
)

type progressParser struct {
	phaseSizes []int64
	curDone    int64
	curTotal   int64
	isAria     bool
	destCount  int
	inSubs     bool // a subtitle file is being fetched: its progress is not the video's
	// fresh: a brand new download (not resumed). If yt-dlp then finds the file already
	// there, it is another video with the same name: collided remembers that file.
	fresh    bool
	collided string
}

var subExts = map[string]bool{".vtt": true, ".srt": true, ".ass": true, ".ssa": true, ".ttml": true, ".srv1": true, ".srv2": true, ".srv3": true, ".json3": true, ".lrc": true}

func parseNum(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "NA" || s == "None" || s == "null" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

func parseAriaSize(s string) int64 {
	m := ariaSizeRe.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	return int64(f * sizeMult[m[2]])
}

func parseAriaETA(s string) int {
	m := ariaETARe.FindAllStringSubmatch(s, -1)
	total := 0
	for _, p := range m {
		n, _ := strconv.Atoi(p[1])
		switch p[2] {
		case "h":
			total += n * 3600
		case "m":
			total += n * 60
		default:
			total += n
		}
	}
	return total
}

func parseSizeList(js string) []int64 {
	var arr []interface{}
	if err := json.Unmarshal([]byte(js), &arr); err != nil {
		return nil
	}
	out := make([]int64, len(arr))
	for i, v := range arr {
		if f, ok := v.(float64); ok {
			out[i] = int64(f)
		}
	}
	return out
}

// handleLine updates d from one output line. Returns true when something visible changed.
func (p *progressParser) handleLine(d *Download, line string) (changed bool, logLine string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return false, ""
	}
	switch {
	case strings.HasPrefix(line, progressPrefix):
		f := strings.Split(line[len(progressPrefix):], "|")
		if len(f) < 8 || p.inSubs {
			return false, ""
		}
		done := int64(parseNum(f[1]))
		total := int64(parseNum(f[2]))
		if total == 0 {
			total = int64(parseNum(f[3]))
		}
		if total == 0 {
			// fragment based estimate
			fi, fc := parseNum(f[6]), parseNum(f[7])
			if fi > 0 && fc > 0 && done > 0 {
				total = int64(float64(done) * fc / fi)
			}
		}
		p.curDone, p.curTotal = done, total
		d.Speed = parseNum(f[4])
		d.ETA = int(parseNum(f[5]))
		if f[0] == "finished" {
			p.curDone = p.curTotal
		}
		if d.Status != StDownloading {
			d.Status = StDownloading
		}
		p.recompute(d)
		return true, ""

	case strings.HasPrefix(line, "HZSZ|"):
		f := strings.Split(line[5:], "|")
		if len(f) >= 4 {
			a, b := parseSizeList(f[0]), parseSizeList(f[1])
			n := len(a)
			if len(b) > n {
				n = len(b)
			}
			var sizes []int64
			for i := 0; i < n; i++ {
				var v int64
				if i < len(a) && a[i] > 0 {
					v = a[i]
				} else if i < len(b) {
					v = b[i]
				}
				sizes = append(sizes, v)
			}
			if len(sizes) == 0 {
				v := int64(parseNum(f[2]))
				if v == 0 {
					v = int64(parseNum(f[3]))
				}
				sizes = []int64{v}
			}
			p.phaseSizes = sizes
			d.PhaseCount = len(sizes)
			d.PhaseIndex = 0
			p.destCount = 0
		}
		return true, ""

	case strings.HasPrefix(line, "HZFILE|"):
		d.FilePath = strings.TrimSpace(line[7:])
		fn := d.FilePath
		if i := strings.LastIndexAny(fn, `/\`); i >= 0 {
			fn = fn[i+1:]
		}
		if fn != "" && d.Kind == "media" && !d.Playlist {
			d.Title = strings.TrimSuffix(fn, filepath.Ext(fn))
		}
		return true, ""

	case strings.HasPrefix(line, "[#"):
		m := ariaRe.FindStringSubmatch(line)
		if m == nil {
			return false, ""
		}
		p.isAria = true
		p.curDone = parseAriaSize(m[1])
		p.curTotal = parseAriaSize(m[2])
		if m[4] != "" {
			d.Connections, _ = strconv.Atoi(m[4])
		}
		d.Speed = float64(parseAriaSize(m[5]))
		d.ETA = parseAriaETA(m[6])
		d.Status = StDownloading
		p.recompute(d)
		return true, ""
	}

	// aria2 summary noise
	for _, p := range []string{"***", "===", "---", "FILE:", "Download Results", "gid ", "Status Legend", "(OK)", "(ERR)", "(INPR)"} {
		if strings.HasPrefix(line, p) {
			return false, ""
		}
	}
	// textual yt-dlp lines
	if m := itemRe.FindStringSubmatch(line); m != nil {
		d.ItemIndex, _ = strconv.Atoi(m[1])
		d.ItemCount, _ = strconv.Atoi(m[2])
		d.PhaseIndex, p.destCount = 0, 0
		p.phaseSizes = nil
		p.curDone, p.curTotal = 0, 0
		p.recompute(d)
		return true, line
	}
	if strings.HasPrefix(line, "[download] Destination:") {
		dest := strings.TrimSpace(strings.TrimPrefix(line, "[download] Destination:"))
		d.addTemp(dest)
		if subExts[strings.ToLower(filepath.Ext(dest))] {
			p.inSubs = true
			d.Phase, d.Status = "Downloading subtitles", StDownloading
			return true, line
		}
		p.inSubs = false
		p.destCount++
		d.PhaseIndex = p.destCount
		if d.PhaseCount < d.PhaseIndex {
			d.PhaseCount = d.PhaseIndex
		}
		p.curDone, p.curTotal = 0, 0
		d.Phase = phaseLabel(d)
		d.Status = StDownloading
		return true, line
	}
	if i := strings.Index(line, " has already been downloaded"); strings.HasPrefix(line, "[download] ") && i > 0 {
		fp := strings.TrimSpace(line[len("[download] "):i])
		d.FilePath = fp
		if p.fresh && !d.Playlist && p.collided == "" {
			p.collided = fp
		}
		p.curDone, p.curTotal = 1, 1
		p.recompute(d)
		return true, line
	}
	if strings.HasPrefix(line, "[EmbedSubtitle]") {
		d.Status, d.Phase = StProcessing, "Embedding subtitles…"
		return true, line
	}
	if strings.HasPrefix(line, "[Merger]") {
		d.Status, d.Phase = StProcessing, "Merging video and audio…"
		if i := strings.Index(line, "into \""); i >= 0 {
			d.FilePath = strings.TrimSuffix(line[i+6:], "\"")
		}
		return true, line
	}
	if strings.HasPrefix(line, "[ExtractAudio]") {
		d.Status, d.Phase = StProcessing, "Converting to MP3…"
		return true, line
	}
	if strings.HasPrefix(line, "[Fixup") || strings.HasPrefix(line, "[VideoRemuxer]") || strings.HasPrefix(line, "[VideoConvertor]") {
		d.Status, d.Phase = StProcessing, "Finishing the file…"
		return true, line
	}
	if strings.HasPrefix(line, "ERROR:") {
		d.Error = FriendlyError(strings.TrimSpace(strings.TrimPrefix(line, "ERROR:")))
		return true, line
	}
	if strings.Contains(line, "errorCode=") || strings.HasPrefix(line, "Exception:") {
		return false, line
	}
	if strings.HasPrefix(line, "WARNING:") || strings.HasPrefix(line, "[") {
		return false, line
	}
	return false, line
}

func phaseLabel(d *Download) string {
	if d.Mode == "audio" {
		return "Downloading audio"
	}
	if d.PhaseCount >= 2 {
		if d.PhaseIndex == 1 {
			return "Downloading video"
		}
		if d.PhaseIndex == 2 {
			return "Downloading audio"
		}
	}
	return "Downloading"
}

func (p *progressParser) recompute(d *Download) {
	var done, total int64
	allKnown := len(p.phaseSizes) > 0 && d.PhaseIndex >= 1 && d.PhaseIndex <= len(p.phaseSizes)
	if allKnown {
		for _, v := range p.phaseSizes {
			if v <= 0 {
				allKnown = false
				break
			}
		}
	}
	if allKnown && !d.Playlist {
		for i := 0; i < d.PhaseIndex-1; i++ {
			done += p.phaseSizes[i]
		}
		for _, v := range p.phaseSizes {
			total += v
		}
		done += p.curDone
		if done > total {
			total = done
		}
	} else {
		done, total = p.curDone, p.curTotal
	}
	d.Downloaded, d.Total = done, total
	frac := 0.0
	if total > 0 {
		frac = float64(done) / float64(total)
		if frac > 1 {
			frac = 1
		}
	}
	if d.ItemCount > 1 && d.ItemIndex > 0 {
		frac = (float64(d.ItemIndex-1) + frac) / float64(d.ItemCount)
	}
	d.Progress = frac * 100
	if d.Speed > 0 && total > done && !d.Playlist {
		d.ETA = int(float64(total-done) / d.Speed)
	}
	if d.Phase == "" || d.Status == StDownloading {
		d.Phase = phaseLabel(d)
	}
}

func (d *Download) addTemp(p string) {
	for _, x := range d.TempFiles {
		if x == p {
			return
		}
	}
	d.TempFiles = append(d.TempFiles, p)
}

// FriendlyError turns common yt-dlp errors into messages people understand.
func FriendlyError(msg string) string {
	l := strings.ToLower(msg)
	switch {
	case strings.Contains(l, "unsupported url"):
		return "No downloadable video was found on this page."
	case strings.Contains(l, "private video"):
		return "This video is private and cannot be downloaded."
	case strings.Contains(l, "confirm your age") || strings.Contains(l, "age-restricted"):
		return "Age verification is required. Try downloading it from the browser with the extension (your sign-in is needed)."
	case strings.Contains(l, "not a bot"):
		return "YouTube asked for bot verification. Try again in a few minutes or download with the extension."
	case strings.Contains(l, "video unavailable") || strings.Contains(l, "this video is not available"):
		return "The video is unavailable (it may have been removed or blocked in your region)."
	case strings.Contains(l, "drm"):
		return "This video is DRM-protected and cannot be downloaded."
	case strings.Contains(l, "login") || strings.Contains(l, "log in") || strings.Contains(l, "sign in"):
		return "You need to sign in for this content. Try downloading it with the extension (from the browser)."
	case strings.Contains(l, "http error 403"):
		return "The server refused access (403). Try again or download with the extension."
	case strings.Contains(l, "http error 404"):
		return "File not found (404)."
	case strings.Contains(l, "unable to download") && strings.Contains(l, "getaddrinfo"):
		return "There seems to be no internet connection."
	case strings.Contains(l, "ffmpeg") && strings.Contains(l, "not found"):
		return "FFmpeg not found. You can install it in Preferences > Components."
	}
	if len(msg) > 300 {
		msg = msg[:300] + "…"
	}
	return msg
}
