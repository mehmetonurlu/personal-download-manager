package torrent

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"io"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---------- a fake seeder that speaks the real wire protocol ----------

type fakeSeed struct {
	t        *testing.T
	ln       net.Listener
	info     []byte
	data     []byte // the whole torrent as one byte stream
	pieceLen int
	ih       [20]byte
	delay    atomic.Int64 // per block, nanoseconds
	noMeta   bool

	mu       sync.Mutex
	sentIDs  map[byte]int // message ids the CLIENT sent us
	requests []int        // piece order requested
	blocks   atomic.Int64
}

func newFakeSeed(t *testing.T, info []byte, data []byte, pieceLen int) *fakeSeed {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeSeed{t: t, ln: ln, info: info, data: data, pieceLen: pieceLen, ih: sha1.Sum(info), sentIDs: map[byte]int{}}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	return s
}

func (s *fakeSeed) addr() netip.AddrPort {
	return netip.MustParseAddrPort(s.ln.Addr().String())
}

func (s *fakeSeed) serve(c net.Conn) {
	defer c.Close()
	hs := make([]byte, 68)
	if _, err := io.ReadFull(c, hs); err != nil {
		return
	}
	if !bytes.Equal(hs[28:48], s.ih[:]) {
		return
	}
	reply := append([]byte{19}, protocolName...)
	res := [8]byte{}
	res[5] = 0x10
	reply = append(reply, res[:]...)
	reply = append(reply, s.ih[:]...)
	reply = append(reply, []byte("-FAKESEED-0123456789")...)
	c.Write(reply)
	w := bufio.NewWriter(c)
	var wmu sync.Mutex
	send := func(b []byte) {
		wmu.Lock()
		w.Write(b)
		w.Flush()
		wmu.Unlock()
	}
	ext := map[string]interface{}{"m": map[string]interface{}{"ut_metadata": 3}}
	if !s.noMeta {
		ext["metadata_size"] = len(s.info)
	}
	send(extMsg(0, bencode(ext)))
	n := (len(s.data) + s.pieceLen - 1) / s.pieceLen
	bf := make([]byte, (n+7)/8)
	for i := 0; i < n; i++ {
		bf[i/8] |= 0x80 >> (i % 8)
	}
	send(frame(msgBitfield, bf))
	theirMeta := 0
	r := bufio.NewReader(c)
	for {
		msg, err := readMsg(r, nil)
		if err != nil {
			return
		}
		if msg == nil {
			continue
		}
		s.mu.Lock()
		s.sentIDs[msg[0]]++
		s.mu.Unlock()
		switch msg[0] {
		case msgInterested:
			send(frame(msgUnchoke, nil))
		case msgRequest:
			idx := int(binary.BigEndian.Uint32(msg[1:]))
			begin := int(binary.BigEndian.Uint32(msg[5:]))
			ln := int(binary.BigEndian.Uint32(msg[9:]))
			s.mu.Lock()
			if begin == 0 {
				s.requests = append(s.requests, idx)
			}
			s.mu.Unlock()
			off := idx*s.pieceLen + begin
			if off+ln > len(s.data) {
				return
			}
			if d := s.delay.Load(); d > 0 {
				time.Sleep(time.Duration(d))
			}
			pl := make([]byte, 8+ln)
			binary.BigEndian.PutUint32(pl, uint32(idx))
			binary.BigEndian.PutUint32(pl[4:], uint32(begin))
			copy(pl[8:], s.data[off:off+ln])
			send(frame(msgPiece, pl))
			s.blocks.Add(1)
		case msgExtended:
			if msg[1] == 0 {
				v, _ := bdecode(msg[2:])
				if d, ok := v.(map[string]interface{}); ok {
					if n, ok := dint(ddict(d, "m"), "ut_metadata"); ok {
						theirMeta = int(n)
					}
				}
				continue
			}
			if msg[1] == 3 && theirMeta > 0 {
				v, _, _ := bdecodePrefix(msg[2:])
				d := v.(map[string]interface{})
				piece, _ := dint(d, "piece")
				start := int(piece) * blockSize
				end := start + blockSize
				if end > len(s.info) {
					end = len(s.info)
				}
				hdr := bencode(map[string]interface{}{"msg_type": 1, "piece": int(piece), "total_size": len(s.info)})
				send(extMsg(theirMeta, append(hdr, s.info[start:end]...)))
			}
		}
	}
}

