package torrent

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"
	"time"
)

func TestRateLimitSlowsAndCanBeLifted(t *testing.T) {
	m, all, _ := makeTorrent(t, []int{640_000}, 32768)
	seed := newFakeSeed(t, m.InfoBytes, all, 32768)
	m.Peers = []netip.AddrPort{seed.addr()}
	dir := t.TempDir()
	start := time.Now()
	tor := testClient().Start(m, Options{Dir: dir, StatePath: filepath.Join(dir, "s"), RateLimit: 100 << 10})
	time.Sleep(2 * time.Second)
	got := tor.Stats().Done
	// 2 s at 100 KB/s (plus a piece in flight) is far below 640 KB
	t.Logf("2 s at 100 KB/s: %d bytes", got)
	if got > 360_000 {
		t.Fatalf("limit not applied: %d bytes in 2 s", got)
	}
	if got == 0 {
		t.Fatal("limited download should still move")
	}
	tor.SetRateLimit(0)
	waitDone(t, tor, 10*time.Second)
	tor.Close()
	if time.Since(start) > 8*time.Second {
		t.Fatal("lifting the limit should let it finish quickly")
	}
	seed.checkNoUpload(t)
}

func TestTrackerAddedWhileRunning(t *testing.T) {
	m, all, _ := makeTorrent(t, []int{120_000}, 16384)
	seed := newFakeSeed(t, m.InfoBytes, all, 16384)
	m.Trackers = nil // nothing to find peers with
	asked := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- r.URL.Query().Get("uploaded")
		a := seed.addr()
		var p [6]byte
		ip := a.Addr().As4()
		copy(p[:4], ip[:])
		binary.BigEndian.PutUint16(p[4:], a.Port())
		w.Write(bencode(map[string]interface{}{"interval": 60, "peers": string(p[:])}))
	}))
	defer srv.Close()
	c := NewClient()
	c.NoDHT = true // trackers on, DHT off
	dir := t.TempDir()
	tor := c.Start(m, Options{Dir: dir})
	time.Sleep(400 * time.Millisecond)
	if st := tor.Stats(); st.Done != 0 || st.Known != 0 {
		t.Fatalf("no way to find peers yet: %+v", st)
	}
	u, err := CleanTracker("  HTTP" + srv.URL[4:] + "/announce ")
	if err != nil {
		t.Fatal(err)
	}
	if n := tor.AddTrackers([]string{u}); n != 1 {
		t.Fatalf("added %d", n)
	}
	if n := tor.AddTrackers([]string{u}); n != 0 {
		t.Fatal("same tracker twice")
	}
	waitDone(t, tor, 10*time.Second)
	if up := <-asked; up != "0" {
		t.Fatalf("we must report uploaded=0, got %q", up)
	}
	trs := tor.Trackers()
	if len(trs) != 1 || trs[0].State != "ok" || trs[0].Peers != 1 {
		t.Fatalf("tracker status %+v", trs)
	}
	tor.Close()
	seed.checkNoUpload(t)
	for _, bad := range []string{"ftp://x/announce", "udp://", "merhaba", ""} {
		if _, err := CleanTracker(bad); err == nil {
			t.Fatalf("%q should be refused", bad)
		}
	}
}
