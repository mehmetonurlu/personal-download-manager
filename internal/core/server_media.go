package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---------- torrent endpoints ----------

// hTorrentUpload: a .torrent file picked or dropped in the interface.
func (s *Server) hTorrentUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 30<<20)
	var req struct {
		Name string `json:"name"`
		Data string `json:"data"` // base64
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, errors.New("the file could not be read"))
		return
	}
	b, err := decodeBase64(req.Data)
	if err != nil {
		writeErr(w, errors.New("the file could not be read"))
		return
	}
	a, err := s.M.AnalyzeTorrentBytes(b)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, a)
}

func (s *Server) hWatchStop(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	s.M.StopWatching(req.ID)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) streamURL(id string, file int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/api/stream/%s/%d", s.Port, id, file)
}

// hOpenPlayer opens the video in VLC/PotPlayer/MPC (they play every format).
func (s *Server) hOpenPlayer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		File int    `json:"file"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if s.Platform == nil {
		writeErr(w, errors.New("not supported"))
		return
	}
	if err := s.Platform.OpenInPlayer(s.streamURL(req.ID, req.File)); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// mediaPath splits /api/<kind>/<id>/<file>.
func mediaPath(p, prefix string) (string, int, bool) {
	rest := strings.TrimPrefix(p, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" {
		return "", 0, false
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 0 {
		return "", 0, false
	}
	return parts[0], n, true
}

func isMediaPath(p string) bool {
	for _, pre := range []string{"/api/stream/", "/api/probe/", "/api/play/", "/api/subs/"} {
		if strings.HasPrefix(p, pre) {
			return true
		}
	}
	return false
}

func contentTypeFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	case ".mkv":
		return "video/x-matroska"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a":
		return "audio/mp4"
	}
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return "application/octet-stream"
}

// hStream serves a file with seeking (Range). For a running torrent the needed
// pieces are fetched first, in playback order.
func (s *Server) hStream(w http.ResponseWriter, r *http.Request) {
	id, file, ok := mediaPath(r.URL.Path, "/api/stream/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	rs, name, _, closer, err := s.M.mediaSource(r.Context(), id, file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	defer closer()
	s.M.playBegin(id)
	defer s.M.playEnd(id)
	mediaHeaders(w)
	w.Header().Set("Content-Type", contentTypeFor(name))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, name, time.Time{}, rs)
}

// mediaHeaders: the media endpoints run on the program's own (trusted) address. A downloaded
// .html or .svg served here must never run as a page there, so the browser is told not to
// guess the type and to treat the answer as a sandboxed, script-less document.
func mediaHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
}

// ---------- probing: what is inside the video, and can the player show it directly? ----------

type probeStream struct {
	Index     int    `json:"index"`
	CodecType string `json:"codec_type"`
	CodecName string `json:"codec_name"`
	Profile   string `json:"profile"`
	PixFmt    string `json:"pix_fmt"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Channels  int    `json:"channels"`
	Tags      struct {
		Language string `json:"language"`
		Title    string `json:"title"`
	} `json:"tags"`
	Disposition struct {
		Default int `json:"default"`
	} `json:"disposition"`
}

type probeOut struct {
	Streams []probeStream `json:"streams"`
	Format  struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
	} `json:"format"`
}

// PlayInfo tells the player how to play a file.
type PlayInfo struct {
	Mode     string        `json:"mode"` // direct | remux | transcode
	Duration float64       `json:"duration"`
	Video    string        `json:"video"`
	Width    int           `json:"width"`
	Height   int           `json:"height"`
	Audio    []PlayTrack   `json:"audio"`
	Subs     []PlayTrack   `json:"subs"`
	Name     string        `json:"name"`
	Encoder  string        `json:"encoder,omitempty"`
	Note     string        `json:"note,omitempty"`
	Raw      []probeStream `json:"-"`
}

type PlayTrack struct {
	Index int    `json:"index"` // audio: n-th audio stream; subtitle: file index in the torrent
	Label string `json:"label"`
	Codec string `json:"codec,omitempty"`
}

var friendlyVideo = map[string]bool{"h264": true, "vp8": true, "vp9": true, "av1": true}
var friendlyAudio = map[string]bool{"aac": true, "mp3": true, "opus": true, "vorbis": true, "flac": true}