// makeTorrent builds a multi-file torrent from random data.
func makeTorrent(t *testing.T, sizes []int, pieceLen int) (*MetaInfo, []byte, [][]byte) {
	rng := rand.New(rand.NewSource(1))
	var all []byte
	var files []interface{}
	var contents [][]byte
	for i, n := range sizes {
		b := make([]byte, n)
		rng.Read(b)
		contents = append(contents, b)
		all = append(all, b...)
		files = append(files, map[string]interface{}{"length": n, "path": []interface{}{"klasör", "dosya" + string(rune('A'+i)) + ".bin"}})
	}
	var pieces []byte
	for off := 0; off < len(all); off += pieceLen {
		end := off + pieceLen
		if end > len(all) {
			end = len(all)
		}
		h := sha1.Sum(all[off:end])
		pieces = append(pieces, h[:]...)
	}
	info := bencode(map[string]interface{}{"name": "Test Torrent", "piece length": pieceLen, "pieces": string(pieces), "files": files})
	tf := bencode(map[string]interface{}{"announce": "udp://tracker.example:80", "info": rawBencode(info)})
	m, err := ParseTorrentFile(tf)
	if err != nil {
		t.Fatal(err)
	}
	return m, all, contents
}

func testClient() *Client {
	c := NewClient()
	c.NoDHT, c.NoTrackers = true, true
	return c
}

func waitDone(t *testing.T, tor *Torrent, d time.Duration) {
	t.Helper()
	select {
	case <-tor.Done():
		if err := tor.Err(); err != nil {
			t.Fatalf("torrent failed: %v", err)
		}
	case <-time.After(d):
		t.Fatalf("timeout: %+v", tor.Stats())
	}
}

func (s *fakeSeed) checkNoUpload(t *testing.T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range []byte{msgPiece, msgUnchoke, msgBitfield} {
		if s.sentIDs[id] > 0 {
			t.Fatalf("client sent message %d: it must never upload or offer pieces", id)
		}
	}
}

func TestDownloadSelectedFiles(t *testing.T) {
	m, all, contents := makeTorrent(t, []int{300_000, 150_000, 420_123}, 32768)
	seed := newFakeSeed(t, m.InfoBytes, all, 32768)
	m.Peers = []netip.AddrPort{seed.addr()}
	dir := t.TempDir()
	tor := testClient().Start(m, Options{Dir: dir, Files: []int{0, 2}, StatePath: filepath.Join(dir, "state")})
	waitDone(t, tor, 20*time.Second)
	tor.Close()
	for _, i := range []int{0, 2} {
		got, err := os.ReadFile(filePath(dir, m.Info, i))
		if err != nil || !bytes.Equal(got, contents[i]) {
			t.Fatalf("file %d wrong (%v)", i, err)
		}
	}
	if _, err := os.Stat(filePath(dir, m.Info, 1)); err == nil {
		t.Fatal("unselected file must not be created")
	}
	if st := tor.Stats(); st.Done != st.Total || st.Total != 300_000+420_123 {
		t.Fatalf("stats %+v", st)
	}
	seed.checkNoUpload(t)
}

