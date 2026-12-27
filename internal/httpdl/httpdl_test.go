package httpdl

import (
	"bytes"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func payload(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

// rangeServer serves data with ranges (http.ServeContent), slowed down per connection so
// several connections and splitting really happen.
func rangeServer(data []byte, perConnBps int, hits *atomic.Int64) *httptest.Server {
	mod := time.Unix(1700000000, 0)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			hits.Add(1)
		}
		w.Header().Set("ETag", `"v1"`)
		var rs = bytes.NewReader(data)
		if perConnBps > 0 {
			http.ServeContent(&slowWriter{ResponseWriter: w, bps: perConnBps}, r, "f.bin", mod, rs)
			return
		}
		http.ServeContent(w, r, "f.bin", mod, rs)
	}))
}

type slowWriter struct {
	http.ResponseWriter
	bps int
}

func (s *slowWriter) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		n := 8 * 1024
		if n > len(p) {
			n = len(p)
		}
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

func wait(t *testing.T, d *Download, max time.Duration) error {
	t.Helper()
	select {
	case <-d.Done():
		return d.Err()
	case <-time.After(max):
		d.Stop()
		<-d.Done()
		t.Fatalf("timed out, stats %+v", d.Stats())
		return nil
	}
}

func check(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("file differs: got %d bytes, want %d", len(got), len(want))
	}
	if _, err := os.Stat(PartPath(path)); !os.IsNotExist(err) {
		t.Fatal("part file left behind")
	}
	if _, err := os.Stat(StatePath(path)); !os.IsNotExist(err) {
		t.Fatal("state file left behind")
	}
}