var langNames = map[string]string{"tur": "Turkish", "tr": "Turkish", "eng": "English", "en": "English", "ger": "German", "deu": "German",
	"fre": "French", "fra": "French", "spa": "Spanish", "ita": "Italian", "jpn": "Japanese", "kor": "Korean",
	"rus": "Russian", "ara": "Arabic", "por": "Portuguese", "chi": "Chinese", "zho": "Chinese", "hin": "Hindi"}

func (s *Server) hProbe(w http.ResponseWriter, r *http.Request) {
	id, file, ok := mediaPath(r.URL.Path, "/api/probe/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	ffprobe := s.M.comps.Tools().FFprobe()
	src, local := s.M.filePathOf(id, file)
	if !local {
		src = s.streamURL(id, file)
	}
	_, name, _, closer, err := s.M.mediaSource(r.Context(), id, file)
	if err != nil {
		writeErr(w, err)
		return
	}
	closer()
	info := &PlayInfo{Name: name, Mode: "direct"}
	ext := strings.ToLower(path.Ext(name))
	if !fileExists(ffprobe) {
		// no FFmpeg: try the browser, it may manage
		info.Note = "FFmpeg is not installed; some videos may not play. Install it in Preferences > Components."
		writeJSON(w, info)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 150*time.Second) // a torrent may need a while for the first pieces
	defer cancel()
	out, err := execCommand(ctx, ffprobe, "-v", "error", "-print_format", "json", "-show_format", "-show_streams", src).Output()
	if err != nil {
		if ctx.Err() != nil {
			writeErr(w, errors.New("The first parts of the video have not arrived. There may be few peers; try again a little later."))
		} else {
			writeErr(w, errors.New("The video could not be read; the file may be damaged or in an unsupported format."))
		}
		return
	}
	var p probeOut
	if json.Unmarshal(out, &p) != nil {
		writeErr(w, errors.New("The video information could not be read."))
		return
	}
	info.Duration, _ = strconv.ParseFloat(p.Format.Duration, 64)
	var v *probeStream
	defAudio := 0
	for i := range p.Streams {
		st := &p.Streams[i]
		switch st.CodecType {
		case "video":
			if v == nil && st.CodecName != "mjpeg" && st.CodecName != "png" { // skip cover images
				v = st
			}
		case "audio":
			label := firstNonEmpty(st.Tags.Title, langNames[strings.ToLower(st.Tags.Language)], strings.ToUpper(st.Tags.Language))
			if label == "" {
				label = fmt.Sprintf("Audio %d", len(info.Audio)+1)
			}
			label += " (" + strings.ToUpper(st.CodecName) + chanLabel(st.Channels) + ")"
			if st.Disposition.Default == 1 && defAudio == 0 {
				defAudio = len(info.Audio)
			}
			info.Audio = append(info.Audio, PlayTrack{Index: len(info.Audio), Label: label, Codec: st.CodecName})
		}
	}
	if defAudio > 0 { // default track first
		info.Audio[0], info.Audio[defAudio] = info.Audio[defAudio], info.Audio[0]
	}
	for _, f := range s.M.torrentSubtitles(id, file) {
		info.Subs = append(info.Subs, PlayTrack{Index: f.Index, Label: subLabel(f.Path)})
	}
	if v == nil {
		writeErr(w, errors.New("This file has no video."))
		return
	}
	info.Video, info.Width, info.Height = v.CodecName, v.Width, v.Height
	hevcOK := r.URL.Query().Get("hevc") == "1"
	tenBit := strings.Contains(v.PixFmt, "10") || strings.Contains(v.Profile, "10")
	vOK := (friendlyVideo[v.CodecName] && !(v.CodecName == "h264" && tenBit)) || (v.CodecName == "hevc" && hevcOK)
	aOK := len(info.Audio) == 0 || friendlyAudio[info.Audio[0].Codec]
	container := strings.Contains(p.Format.FormatName, "mp4") || strings.Contains(p.Format.FormatName, "mov") ||
		(strings.Contains(p.Format.FormatName, "webm") && ext == ".webm")
	switch {
	case vOK && aOK && container && defAudio == 0 && (ext == ".mp4" || ext == ".m4v" || ext == ".mov" || ext == ".webm"):
		info.Mode = "direct"
	case vOK:
		info.Mode = "remux" // only the container (and maybe the sound) changes: costs almost nothing
	default:
		info.Mode = "transcode"
		info.Encoder = "libx264"
		if s.M.hasNVENC() {
			info.Encoder = "h264_nvenc"
		}
	}
	writeJSON(w, info)
}

func chanLabel(n int) string {
	switch {
	case n == 1:
		return " mono"
	case n == 2:
		return " stereo"
	case n > 2:
		return fmt.Sprintf(" %d.1", n-1)
	}
	return ""
}

func subLabel(p string) string {
	b := strings.ToLower(path.Base(p))
	for _, k := range []string{"tur", "turkish", "türkçe", ".tr."} {
		if strings.Contains(b, k) {
			return "Turkish — " + path.Base(p)
		}
	}
	for _, k := range []string{"eng", "english", ".en."} {
		if strings.Contains(b, k) {
			return "English — " + path.Base(p)
		}
	}
	return path.Base(p)
}

// hPlay converts the video on the fly into a format the player understands
// (fragmented MP4). ?t= starts at that second, ?a= picks the audio track.
func (s *Server) hPlay(w http.ResponseWriter, r *http.Request) {
	id, file, ok := mediaPath(r.URL.Path, "/api/play/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	ff := s.M.comps.Tools().FFmpeg()
	if !fileExists(ff) {
		http.Error(w, "FFmpeg is not installed", http.StatusServiceUnavailable)
		return
	}
	q := r.URL.Query()
	t, _ := strconv.ParseFloat(q.Get("t"), 64)
	audio, _ := strconv.Atoi(q.Get("a"))
	mode := q.Get("mode")
	src, local := s.M.filePathOf(id, file)
	if !local {
		src = s.streamURL(id, file)
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
	if t > 0 {
		args = append(args, "-ss", strconv.FormatFloat(t, 'f', 3, 64))
	}
	args = append(args, "-i", src, "-map", "0:v:0", "-map", fmt.Sprintf("0:a:%d?", audio))
	switch mode {
	case "transcode":
		if q.Get("enc") == "h264_nvenc" && s.M.hasNVENC() {
			args = append(args, "-c:v", "h264_nvenc", "-preset", "p4", "-rc", "vbr", "-cq", "23", "-b:v", "0")
		} else {
			args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-crf", "21", "-tune", "film")
		}
		args = append(args, "-pix_fmt", "yuv420p", "-g", "48")
	default:
		args = append(args, "-c:v", "copy")
		if q.Get("v") == "hevc" {
			args = append(args, "-tag:v", "hvc1")
		}
	}
	if friendlyAudio[q.Get("ac")] && q.Get("ac") != "flac" && q.Get("ac") != "vorbis" {
		args = append(args, "-c:a", "copy")
	} else {
		args = append(args, "-c:a", "aac", "-b:a", "192k", "-ac", "2")
	}
	args = append(args, "-sn", "-dn", "-map_chapters", "-1",
		"-movflags", "frag_keyframe+empty_moov+default_base_moof", "-f", "mp4", "pipe:1")
	cmd := execCommand(r.Context(), ff, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.M.playBegin(id)
	defer s.M.playEnd(id)
	mediaHeaders(w)
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(flushWriter{w}, stdout)
	_ = cmd.Wait()
}

type flushWriter struct{ w http.ResponseWriter }

func (f flushWriter) Write(b []byte) (int, error) {
	n, err := f.w.Write(b)
	if fl, ok := f.w.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}

// ---------- subtitles ----------

// hSubs serves a .srt/.vtt from the torrent as WebVTT, shifted by ?offset= seconds
// (the converted stream starts at 0 where the user jumped to).
func (s *Server) hSubs(w http.ResponseWriter, r *http.Request) {
	id, file, ok := mediaPath(r.URL.Path, "/api/subs/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	rs, _, size, closer, err := s.M.mediaSource(ctx, id, file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	defer closer()
	if size > 8<<20 {
		http.Error(w, "subtitle file too large", http.StatusBadRequest)
		return
	}
	b, err := io.ReadAll(io.LimitReader(rs, 8<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	off, _ := strconv.ParseFloat(r.URL.Query().Get("offset"), 64)
	mediaHeaders(w)
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	io.WriteString(w, ToVTT(b, off))
}

var cueTime = regexp.MustCompile(`(\d{1,2}:)?(\d{1,2}):(\d{2})[,.](\d{1,3})`)
var styleTags = regexp.MustCompile(`\{\\[^}]*\}|</?font[^>]*>`)

// ToVTT turns SRT (or VTT) text into WebVTT and moves every cue offset seconds earlier.
// Old Turkish subtitles are often in Windows-1254; those are converted to UTF-8.
func ToVTT(b []byte, offset float64) string {
	b = []byte(strings.TrimPrefix(string(b), "\uFEFF"))
	text := string(b)
	if !utf8.Valid(b) {
		text = decode1254(b)
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var out strings.Builder
	out.WriteString("WEBVTT\n\n")
	for _, block := range strings.Split(text, "\n\n") {
		lines := strings.Split(strings.Trim(block, "\n"), "\n")
		ti := -1
		for i, l := range lines {
			if strings.Contains(l, "-->") {
				ti = i
				break
			}
		}
		if ti < 0 {
			continue // WEBVTT header, numbering only, notes
		}
		parts := strings.SplitN(lines[ti], "-->", 2)
		st, ok1 := parseCue(parts[0])
		en, ok2 := parseCue(parts[1])
		if !ok1 || !ok2 {
			continue
		}
		st, en = st-offset, en-offset
		if en <= 0 {
			continue
		}
		if st < 0 {
			st = 0
		}
		body := styleTags.ReplaceAllString(strings.Join(lines[ti+1:], "\n"), "")
		if strings.TrimSpace(body) == "" {
			continue
		}
		fmt.Fprintf(&out, "%s --> %s\n%s\n\n", fmtCue(st), fmtCue(en), body)
	}
	return out.String()
}

func parseCue(s string) (float64, bool) {
	m := cueTime.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	h := 0
	if m[1] != "" {
		h, _ = strconv.Atoi(strings.TrimSuffix(m[1], ":"))
	}
	mi, _ := strconv.Atoi(m[2])
	se, _ := strconv.Atoi(m[3])
	ms := m[4]
	for len(ms) < 3 {
		ms += "0"
	}
	msv, _ := strconv.Atoi(ms)
	return float64(h*3600+mi*60+se) + float64(msv)/1000, true
}

func fmtCue(t float64) string {
	ms := int64(t*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

// Windows-1254 (Turkish) to UTF-8. Bytes below 0x80 are ASCII.
var cp1254 = [128]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8D, 0x8E, 0x8F,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9D, 0x9E, 'Ÿ',
	0xA0, '¡', '¢', '£', '¤', '¥', '¦', '§', '¨', '©', 'ª', '«', '¬', 0xAD, '®', '¯',
	'°', '±', '²', '³', '´', 'µ', '¶', '·', '¸', '¹', 'º', '»', '¼', '½', '¾', '¿',
	'À', 'Á', 'Â', 'Ã', 'Ä', 'Å', 'Æ', 'Ç', 'È', 'É', 'Ê', 'Ë', 'Ì', 'Í', 'Î', 'Ï',
	'Ğ', 'Ñ', 'Ò', 'Ó', 'Ô', 'Õ', 'Ö', '×', 'Ø', 'Ù', 'Ú', 'Û', 'Ü', 'İ', 'Ş', 'ß',
	'à', 'á', 'â', 'ã', 'ä', 'å', 'æ', 'ç', 'è', 'é', 'ê', 'ë', 'ì', 'í', 'î', 'ï',
	'ğ', 'ñ', 'ò', 'ó', 'ô', 'õ', 'ö', '÷', 'ø', 'ù', 'ú', 'û', 'ü', 'ı', 'ş', 'ÿ',
}

func decode1254(b []byte) string {
	var sb strings.Builder
	sb.Grow(len(b) + len(b)/8)
	for _, c := range b {
		if c < 0x80 {
			sb.WriteByte(c)
		} else {
			sb.WriteRune(cp1254[c-0x80])
		}
	}
	return sb.String()
}