func TestMagnetMetadataThenDownload(t *testing.T) {
	m, all, contents := makeTorrent(t, []int{50_000, 70_000}, 16384)
	seed := newFakeSeed(t, m.InfoBytes, all, 16384)
	mag, err := ParseMagnet("magnet:?xt=urn:btih:" + m.HexHash() + "&dn=Deneme&x.pe=" + seed.addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c := testClient()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := c.FetchInfo(ctx, mag); err != nil {
		t.Fatal(err)
	}
	if mag.Info == nil || len(mag.Info.Files) != 2 || mag.Info.Files[1].Path != "klasör/dosyaB.bin" {
		t.Fatalf("info: %+v", mag.Info)
	}
	// the saved .torrent must be readable again
	again, err := ParseTorrentFile(mag.TorrentFileBytes())
	if err != nil || again.InfoHash != m.InfoHash {
		t.Fatalf("re-parse: %v", err)
	}
	// download using the peers remembered from the metadata lookup (no x.pe this time)
	mag2 := &MetaInfo{InfoHash: mag.InfoHash, Info: mag.Info, InfoBytes: mag.InfoBytes}
	dir := t.TempDir()
	tor := c.Start(mag2, Options{Dir: dir})
	waitDone(t, tor, 15*time.Second)
	tor.Close()
	got, _ := os.ReadFile(filepath.Join(dir, "Test Torrent", "klasör", "dosyaB.bin"))
	if !bytes.Equal(got, contents[1]) {
		t.Fatal("content mismatch")
	}
	seed.checkNoUpload(t)
}

func TestStreamingReadsInOrderAndSeeks(t *testing.T) {
	m, all, contents := makeTorrent(t, []int{2_000_000}, 65536)
	seed := newFakeSeed(t, m.InfoBytes, all, 65536)
	seed.delay.Store(int64(200 * time.Microsecond))
	m.Peers = []netip.AddrPort{seed.addr()}
	dir := t.TempDir()
	tor := testClient().Start(m, Options{Dir: dir, Stream: true})
	defer tor.Close()
	time.Sleep(50 * time.Millisecond)
	r, err := tor.NewReader(context.Background(), 0)
	if err != nil {
		// info is known from the start for .torrent files
		t.Fatal(err)
	}
	defer r.Close()
	// jump to the middle like a player would
	if _, err := r.Seek(1_234_567, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 100_000)
	n, err := io.ReadFull(r, buf)
	if err != nil || n != len(buf) || !bytes.Equal(buf, contents[0][1_234_567:1_334_567]) {
		t.Fatalf("read after seek: n=%d err=%v", n, err)
	}
	// the piece the player jumped to must have been asked for early, not in plain order
	seed.mu.Lock()
	pos := -1
	for k, p := range seed.requests {
		if p == 1_234_567/65536 {
			pos = k
			break
		}
	}
	seed.mu.Unlock()
	if pos < 0 || pos > 12 {
		t.Fatalf("seek target requested too late (position %d)", pos)
	}
	// and the whole file from the start
	r.Seek(0, io.SeekStart)
	got, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(got, contents[0]) {
		t.Fatalf("read all: %d %v", len(got), err)
	}
	waitDone(t, tor, 20*time.Second)
	seed.checkNoUpload(t)
}

func TestResumeFromState(t *testing.T) {
	m, all, contents := makeTorrent(t, []int{1_500_000}, 32768)
	seed := newFakeSeed(t, m.InfoBytes, all, 32768)
	seed.delay.Store(int64(time.Millisecond))
	m.Peers = []netip.AddrPort{seed.addr()}
	dir := t.TempDir()
	state := filepath.Join(dir, "s.state")
	c := testClient()
	tor := c.Start(m, Options{Dir: dir, StatePath: state})
	for tor.Stats().HavePiece < 10 {
		time.Sleep(10 * time.Millisecond)
	}
	tor.Close()
	had := tor.Stats().HavePiece
	seed.delay.Store(0)
	time.Sleep(300 * time.Millisecond) // let the seed finish answering the old connection
	before := seed.blocks.Load()
	tor2 := c.Start(m, Options{Dir: dir, StatePath: state})
	waitDone(t, tor2, 20*time.Second)
	tor2.Close()
	got, _ := os.ReadFile(filePath(dir, m.Info, 0))
	if !bytes.Equal(got, contents[0]) {
		t.Fatal("content mismatch after resume")
	}
	total := int64(len(all)+blockSize-1) / blockSize
	if again := seed.blocks.Load() - before; again > total-int64(had)*2 {
		t.Fatalf("resume downloaded too much again: %d blocks (had %d pieces)", again, had)
	}
	// starting once more finds everything done without asking anyone
	tor3 := c.Start(m, Options{Dir: dir, StatePath: state})
	waitDone(t, tor3, 5*time.Second)
	tor3.Close()
}

func TestBadPeerDataIsRejected(t *testing.T) {
	m, all, contents := makeTorrent(t, []int{200_000}, 16384)
	bad := append([]byte(nil), all...)
	bad[20_000] ^= 0xff // corrupt piece 1 on the bad seed
	badSeed := newFakeSeed(t, m.InfoBytes, bad, 16384)
	goodSeed := newFakeSeed(t, m.InfoBytes, all, 16384)
	m.Peers = []netip.AddrPort{badSeed.addr(), goodSeed.addr()}
	dir := t.TempDir()
	tor := testClient().Start(m, Options{Dir: dir})
	waitDone(t, tor, 30*time.Second)
	tor.Close()
	got, _ := os.ReadFile(filePath(dir, m.Info, 0))
	if !bytes.Equal(got, contents[0]) {
		t.Fatal("corrupt data was written")
	}
}

func TestParseMagnetAndSafety(t *testing.T) {
	m, err := ParseMagnet("magnet:?xt=urn:btih:CDH66LPJ7SY6VH6RXLWBHTZWHHUTRVXX&dn=..%2F..%2Fevil&tr=udp%3A%2F%2Ft.example%3A1337")
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "_.._evil" && m.Name != ".._.._evil" {
		// "../../evil" must not survive as a path
		if filepath.IsAbs(m.Name) || bytes.Contains([]byte(m.Name), []byte("/")) {
			t.Fatalf("unsafe name %q", m.Name)
		}
	}
	if len(m.Trackers) != 1 {
		t.Fatal("tracker")
	}
	if _, err := ParseMagnet("magnet:?xt=urn:btmh:1220abcd"); err == nil {
		t.Fatal("v2-only magnet should fail")
	}
	if safeElem("..") != "" || safeElem("con.txt") != "_con.txt" || safeElem("a:b") != "a_b" {
		t.Fatal("safeElem")
	}
	// a torrent trying to escape its folder
	info := bencode(map[string]interface{}{"name": "x", "piece length": 16384, "pieces": string(make([]byte, 20)),
		"files": []interface{}{map[string]interface{}{"length": 10, "path": []interface{}{"..", "..", "Windows", "a.exe"}}}})
	inf, err := ParseInfo(info)
	if err != nil {
		t.Fatal(err)
	}
	p := filePath(`C:\İndirilenler`, inf, 0)
	if bytes.Contains([]byte(p), []byte("..")) {
		t.Fatalf("path escapes: %s", p)
	}
}

func TestCompactAndUDPTracker(t *testing.T) {
	// a tiny UDP tracker (BEP 15)
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 2048)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			act := binary.BigEndian.Uint32(buf[8:])
			tid := buf[12:16]
			if n == 16 && act == 0 {
				out := make([]byte, 16)
				copy(out[4:], tid)
				binary.BigEndian.PutUint64(out[8:], 0xABCDEF)
				pc.WriteTo(out, from)
			} else if n >= 98 && act == 1 {
				if binary.BigEndian.Uint64(buf[72:]) != 0 {
					t.Error("uploaded must be 0")
				}
				out := make([]byte, 20+6)
				binary.BigEndian.PutUint32(out, 1)
				copy(out[4:], tid)
				binary.BigEndian.PutUint32(out[8:], 900)
				copy(out[20:], []byte{10, 0, 0, 7, 0x1A, 0xE1})
				pc.WriteTo(out, from)
			}
		}
	}()
	resp, err := announce(context.Background(), "udp://"+pc.LocalAddr().String()+"/announce", announceReq{Port: 6881, Left: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Peers) != 1 || resp.Peers[0].String() != "10.0.0.7:6881" || resp.Interval != 900*time.Second {
		t.Fatalf("%+v", resp)
	}
}

func TestMagnetRoundTrip(t *testing.T) {
	m := &MetaInfo{Name: "Belgesel Arşivi", Trackers: []string{"udp://t.example:80/announce"}}
	m.InfoHash[0] = 0xab
	s := m.Magnet()
	if !bytes.HasPrefix([]byte(s), []byte("magnet:?xt=urn:btih:ab00")) {
		t.Fatal(s)
	}
	back, err := ParseMagnet(s)
	if err != nil || back.InfoHash != m.InfoHash || back.Name != m.Name || len(back.Trackers) != 1 || back.Trackers[0] != m.Trackers[0] {
		t.Fatalf("%v %+v", err, back)
	}
}