func TestMultiConnection(t *testing.T) {
	data := payload(3<<20 + 12345)
	var hits atomic.Int64
	srv := rangeServer(data, 2<<20, &hits)
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "a.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4, MinSplit: 128 << 10})
	if err := wait(t, d, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	check(t, p, data)
	if hits.Load() < 4 {
		t.Fatalf("expected several connections, server saw %d requests", hits.Load())
	}
}

func TestWorkStealingAndBoost(t *testing.T) {
	data := payload(6 << 20)
	var hits atomic.Int64
	srv := rangeServer(data, 400<<10, &hits) // slow per connection: more connections = faster
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "b.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 2, MaxConns: 12, MinSplit: 64 << 10})
	maxConns := 0
	tk := time.NewTicker(100 * time.Millisecond)
	defer tk.Stop()
loop:
	for {
		select {
		case <-d.Done():
			break loop
		case <-tk.C:
			if c := d.Stats().Conns; c > maxConns {
				maxConns = c
			}
		}
	}
	if err := d.Err(); err != nil {
		t.Fatal(err)
	}
	check(t, p, data)
	if maxConns <= 2 {
		t.Fatalf("auto boost never added connections (max %d)", maxConns)
	}
	t.Logf("max connections %d, requests %d", maxConns, hits.Load())
}

func TestPauseResume(t *testing.T) {
	data := payload(4 << 20)
	srv := rangeServer(data, 256<<10, nil)
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "c.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4, MinSplit: 64 << 10})
	time.Sleep(1500 * time.Millisecond)
	d.Stop()
	<-d.Done()
	if !errors.Is(d.Err(), ErrStopped) {
		t.Fatalf("want ErrStopped, got %v", d.Err())
	}
	before := d.Stats().Done
	if before <= 0 || before >= int64(len(data)) {
		t.Fatalf("unexpected progress after pause: %d", before)
	}
	if _, err := os.Stat(StatePath(p)); err != nil {
		t.Fatal("no state saved on pause")
	}
	d2 := Start(Options{URL: srv.URL, Path: p, Conns: 4, MinSplit: 64 << 10})
	time.Sleep(50 * time.Millisecond)
	if got := d2.Stats().Done; got < before {
		t.Fatalf("resume lost progress: %d < %d", got, before)
	}
	if err := wait(t, d2, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	if got := d2.Stats().Done; got != int64(len(data)) {
		t.Fatalf("finished with %d of %d bytes: something was counted twice", got, len(data))
	}
	check(t, p, data)
}

func TestChangedFileRestarts(t *testing.T) {
	data, data2 := payload(2<<20), payload(2<<20)
	var v2 atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v2.Load() {
			w.Header().Set("ETag", `"v2"`)
			http.ServeContent(w, r, "f.bin", time.Unix(1800000000, 0), bytes.NewReader(data2))
			return
		}
		w.Header().Set("ETag", `"v1"`)
		http.ServeContent(&slowWriter{ResponseWriter: w, bps: 512 << 10}, r, "f.bin", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "d.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 2, MinSplit: 64 << 10})
	time.Sleep(800 * time.Millisecond)
	d.Stop()
	<-d.Done()
	v2.Store(true) // the file on the server changes while paused
	d2 := Start(Options{URL: srv.URL, Path: p, Conns: 2, MinSplit: 64 << 10})
	if err := wait(t, d2, 10*time.Second); !errors.Is(err, ErrChanged) {
		t.Fatalf("want ErrChanged, got %v", err)
	}
	// the caller then discards the old progress and starts again
	Discard(p)
	d3 := Start(Options{URL: srv.URL, Path: p, Conns: 2, MinSplit: 64 << 10})
	if err := wait(t, d3, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	check(t, p, data2)
}

func TestNoRangeServer(t *testing.T) {
	data := payload(700000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.Write(data) // ignores Range: always 200
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "e.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 8})
	if err := wait(t, d, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	check(t, p, data)
	if d.Stats().Resumable {
		t.Fatal("should not be resumable")
	}
}

func TestUnknownLength(t *testing.T) {
	data := payload(300000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fl := w.(http.Flusher)
		for i := 0; i < len(data); i += 50000 {
			w.Write(data[i:min(i+50000, len(data))]) // chunked, no Content-Length
			fl.Flush()
		}
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "f.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4})
	if err := wait(t, d, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	check(t, p, data)
}

func TestPermanentError(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "g.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4})
	err := wait(t, d, 5*time.Second)
	var pe *PermanentError
	if !errors.As(err, &pe) || pe.Status != 404 {
		t.Fatalf("want 404 PermanentError, got %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("a 404 must not be retried (%d requests)", hits.Load())
	}
}

func TestFlakyServerRecovers(t *testing.T) {
	data := payload(2<<20 + 77)
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := n.Add(1)
		if c%3 == 0 {
			// cut the connection after a little data
			hj, _ := w.(http.Hijacker)
			conn, buf, _ := hj.Hijack()
			buf.WriteString("HTTP/1.1 206 Partial Content\r\nContent-Range: bytes 0-1000/99\r\nContent-Length: 1001\r\n\r\nxx")
			buf.Flush()
			conn.Close()
			return
		}
		http.ServeContent(&slowWriter{ResponseWriter: w, bps: 1 << 20}, r, "f.bin", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "h.bin")
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4, MinSplit: 64 << 10})
	if err := wait(t, d, 60*time.Second); err != nil {
		t.Fatal(err)
	}
	check(t, p, data)
}

func TestRateLimit(t *testing.T) {
	data := payload(600 << 10)
	srv := rangeServer(data, 0, nil)
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "i.bin")
	start := time.Now()
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4, MinSplit: 64 << 10, RateLimit: 300 << 10})
	if err := wait(t, d, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	if el := time.Since(start); el < 1500*time.Millisecond {
		t.Fatalf("speed limit ignored: 600 KB at 300 KB/s took %v", el)
	}
	check(t, p, data)
}

func TestEmptyFileAndNameTaken(t *testing.T) {
	srv := rangeServer([]byte{}, 0, nil)
	defer srv.Close()
	dir := t.TempDir()
	p := filepath.Join(dir, "z.txt")
	os.WriteFile(p, []byte("already here"), 0o644)
	d := Start(Options{URL: srv.URL, Path: p, Conns: 4})
	if err := wait(t, d, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if got := d.FinalPath(); got != filepath.Join(dir, "z (1).txt") {
		t.Fatalf("final path %q", got)
	}
	if b, _ := os.ReadFile(p); string(b) != "already here" {
		t.Fatal("existing file was overwritten")
	}
}

func TestParseContentRange(t *testing.T) {
	cases := []struct {
		in      string
		s, e, t int64
		ok      bool
	}{
		{"bytes 0-99/100", 0, 99, 100, true},
		{"bytes 10-99/*", 10, 99, -1, true},
		{"bytes 0-100/100", 0, 0, 0, false},
		{"bytes 5-4/100", 0, 0, 0, false},
		{"items 0-1/2", 0, 0, 0, false},
	}
	for _, c := range cases {
		s, e, tt, ok := parseContentRange(c.in)
		if ok != c.ok || (ok && (s != c.s || e != c.e || tt != c.t)) {
			t.Errorf("%q -> %d %d %d %v", c.in, s, e, tt, ok)
		}
	}
}
