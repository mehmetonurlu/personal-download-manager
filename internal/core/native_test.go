package core

import (
	"bytes"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pdm/internal/httpdl"
)

type slowRW struct {
	http.ResponseWriter
	bps int
}

func (s *slowRW) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		n := min(8192, len(p))
		m, err := s.ResponseWriter.Write(p[:n])
		total += m
		if err != nil {
			return total, err
		}
		p = p[n:]
		time.Sleep(time.Duration(float64(n) / float64(s.bps) * float64(time.Second)))
	}
	return total, nil
}

func fileServer(data []byte, bps int, hits *atomic.Int64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			hits.Add(1)
		}
		if strings.Contains(r.URL.Path, "missing") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("ETag", `"x"`)
		http.ServeContent(&slowRW{w, bps}, r, "f.bin", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
}

func waitStatus(t *testing.T, m *Manager, id string, want ...string) *Download {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for _, d := range m.List() {
			if d.ID == id {
				for _, w := range want {
					if d.Status == w {
						return d
					}
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	for _, d := range m.List() {
		if d.ID == id {
			t.Fatalf("status %q (want %v), error %q, log %v", d.Status, want, d.Error, d.Log)
		}
	}
	t.Fatal("download vanished")
	return nil
}

// A plain file goes through the PDM engine: several connections, pause, resume, done.
func TestNativeFileDownload(t *testing.T) {
	data := make([]byte, 3<<20+999)
	rand.Read(data)
	var hits atomic.Int64
	srv := fileServer(data, 600<<10, &hits)
	defer srv.Close()
	m, dir := newPlainManager(t)
	m.Start()
	dl := filepath.Join(dir, "out")
	d, err := m.Add(AddRequest{URL: srv.URL + "/setup.bin", Kind: "file", FileName: "setup.bin", Dir: dl})
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StDownloading)
	time.Sleep(700 * time.Millisecond)
	if err := m.Action([]string{d.ID}, "pause"); err != nil {
		t.Fatal(err)
	}
	p := waitStatus(t, m, d.ID, StPaused)
	if p.Downloaded <= 0 {
		t.Fatalf("nothing downloaded before the pause: %+v", p)
	}
	if _, err := os.Stat(httpdl.StatePath(filepath.Join(dl, "setup.bin"))); err != nil {
		t.Fatal("no progress file after pause")
	}
	if err := m.Action([]string{d.ID}, "resume"); err != nil {
		t.Fatal(err)
	}
	done := waitStatus(t, m, d.ID, StCompleted, StError)
	if done.Status != StCompleted {
		t.Fatalf("failed: %s %v", done.Error, done.Log)
	}
	got, err := os.ReadFile(filepath.Join(dl, "setup.bin"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("file differs (%v)", err)
	}
	if done.Total != int64(len(data)) || done.Progress != 100 {
		t.Fatalf("totals: %d %.1f", done.Total, done.Progress)
	}
	if hits.Load() < 4 {
		t.Fatalf("expected several connections, saw %d requests", hits.Load())
	}
}

// A 404 is reported at once and nothing else is tried.
func TestNativePermanentError(t *testing.T) {
	srv := fileServer([]byte("x"), 1<<20, nil)
	defer srv.Close()
	m, dir := newPlainManager(t)
	m.Start()
	d, err := m.Add(AddRequest{URL: srv.URL + "/missing.zip", Kind: "file", Dir: filepath.Join(dir, "o")})
	if err != nil {
		t.Fatal(err)
	}
	e := waitStatus(t, m, d.ID, StError, StCompleted)
	if e.Status != StError || !strings.Contains(e.Error, "404") {
		t.Fatalf("want a 404 error, got %q %q", e.Status, e.Error)
	}
	if e.NoNative {
		t.Fatal("a 404 must not fall back to another downloader")
	}
}

// A new link keeps the progress when it serves the same file.
func TestRelinkKeepsProgress(t *testing.T) {
	data := make([]byte, 2<<20)
	rand.Read(data)
	old := fileServer(data, 400<<10, nil)
	m, dir := newPlainManager(t)
	m.Start()
	dl := filepath.Join(dir, "o")
	d, _ := m.Add(AddRequest{URL: old.URL + "/a.iso", Kind: "file", FileName: "a.iso", Dir: dl})
	waitStatus(t, m, d.ID, StDownloading)
	time.Sleep(900 * time.Millisecond)
	m.Action([]string{d.ID}, "pause")
	before := waitStatus(t, m, d.ID, StPaused).Downloaded
	old.Close() // the old link "expires"

	if err := m.Relink(d.ID, "notalink"); err == nil {
		t.Fatal("an invalid link was accepted")
	}
	var hits atomic.Int64
	mirror := fileServer(data, 4<<20, &hits)
	defer mirror.Close()
	if err := m.Relink(d.ID, mirror.URL+"/mirror/a.iso"); err != nil {
		t.Fatal(err)
	}
	m.Action([]string{d.ID}, "resume")
	done := waitStatus(t, m, d.ID, StCompleted, StError)
	if done.Status != StCompleted {
		t.Fatalf("failed: %s %v", done.Error, done.Log)
	}
	got, _ := os.ReadFile(filepath.Join(dl, "a.iso"))
	if !bytes.Equal(got, data) {
		t.Fatal("file differs")
	}
	if done.StatBase != 0 && before == 0 {
		t.Fatal("unexpected stats")
	}
	for _, l := range done.Log {
		if strings.Contains(l, "changed") {
			t.Fatalf("progress was thrown away: %v", done.Log)
		}
	}
	t.Logf("kept %d bytes, mirror requests %d", before, hits.Load())
}

func TestFTPLinksAccepted(t *testing.T) {
	m, dir := newPlainManager(t)
	a, err := m.Analyze(t.Context(), "ftp://ftp.example.org/pub/file%20one.tar.gz", false, "")
	if err != nil || a.Kind != "file" || a.FileName != "file one.tar.gz" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := m.Add(AddRequest{URL: a.URL, Kind: "file", FileName: a.FileName, Dir: dir, Paused: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Add(AddRequest{URL: "ftp://x.org/v.mp4", Kind: "media", Dir: dir}); err == nil {
		t.Fatal("ftp is only for files")
	}
}
