//go:build !windows

package core

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pdm/internal/torrent"
)

// a slow fake yt-dlp that writes its arguments to args.txt and downloads "forever"
const slowYtdlp = `#!/bin/sh
echo "$@" >> "$(dirname "$0")/args.txt"
i=0
while [ $i -lt 300 ]; do
  echo "HZ|downloading|$((i*1000))|1000000|NA|100000|9|NA|NA"
  i=$((i+1))
  sleep 0.1
done
`

func TestLimitRestartsRunningDownload(t *testing.T) {
	m, _ := newTestManager(t)
	tools := m.comps.Tools().Dir
	os.WriteFile(filepath.Join(tools, "yt-dlp"), []byte(slowYtdlp), 0o755)
	d, _ := m.Add(AddRequest{URL: "https://example.com/video", Kind: "media"})
	waitFor(t, "downloading", func() bool { return status(m, d.ID).Status == StDownloading })
	if err := m.SetLimit([]string{d.ID}, 512); err != nil {
		t.Fatal(err)
	}
	args := func() []string {
		b, _ := os.ReadFile(filepath.Join(tools, "args.txt"))
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	waitFor(t, "restart with limit", func() bool { a := args(); return len(a) == 2 && status(m, d.ID).Status == StDownloading })
	a := args()
	if strings.Contains(a[0], " -r ") || !strings.Contains(a[1], " -r 512K ") {
		t.Fatalf("args:\n%s", strings.Join(a, "\n"))
	}
	x := status(m, d.ID)
	if x.LimitKB != 512 || x.Sessions != 2 || x.ActiveMs <= 0 {
		t.Fatalf("after restart: limit %d sessions %d active %d", x.LimitKB, x.Sessions, x.ActiveMs)
	}
	// "Unlimited" beats the general limit; "global setting" follows it
	s := m.Settings()
	s.SpeedLimitKB = 300
	m.UpdateSettings(s)
	m.SetLimit([]string{d.ID}, -1)
	waitFor(t, "restart without limit", func() bool { return len(args()) == 3 && status(m, d.ID).Status == StDownloading })
	if strings.Contains(args()[2], " -r ") {
		t.Fatal("unlimited must not pass -r")
	}
	m.SetLimit([]string{d.ID}, 0)
	waitFor(t, "back to the general limit", func() bool { return len(args()) == 4 })
	if !strings.Contains(args()[3], " -r 300K ") {
		t.Fatalf("general limit: %s", args()[3])
	}
	// a change of the general limit reaches downloads that follow it
	s.SpeedLimitKB = 700
	m.UpdateSettings(s)
	waitFor(t, "general limit change", func() bool { return len(args()) == 5 })
	if !strings.Contains(args()[4], " -r 700K ") {
		t.Fatalf("new general limit: %s", args()[4])
	}
	m.Action([]string{d.ID}, "delete")
}

func TestStatsMath(t *testing.T) {
	d := &Download{Total: 100 << 20, ActiveMs: 10_000, ProcMs: 2_000, StatBase: 0}
	finishStats(d)
	if d.AvgSpeed != 10<<20 {
		t.Fatalf("avg %v", d.AvgSpeed)
	}
	if s := statSummary(d, "en"); s != "12 s · avg 10.0 MB/s" || statSummary(d, "tr") != "12 sn · ort. 10.0 MB/s" {
		t.Fatalf("summary %q", s)
	}
	d = &Download{Total: 100, StatBase: 100, ActiveMs: 5000}
	if finishStats(d); d.AvgSpeed != 0 {
		t.Fatal("nothing downloaded in tracked time: no average")
	}
	for in, want := range map[int64]string{400: "under 1 s", 59_400: "59 s", 120_000: "2 min", 3_725_000: "1 h 2 min"} {
		if got := fmtDuration(in, "en"); got != want {
			t.Fatalf("%d: %q want %q", in, got, want)
		}
	}
	v, bad := ParseTrackerText("udp://a.org:1337/announce\nhttps://b.org/announce, udp://a.org:1337/announce\nhello ftp://c\n" +
		"magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&tr=udp%3A%2F%2Fd.org%3A80")
	if fmt.Sprint(v) != "[udp://a.org:1337/announce https://b.org/announce udp://d.org:80]" || len(bad) != 2 {
		t.Fatalf("parsed %v bad %v", v, bad)
	}
}

func TestTorrentTrackersLimitAndStats(t *testing.T) {
	src := t.TempDir()
	b := make([]byte, 700_000)
	rand.New(rand.NewSource(3)).Read(b)
	os.WriteFile(filepath.Join(src, "veri.bin"), b, 0o644)
	tfile, data, err := torrent.MakeTestTorrent(src, "Veri", 32768)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := torrent.NewTestSeed(tfile, data)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := seed.Addr()
		var p [6]byte
		ip := a.Addr().As4()
		copy(p[:4], ip[:])
		binary.BigEndian.PutUint16(p[4:], a.Port())
		fmt.Fprintf(w, "d8:intervali60e5:peers6:%se", p[:])
	}))
	defer tracker.Close()

	m, _ := newTestManager(t)
	m.tc = torrent.NewClient()
	m.tc.NoDHT = true
	m.tcOnce.Do(func() {})
	an, err := m.AnalyzeTorrentBytes(tfile)
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(AddRequest{Kind: "torrent", TorrentID: an.TorrentID, Files: []int{0}, Paused: true})
	if err != nil {
		t.Fatal(err)
	}

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := &Server{M: m, Port: ln.Addr().(*net.TCPAddr).Port, Key: "k"}
	go srv.Serve(ln)
	base := fmt.Sprintf("http://127.0.0.1:%d", srv.Port)
	post := func(p string, body interface{}, out interface{}) int {
		bb, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", base+p, bytes.NewReader(bb))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", base)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		rb, _ := io.ReadAll(resp.Body)
		if out != nil {
			json.Unmarshal(rb, out)
		}
		return resp.StatusCode
	}
	// a web page can't add trackers
	req, _ := http.NewRequest("POST", base+"/api/torrent/trackers/add", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://kotu.example")
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 403 {
		t.Fatalf("web page must be refused: %v %v", err, resp)
	}
	var res struct {
		Added    int                     `json:"added"`
		Invalid  []string                `json:"invalid"`
		Trackers []torrent.TrackerStatus `json:"trackers"`
		Error    string                  `json:"error"`
	}
	if c := post("/api/torrent/trackers/add", map[string]string{"id": d.ID, "text": "ftp://olmaz"}, &res); c == 200 {
		t.Fatal("only invalid addresses: should be an error")
	}
	if c := post("/api/torrent/trackers/add", map[string]string{"id": d.ID, "text": tracker.URL + "/announce\nbozuk"}, &res); c != 200 || res.Added != 1 || len(res.Invalid) != 1 {
		t.Fatalf("add: %d %+v", c, res)
	}
	// kept with the torrent (used again after a restart) and in the magnet link
	mi, _ := m.loadTorrent(an.TorrentID)
	if len(mi.Trackers) != 1 || !strings.Contains(status(m, d.ID).URL, "tr=") {
		t.Fatalf("not stored: %v %s", mi.Trackers, status(m, d.ID).URL)
	}
	if c := post("/api/limit", map[string]interface{}{"ids": []string{d.ID}, "kb": 200}, nil); c != 200 {
		t.Fatal("limit", c)
	}
	m.Action([]string{d.ID}, "resume")
	start := time.Now()
	for time.Since(start) < 15*time.Second && status(m, d.ID).Status != StCompleted {
		time.Sleep(100 * time.Millisecond)
	}
	took := time.Since(start)
	x := status(m, d.ID)
	if x.Status != StCompleted {
		t.Fatalf("not done: %s %s", x.Status, x.Error)
	}
	// 700 KB at 200 KB/s needs about 3.5 s
	if took < 2500*time.Millisecond {
		t.Fatalf("limit ignored: took %v", took)
	}
	if x.ActiveMs < 2000 || x.AvgSpeed <= 0 || x.AvgSpeed > 260<<10 || x.Sessions != 1 || x.FirstStartAt == 0 {
		t.Fatalf("stats: active %d avg %.0f sessions %d", x.ActiveMs, x.AvgSpeed, x.Sessions)
	}
	t.Logf("took %v, avg %s, peak %s", took, fmtSpeedTR(x.AvgSpeed), fmtSpeedTR(x.PeakSpeed))
	post("/api/torrent/trackers", map[string]string{"id": d.ID}, &res)
	if len(res.Trackers) != 1 {
		t.Fatalf("trackers: %+v", res)
	}
	if seed.Uploaded() {
		t.Fatal("must never upload")
	}
}
