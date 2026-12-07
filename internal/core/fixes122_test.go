//go:build !windows

package core

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pdm/internal/torrent"
)

// onePeerAtATime forwards to the seed but, like most real torrent clients, drops a second
// connection from the same client while the first one is open.
func onePeerAtATime(t *testing.T, seed string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var busy atomic.Bool
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if !busy.CompareAndSwap(false, true) {
				c.Close()
				continue
			}
			go func() {
				defer busy.Store(false)
				defer c.Close()
				s, err := net.Dial("tcp", seed)
				if err != nil {
					return
				}
				defer s.Close()
				go io.Copy(s, c)
				io.Copy(c, s)
			}()
		}
	}()
	return ln.Addr().String()
}

func magnetTestSetup(t *testing.T) (*Manager, string) {
	t.Helper()
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "a.bin"), make([]byte, 300_000), 0o644)
	tfile, data, err := torrent.MakeTestTorrent(src, "Dosya", 65536)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := torrent.NewTestSeed(tfile, data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(seed.Close)
	mi, _ := torrent.ParseTorrentFile(tfile)
	m, _ := newTestManager(t)
	m.tc = torrent.NewClient()
	m.tc.NoDHT, m.tc.NoTrackers = true, true
	m.tcOnce.Do(func() {})
	return m, "magnet:?xt=urn:btih:" + mi.HexHash() + "&dn=Dosya&x.pe=" + onePeerAtATime(t, seed.Addr().String())
}

// The same magnet read twice at once (pasted twice, Enter after pasting, the browser
// extension and Windows both handing it over) must not leave the second request waiting
// until the time-out while the first one already has the information.
func TestMagnetReadTwiceAtOnce(t *testing.T) {
	old := magnetInfoTimeout
	magnetInfoTimeout = 15 * time.Second
	defer func() { magnetInfoTimeout = old }()
	m, mag := magnetTestSetup(t)

	start := time.Now()
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			a, err := m.AnalyzeTorrent(context.Background(), mag, "")
			if err == nil && (a.Kind != "torrent" || len(a.Files) != 1) {
				t.Errorf("analysis %+v", a)
			}
			errs[i] = err
		}(i)
		time.Sleep(30 * time.Millisecond)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	if d := time.Since(start); d > 8*time.Second {
		t.Fatalf("took %v: a request waited for the time-out", d)
	}
	// once read, it comes from disk
	t0 := time.Now()
	if _, err := m.AnalyzeTorrent(context.Background(), mag, ""); err != nil || time.Since(t0) > time.Second {
		t.Fatalf("cached read: %v (%v)", err, time.Since(t0))
	}
}

// Closing the window stops the lookup; asking again later starts a new one that works.
func TestMagnetLookupStopsWhenNobodyWaits(t *testing.T) {
	m, mag := magnetTestSetup(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the window was closed straight away
	if _, err := m.AnalyzeTorrent(ctx, mag, ""); err == nil {
		t.Fatal("a cancelled request must not wait")
	}
	m.metaMu.Lock()
	n := len(m.metaCalls)
	m.metaMu.Unlock()
	if n != 0 {
		t.Fatalf("%d lookups left running", n)
	}
	cctx, cancel2 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel2()
	if _, err := m.AnalyzeTorrent(cctx, mag, ""); err != nil {
		t.Fatal(err)
	}
}
