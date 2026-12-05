//go:build !windows

package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hizliindir/internal/torrent"
)

// End-to-end: magnet → file list → "Sadece izle" → probe → on-the-fly conversion →
// subtitles → range requests → closing the player removes everything.
// Needs ffmpeg/ffprobe on PATH (skipped otherwise).
func TestTorrentWatchEndToEnd(t *testing.T) {
	ff, err1 := exec.LookPath("ffmpeg")
	fp, err2 := exec.LookPath("ffprobe")
	if err1 != nil || err2 != nil {
		t.Skip("ffmpeg yok")
	}
	work := t.TempDir()
	src := filepath.Join(work, "src")
	os.MkdirAll(filepath.Join(src, "Altyazilar"), 0o755)
	// an MKV with H.264 video and AC-3 5.1 sound: browsers can't play this directly
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command(ff, append([]string{"-hide_banner", "-loglevel", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("ffmpeg: %v %s", err, out)
		}
	}
	run("-f", "lavfi", "-i", "testsrc2=s=640x360:r=25:d=6", "-f", "lavfi", "-i", "sine=f=440:d=6",
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "25", "-c:a", "ac3", "-ac", "6", filepath.Join(src, "Film.2024.1080p.mkv"))
	run("-f", "lavfi", "-i", "testsrc2=s=320x240:r=25:d=3", "-c:v", "libx265", "-preset", "ultrafast", "-an", filepath.Join(src, "Ekstra.hevc.mkv"))
	// Turkish subtitle in Windows-1254 (how most old .srt files are saved)
	srt := "1\r\n00:00:01,000 --> 00:00:03,500\r\nŞu ağaç çok güzel, İstanbul'u özledim.\r\n\r\n2\r\n00:00:04,000 --> 00:00:05,000\r\n{\\an8}<font color=\"red\">Görüşürüz!</font>\r\n"
	os.WriteFile(filepath.Join(src, "Film.2024.1080p.tr.srt"), enc1254(srt), 0o644)
	os.WriteFile(filepath.Join(src, "Altyazilar", "notlar.txt"), []byte("merhaba"), 0o644)

	tfile, data, err := torrent.MakeTestTorrent(src, "Film 2024", 65536)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := torrent.NewTestSeed(tfile, data)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	mi, _ := torrent.ParseTorrentFile(tfile)

	m, _ := newTestManager(t)
	tools := m.comps.Tools()
	os.MkdirAll(tools.FFmpegDir(), 0o755)
	os.Symlink(ff, tools.FFmpeg())
	os.Symlink(fp, tools.FFprobe())
	m.tc = torrent.NewClient()
	m.tc.NoDHT, m.tc.NoTrackers = true, true
	m.tcOnce.Do(func() {})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{M: m, Port: ln.Addr().(*net.TCPAddr).Port, Key: "k"}
	go srv.Serve(ln)
	base := fmt.Sprintf("http://127.0.0.1:%d", srv.Port)
	post := func(p string, body interface{}, out interface{}) {
		t.Helper()
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", base+p, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", base)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		rb, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d %s", p, resp.StatusCode, rb)
		}
		if out != nil {
			json.Unmarshal(rb, out)
		}
	}

	// 1) the magnet (only the seed knows the metadata)
	var an Analysis
	post("/api/analyze", map[string]interface{}{"url": "magnet:?xt=urn:btih:" + mi.HexHash() + "&x.pe=" + seed.Addr().String()}, &an)
	if an.Kind != "torrent" || len(an.Files) != 4 || an.TorrentID != mi.HexHash() {
		t.Fatalf("analysis: %+v", an)
	}
	film := -1
	for _, f := range an.Files {
		if strings.HasPrefix(f.Path, "Film.2024.1080p.mkv") && f.Video {
			film = f.Index
		}
	}
	if film < 0 {
		t.Fatalf("video not marked: %+v", an.Files)
	}

	// 2) "Sadece izle"
	var d Download
	post("/api/add", map[string]interface{}{"kind": "torrent", "torrentId": an.TorrentID, "files": []int{film}, "watch": "watch", "playFile": film}, &d)
	if !d.WatchOnly || len(d.Files) != 2 { // the video plus its subtitle, taken along automatically
		t.Fatalf("download: %+v", d.Files)
	}
	if !strings.HasPrefix(d.Dir, m.watchDir()) {
		t.Fatalf("watch files must live in the app's own folder: %s", d.Dir)
	}

	// 3) probe: MKV + AC-3 → remux (video copied, sound converted)
	get := func(p string, hdr ...string) (*http.Response, []byte) {
		t.Helper()
		req, _ := http.NewRequest("GET", base+p, nil)
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, b
	}
	resp, body := get(fmt.Sprintf("/api/probe/%s/%d", d.ID, film))
	var pi PlayInfo
	json.Unmarshal(body, &pi)
	if resp.StatusCode != 200 || pi.Mode != "remux" || pi.Video != "h264" || len(pi.Audio) != 1 || pi.Audio[0].Codec != "ac3" || len(pi.Subs) != 1 || pi.Duration < 5.5 {
		t.Fatalf("probe %d: %s", resp.StatusCode, body)
	}
	if !strings.Contains(pi.Audio[0].Label, "5.1") {
		t.Fatalf("audio label %q", pi.Audio[0].Label)
	}

	// 4) the converted stream from second 2: a fragmented MP4 with H.264 + AAC
	resp, body = get(fmt.Sprintf("/api/play/%s/%d?t=2&mode=remux&ac=ac3", d.ID, film))
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "video/mp4" || len(body) < 10000 {
		t.Fatalf("play: %d %d bytes", resp.StatusCode, len(body))
	}
	out := filepath.Join(work, "out.mp4")
	os.WriteFile(out, body, 0o644)
	pr, _ := exec.Command(fp, "-v", "error", "-show_entries", "stream=codec_name", "-of", "csv=p=0", out).Output()
	if got := strings.Fields(string(pr)); len(got) != 2 || got[0] != "h264" || got[1] != "aac" {
		t.Fatalf("converted streams: %q", pr)
	}

	// 5) subtitles: UTF-8, styles removed, shifted by the offset
	resp, body = get(fmt.Sprintf("/api/subs/%s/%d?offset=2", d.ID, pi.Subs[0].Index))
	vtt := string(body)
	if resp.StatusCode != 200 || !strings.HasPrefix(vtt, "WEBVTT") || !strings.Contains(vtt, "Şu ağaç çok güzel, İstanbul'u özledim.") ||
		!strings.Contains(vtt, "00:00:00.000 --> 00:00:01.500") || strings.Contains(vtt, "font") || strings.Contains(vtt, "an8") {
		t.Fatalf("vtt:\n%s", vtt)
	}

	// 6) plain streaming with a byte range (what the browser / VLC do)
	resp, body = get(fmt.Sprintf("/api/stream/%s/%d", d.ID, film), "Range", "bytes=1000-1999")
	if resp.StatusCode != 206 || len(body) != 1000 {
		t.Fatalf("range: %d %d", resp.StatusCode, len(body))
	}
	orig, _ := os.ReadFile(filepath.Join(src, "Film.2024.1080p.mkv"))
	if !bytes.Equal(body, orig[1000:2000]) {
		t.Fatal("range content differs")
	}
	// a web page must not be able to control the program through these addresses
	req, _ := http.NewRequest("GET", base+"/api/stream/"+d.ID+"/0", nil)
	req.Header.Set("Origin", "https://kotu-site.example")
	if r2, err := http.DefaultClient.Do(req); err != nil || r2.StatusCode != 403 {
		t.Fatalf("foreign origin must be refused")
	}

	// 7) HEVC: transcoded unless the player says it can decode HEVC
	post("/api/add", map[string]interface{}{"kind": "torrent", "torrentId": an.TorrentID, "files": []int{0}, "watch": "watch", "playFile": 0}, &d)
	var hevcIdx = -1
	for _, f := range an.Files {
		if strings.Contains(f.Path, "hevc") {
			hevcIdx = f.Index
		}
	}
	var d2 Download
	post("/api/add", map[string]interface{}{"kind": "torrent", "torrentId": an.TorrentID, "files": []int{hevcIdx}, "watch": "both", "playFile": hevcIdx}, &d2)
	_, body = get(fmt.Sprintf("/api/probe/%s/%d", d2.ID, hevcIdx))
	json.Unmarshal(body, &pi)
	if pi.Mode != "transcode" || pi.Video != "hevc" {
		t.Fatalf("hevc probe: %s", body)
	}
	_, body = get(fmt.Sprintf("/api/probe/%s/%d?hevc=1", d2.ID, hevcIdx))
	json.Unmarshal(body, &pi)
	if pi.Mode != "remux" {
		t.Fatalf("hevc with support: %s", body)
	}
	resp, body = get(fmt.Sprintf("/api/play/%s/%d?mode=transcode&enc=libx264&v=hevc", d2.ID, hevcIdx))
	os.WriteFile(out, body, 0o644)
	pr, _ = exec.Command(fp, "-v", "error", "-show_entries", "stream=codec_name", "-of", "csv=p=0", out).Output()
	if strings.TrimSpace(string(pr)) != "h264" {
		t.Fatalf("hevc transcode: %d %q", resp.StatusCode, pr)
	}
	// "İzle ve indir" keeps the file in the downloads folder
	waitFor(t, "izle+indir done", func() bool { x := status(m, d2.ID); return x != nil && x.Status == StCompleted })
	if x := status(m, d2.ID); !strings.HasPrefix(x.FilePath, m.Settings().DownloadDir) || !fileExists(filepath.Join(x.FilePath, "Ekstra.hevc.mkv")) {
		t.Fatalf("kept file: %s", x.FilePath)
	}

	// 8) closing the player of "Sadece izle" removes the download and its files
	watchID := ""
	for _, x := range m.List() {
		if x.WatchOnly && x.TorFiles[0] == film {
			watchID = x.ID
		}
	}
	post("/api/watch/stop", map[string]string{"id": watchID}, nil)
	waitFor(t, "watch removed", func() bool { return status(m, watchID) == nil })
	time.Sleep(300 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(m.watchDir(), mi.HexHash(), "Film 2024", "Film.2024.1080p.mkv")); err == nil {
		t.Fatal("watch files should be deleted")
	}
	if seed.Uploaded() {
		t.Fatal("the program must never upload")
	}
	_ = context.Background
}

func enc1254(s string) []byte {
	rev := map[rune]byte{}
	for i, r := range cp1254 {
		rev[r] = byte(0x80 + i)
	}
	var b []byte
	for _, r := range s {
		if r < 0x80 {
			b = append(b, byte(r))
		} else {
			b = append(b, rev[r])
		}
	}
	return b
}
