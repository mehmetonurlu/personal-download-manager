package torrent

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"errors"
	"io"
	"math"
	mrand "math/rand"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Client holds what all torrents share: our peer id, the DHT and peers
// remembered between the metadata lookup and the real download.
type Client struct {
	peerID [20]byte

	// NoDHT and NoTrackers are for tests (only explicitly given peers are used).
	NoDHT      bool
	NoTrackers bool
	// Port is what we tell trackers. We never listen: nobody can download from us.
	Port int

	dhtOnce sync.Once
	dht     *dht

	mu        sync.Mutex
	peerCache map[[20]byte][]netip.AddrPort
}

// NewClient creates a client.
func NewClient() *Client {
	c := &Client{Port: 6881, peerCache: map[[20]byte][]netip.AddrPort{}}
	copy(c.peerID[:], "-PD0110-")
	rand.Read(c.peerID[8:])
	return c
}

func (c *Client) getDHT() *dht {
	if c.NoDHT {
		return nil
	}
	c.dhtOnce.Do(func() {
		if d, err := newDHT(); err == nil {
			c.dht = d
		}
	})
	return c.dht
}

func (c *Client) rememberPeers(ih [20]byte, peers []netip.AddrPort) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(peers) > 300 {
		peers = peers[:300]
	}
	c.peerCache[ih] = peers
	if len(c.peerCache) > 50 {
		for k := range c.peerCache {
			if k != ih {
				delete(c.peerCache, k)
				break
			}
		}
	}
}

// Options control one download.
type Options struct {
	Dir       string // folder to save into (multi-file torrents get a sub folder)
	Files     []int  // indices of the files to download; nil = all
	StatePath string // where finished pieces are remembered (optional)
	// Stream prefers pieces in order (watching while downloading).
	Stream bool
	// RateLimit is the speed limit in bytes per second (0 = none).
	RateLimit int64
}

// Stats is a snapshot for the interface.
type Stats struct {
	Phase     string // "meta", "check", "download", "done"
	Name      string
	Total     int64 // bytes of the selected files
	Done      int64 // verified bytes of the selected files
	Speed     int64 // bytes per second
	Peers     int   // connected peers
	Seeds     int   // connected peers that have everything
	Known     int   // addresses we know
	Pieces    int
	HavePiece int
}

type pieceState struct {
	buf    []byte
	blocks []uint8 // 0 free, 1 requested, 2 received
	got    int
}

type peerInfo struct {
	fails     int
	nextTry   time.Time
	connected bool
	source    string
}

// Torrent is one running download.
type Torrent struct {
	c   *Client
	m   *MetaInfo
	opt Options

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu   sync.Mutex
	info *Info

	// metadata exchange (magnets)
	metaSize   int
	metaPieces [][]byte
	metaReq    map[int]time.Time
	gotInfo    chan struct{}
	metaOnly   bool

	have        []bool
	nHave       int
	wanted      []bool
	nWanted     int
	nWantedHave int
	wantBytes   []int64 // selected bytes inside each piece
	totalWant   int64
	doneWant    int64
	fileWanted  []bool
	active      map[int]*pieceState
	verifying   map[int]bool
	avail       []int
	maxActive   int
	readers     map[*Reader]int64
	pieceSignal chan struct{}

	peers   map[netip.AddrPort]*peer
	known   map[netip.AddrPort]*peerInfo
	dialing int

	files   map[int]*os.File
	filesMu sync.Mutex

	phase      string
	rx         int64 // payload bytes received
	speed      float64
	lim        rateLimiter
	trk        map[string]*TrackerStatus
	lastRx     int64
	stateDirty bool

	done    chan struct{}
	doneErr error
	once    sync.Once
}

// Start begins a download (or, for a magnet, first fetches the torrent's metadata).
func (c *Client) Start(m *MetaInfo, opt Options) *Torrent {
	return c.start(m, opt, false)
}

// FetchInfo gets a magnet's metadata from peers and fills m.Info / m.InfoBytes.
func (c *Client) FetchInfo(ctx context.Context, m *MetaInfo) error {
	if m.Info != nil {
		return nil
	}
	t := c.start(m, Options{}, true)
	defer t.Close()
	select {
	case <-t.gotInfo:
		t.mu.Lock()
		var peers []netip.AddrPort
		for a := range t.known {
			peers = append(peers, a)
		}
		t.mu.Unlock()
		c.rememberPeers(m.InfoHash, peers)
		return nil
	case <-ctx.Done():
		t.mu.Lock()
		n, known := len(t.peers), len(t.known)
		t.mu.Unlock()
		if known == 0 {
			return errors.New("nobody sharing this torrent was found")
		}
		if n == 0 {
			return errors.New("could not connect to the peers; try again a little later")
		}
		return errors.New("could not get the torrent information (timed out)")
	case <-t.done:
		return t.doneErr
	}
}

func (c *Client) start(m *MetaInfo, opt Options, metaOnly bool) *Torrent {
	ctx, cancel := context.WithCancel(context.Background())
	t := &Torrent{c: c, m: m, opt: opt, ctx: ctx, cancel: cancel, metaOnly: metaOnly,
		gotInfo: make(chan struct{}), metaReq: map[int]time.Time{}, active: map[int]*pieceState{},
		verifying: map[int]bool{}, readers: map[*Reader]int64{}, pieceSignal: make(chan struct{}),
		peers: map[netip.AddrPort]*peer{}, known: map[netip.AddrPort]*peerInfo{},
		files: map[int]*os.File{}, done: make(chan struct{}), phase: "meta"}
	t.lim.set(opt.RateLimit)
	hasInfo := m.Info != nil
	if hasInfo {
		if err := t.setInfoLocked(m.Info); err != nil {
			t.finish(err)
			return t
		}
	}
	t.addPeers(m.Peers, "magnet")
	c.mu.Lock()
	cached := c.peerCache[m.InfoHash]
	c.mu.Unlock()
	t.addPeers(cached, "cache")
	t.wg.Add(2)
	go t.discover()
	go t.loop()
	if hasInfo && !metaOnly {
		go t.prepare()
	}
	return t
}

// Done is closed when the download finished, failed or was stopped.
func (t *Torrent) Done() <-chan struct{} { return t.done }

// Err is the reason the torrent stopped (nil when complete).
func (t *Torrent) Err() error {
	select {
	case <-t.done:
		return t.doneErr
	default:
		return nil
	}
}

// Info returns the torrent's info (nil until known).
func (t *Torrent) Info() *Info {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.info
}

// FilePath returns where file i is saved.
func (t *Torrent) FilePath(i int) string {
	t.mu.Lock()
	info := t.info
	t.mu.Unlock()
	if info == nil || i < 0 || i >= len(info.Files) {
		return ""
	}
	return filePath(t.opt.Dir, info, i)
}

func filePath(dir string, info *Info, i int) string {
	if info.Multi {
		return filepath.Join(dir, info.Name, filepath.FromSlash(info.Files[i].Path))
	}
	return filepath.Join(dir, info.Files[i].Path)
}

// RootPath is the file (single-file torrent) or folder (multi-file) of the download.
func RootPath(dir string, info *Info) string {
	if info.Multi {
		return filepath.Join(dir, info.Name)
	}
	return filepath.Join(dir, info.Files[0].Path)
}

// Stats returns a snapshot.
func (t *Torrent) Stats() Stats {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := Stats{Phase: t.phase, Name: t.m.Name, Total: t.totalWant, Done: t.doneWant, Speed: int64(t.speed),
		Peers: len(t.peers), Known: len(t.known), HavePiece: t.nHave}
	if t.info != nil {
		s.Pieces = len(t.info.Pieces)
		for _, p := range t.peers {
			if p.haveAll || (len(p.bits) > 0 && countTrue(p.bits) == len(p.bits)) {
				s.Seeds++
			}
		}
	}
	return s
}

func countTrue(b []bool) int {
	n := 0
	for _, x := range b {
		if x {
			n++
		}
	}
	return n
}

// Close stops the torrent and closes its files. Nothing is deleted.
func (t *Torrent) Close() {
	t.finish(errStopped)
	t.wg.Wait()
	t.saveState()
	t.filesMu.Lock()
	for i, f := range t.files {
		f.Close()
		delete(t.files, i)
	}
	t.filesMu.Unlock()
}

var errStopped = errors.New("stopped")

// ErrStopped reports whether err means "stopped by us".
func ErrStopped(err error) bool { return errors.Is(err, errStopped) }

func (t *Torrent) finish(err error) {
	t.once.Do(func() {
		t.mu.Lock()
		t.doneErr = err
		if err == nil {
			t.phase = "done"
		}
		t.mu.Unlock()
		t.cancel()
		close(t.done)
	})
}

// ---------- info / pieces ----------

func (t *Torrent) setInfoLocked(info *Info) error {
	t.info = info
	if t.m.Name == "" {
		t.m.Name = info.Name
	}
	n := len(info.Pieces)
	t.have = make([]bool, n)
	t.wanted = make([]bool, n)
	t.wantBytes = make([]int64, n)
	t.avail = make([]int, n)
	t.fileWanted = make([]bool, len(info.Files))
	if t.opt.Files == nil {
		for i := range t.fileWanted {
			t.fileWanted[i] = true
		}
	} else {
		for _, i := range t.opt.Files {
			if i >= 0 && i < len(info.Files) {
				t.fileWanted[i] = true
			}
		}
	}
	for i, f := range info.Files {
		if !t.fileWanted[i] || f.Length == 0 {
			continue
		}
		first := int(f.Offset / info.PieceLength)
		last := int((f.Offset + f.Length - 1) / info.PieceLength)
		for p := first; p <= last; p++ {
			ps := int64(p) * info.PieceLength
			pe := ps + info.PieceSize(p)
			lo, hi := max64(ps, f.Offset), min64(pe, f.Offset+f.Length)
			t.wantBytes[p] += hi - lo
			if !t.wanted[p] {
				t.wanted[p] = true
				t.nWanted++
			}
		}
		t.totalWant += f.Length
	}
	t.maxActive = int(clamp64((96<<20)/info.PieceLength, 4, 64))
	// peers that sent a bitfield before we knew the size
	for _, p := range t.peers {
		if p.haveAll {
			for i := range t.avail {
				t.avail[i]++
			}
		} else if p.rawBits != nil {
			t.peerBitfieldLocked(p, p.rawBits)
			p.rawBits = nil
		}
	}
	return nil
}

// prepare loads the saved progress (or checks files already on disk), then downloads.
func (t *Torrent) prepare() {
	t.mu.Lock()
	t.phase = "check"
	info := t.info
	t.mu.Unlock()
	loaded := t.loadState()
	if !loaded {
		t.checkExisting(info)
	}
	t.mu.Lock()
	if t.nWantedHave == t.nWanted {
		t.mu.Unlock()
		t.finish(nil)
		return
	}
	t.phase = "download"
	peers := make([]*peer, 0, len(t.peers))
	for _, p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()
	for _, p := range peers {
		t.updateInterest(p)
		t.fill(p)
	}
}

func (t *Torrent) markHaveLocked(i int) {
	if t.have[i] {
		return
	}
	t.have[i] = true
	t.nHave++
	if t.wanted[i] {
		t.nWantedHave++
		t.doneWant += t.wantBytes[i]
	}
	t.stateDirty = true
	close(t.pieceSignal)
	t.pieceSignal = make(chan struct{})
}

// state file: "HZT1" + info hash + bitfield
func (t *Torrent) saveState() {
	if t.opt.StatePath == "" {
		return
	}
	t.mu.Lock()
	if t.info == nil || !t.stateDirty {
		t.mu.Unlock()
		return
	}
	t.stateDirty = false
	b := make([]byte, 24+(len(t.have)+7)/8)
	copy(b, "HZT1")
	copy(b[4:], t.m.InfoHash[:])
	for i, h := range t.have {
		if h {
			b[24+i/8] |= 0x80 >> (i % 8)
		}
	}
	t.mu.Unlock()
	os.MkdirAll(filepath.Dir(t.opt.StatePath), 0o755)
	tmp := t.opt.StatePath + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, t.opt.StatePath)
	}
}

func (t *Torrent) loadState() bool {
	if t.opt.StatePath == "" {
		return false
	}
	b, err := os.ReadFile(t.opt.StatePath)
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil || len(b) != 24+(len(t.have)+7)/8 || string(b[:4]) != "HZT1" || string(b[4:24]) != string(t.m.InfoHash[:]) {
		return false
	}
	// a file deleted meanwhile makes its pieces missing again
	missing := make([]bool, len(t.info.Files))
	for i := range t.info.Files {
		if t.fileWanted[i] {
			if st, err := os.Stat(filePath(t.opt.Dir, t.info, i)); err != nil || st.Size() != t.info.Files[i].Length {
				missing[i] = true
			}
		}
	}
	for i := range t.have {
		if b[24+i/8]&(0x80>>(i%8)) == 0 {
			continue
		}
		ok := true
		t.overlaps(i, func(fi int, _, _, _ int64) {
			if missing[fi] {
				ok = false
			}
		})
		if ok {
			t.markHaveLocked(i)
		}
	}
	t.stateDirty = false
	return true
}

// checkExisting hashes pieces of files that already exist (re-adding a torrent
// to the same folder continues instead of starting over).
func (t *Torrent) checkExisting(info *Info) {
	any := false
	for i := range info.Files {
		if t.fileWanted[i] {
			if _, err := os.Stat(filePath(t.opt.Dir, info, i)); err == nil {
				any = true
			}
		}
	}
	if !any {
		return
	}
	buf := make([]byte, info.PieceLength)
	for i := range info.Pieces {
		if t.ctx.Err() != nil {
			return
		}
		t.mu.Lock()
		want := t.wanted[i]
		t.mu.Unlock()
		if !want {
			continue
		}
		n := info.PieceSize(i)
		if !t.readPiece(i, buf[:n]) {
			continue
		}
		if sha1.Sum(buf[:n]) == info.Pieces[i] {
			t.mu.Lock()
			t.markHaveLocked(i)
			t.mu.Unlock()
		}
	}
}

// overlaps calls fn for each file part inside piece i: file index, offset in
// the file, offset in the piece, length.
func (t *Torrent) overlaps(i int, fn func(fi int, fileOff, pieceOff, n int64)) {
	info := t.info
	ps := int64(i) * info.PieceLength
	pe := ps + info.PieceSize(i)
	j := sort.Search(len(info.Files), func(k int) bool { return info.Files[k].Offset+info.Files[k].Length > ps })
	for ; j < len(info.Files); j++ {
		f := info.Files[j]
		if f.Offset >= pe {
			break
		}
		lo, hi := max64(ps, f.Offset), min64(pe, f.Offset+f.Length)
		if hi > lo {
			fn(j, lo-f.Offset, lo-ps, hi-lo)
		}
	}
}

func (t *Torrent) file(fi int, create bool) (*os.File, error) {
	t.filesMu.Lock()
	defer t.filesMu.Unlock()
	if f := t.files[fi]; f != nil {
		return f, nil
	}
	p := filePath(t.opt.Dir, t.info, fi)
	flag := os.O_RDWR
	if create {
		flag |= os.O_CREATE
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(p, flag, 0o644)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err == nil && st.Size() < t.info.Files[fi].Length {
		f.Truncate(t.info.Files[fi].Length) // full size from the start: players see the real length
	}
	t.files[fi] = f
	return f, nil
}

// readPiece reads piece i from disk (only when every part of it is in a selected file).
func (t *Torrent) readPiece(i int, buf []byte) bool {
	ok := true
	t.overlaps(i, func(fi int, fo, po, n int64) {
		if !ok {
			return
		}
		if !t.fileWanted[fi] {
			ok = false
			return
		}
		f, err := t.file(fi, false)
		if err != nil {
			ok = false
			return
		}
		if _, err := f.ReadAt(buf[po:po+n], fo); err != nil {
			ok = false
		}
	})
	return ok
}

func (t *Torrent) writePiece(i int, buf []byte) error {
	if t.ctx.Err() != nil {
		return errStopped
	}
	var werr error
	t.overlaps(i, func(fi int, fo, po, n int64) {
		if werr != nil || !t.fileWanted[fi] {
			return // parts of files the user didn't select are thrown away
		}
		f, err := t.file(fi, true)
		if err != nil {
			werr = err
			return
		}
		if _, err := f.WriteAt(buf[po:po+n], fo); err != nil {
			werr = err
		}
	})
	return werr
}

// ---------- peers ----------

func (t *Torrent) addPeers(addrs []netip.AddrPort, source string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, a := range addrs {
		if !a.IsValid() || a.Port() == 0 || a.Addr().IsUnspecified() {
			continue
		}
		a = netip.AddrPortFrom(a.Addr().Unmap(), a.Port())
		if _, ok := t.known[a]; !ok && len(t.known) < 3000 {
			t.known[a] = &peerInfo{source: source}
		}
	}
}

func (t *Torrent) addPeer(p *peer) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.dialing--
	if t.ctx.Err() != nil || t.peers[p.addr] != nil {
		if pi := t.known[p.addr]; pi != nil && t.peers[p.addr] == nil {
			pi.connected = false
		}
		return false
	}
	t.peers[p.addr] = p
	if pi := t.known[p.addr]; pi != nil {
		pi.connected = true
		pi.fails = 0
	}
	return true
}

func (t *Torrent) peerFailed(a netip.AddrPort, wasConnected bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !wasConnected {
		t.dialing--
	}
	if pi := t.known[a]; pi != nil {
		pi.connected = false
		if wasConnected {
			pi.nextTry = time.Now().Add(45 * time.Second)
		} else {
			pi.fails++
			if pi.fails > 6 {
				delete(t.known, a)
				return
			}
			pi.nextTry = time.Now().Add(time.Duration(20<<pi.fails) * time.Second)
		}
	}
}

func (t *Torrent) removePeer(p *peer) {
	p.conn.Close()
	t.mu.Lock()
	p.closed = true
	if t.peers[p.addr] == p {
		delete(t.peers, p.addr)
	}
	t.releaseRequestsLocked(p)
	if t.info != nil {
		if p.haveAll {
			for i := range t.avail {
				t.avail[i]--
			}
		} else {
			for i, h := range p.bits {
				if h && i < len(t.avail) {
					t.avail[i]--
				}
			}
		}
	}
	t.metaReqDropLocked(p)
	t.mu.Unlock()
	t.peerFailed(p.addr, true)
}

func (t *Torrent) metaReqDropLocked(p *peer) {
	if p.metaReq > 0 {
		// let other peers ask for the pieces this one never sent
		for k := range t.metaReq {
			delete(t.metaReq, k)
		}
	}
}

func (t *Torrent) afterConnect(p *peer) {
	t.requestMetadata(p)
}

func (t *Torrent) peerHaveLocked(p *peer, i int) bool {
	if t.info == nil {
		return true // can't tell yet; the bitfield will follow
	}
	if i < 0 || i >= len(t.info.Pieces) {
		return false
	}
	if p.bits == nil {
		p.bits = make([]bool, len(t.info.Pieces))
	}
	if !p.bits[i] && !p.haveAll {
		p.bits[i] = true
		t.avail[i]++
	}
	return true
}

func (t *Torrent) peerBitfieldLocked(p *peer, b []byte) bool {
	if p.haveAll {
		return true // it already said it has everything
	}
	if t.info == nil {
		p.rawBits = append([]byte(nil), b...)
		return true
	}
	n := len(t.info.Pieces)
	if len(b) < (n+7)/8 {
		return false
	}
	if p.bits != nil {
		for i, h := range p.bits {
			if h {
				t.avail[i]--
			}
		}
	}
	p.bits = make([]bool, n)
	for i := 0; i < n; i++ {
		if b[i/8]&(0x80>>(i%8)) != 0 {
			p.bits[i] = true
			t.avail[i]++
		}
	}
	return true
}

// updateInterest tells the peer we're interested once it has something we need.
func (t *Torrent) updateInterest(p *peer) {
	t.mu.Lock()
	if t.info == nil || p.interested || t.metaOnly || t.phase != "download" {
		t.mu.Unlock()
		return
	}
	want := false
	for i := range t.wanted {
		if t.wanted[i] && !t.have[i] && p.has(i) {
			want = true
			break
		}
	}
	if want {
		p.interested = true
	}
	t.mu.Unlock()
	if want {
		p.send(frame(msgInterested, nil))
	}
}

// peerTick runs every 15 s per peer: drops requests that took too long.
// Returns true when the connection is useless and should be closed.
func (t *Torrent) peerTick(p *peer) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	for k, at := range p.reqs {
		if now.Sub(at) > 45*time.Second {
			delete(p.reqs, k)
			t.freeBlockLocked(k)
			if p.pipeline > 4 {
				p.pipeline /= 2
			}
		}
	}
	if t.info != nil && t.phase == "download" {
		// connected for a while but has nothing we want, or never unchokes us
		idle := now.Sub(p.lastGot) > 3*time.Minute && now.Sub(p.connectedAt) > 3*time.Minute
		if idle && len(t.peers) > 20 {
			return true
		}
	}
	return false
}

func (t *Torrent) freeBlockLocked(k blockKey) {
	if ps := t.active[k.piece]; ps != nil {
		b := k.begin / blockSize
		if b < len(ps.blocks) && ps.blocks[b] == 1 {
			ps.blocks[b] = 0
		}
	}
}

func (t *Torrent) releaseRequestsLocked(p *peer) {
	for k := range p.reqs {
		delete(p.reqs, k)
		t.freeBlockLocked(k)
	}
}

// ---------- requesting blocks ----------

// fill sends as many block requests to p as its pipeline allows.
func (t *Torrent) fill(p *peer) {
	t.mu.Lock()
	if t.info == nil || p.choked || p.closed || t.metaOnly || t.phase != "download" {
		t.mu.Unlock()
		return
	}
	var msgs []byte
	for len(p.reqs) < p.pipeline {
		if !t.lim.take(blockSize) {
			break // speed limit: ask for more a little later
		}
		k, n, ok := t.pickLocked(p)
		if !ok {
			t.lim.give(blockSize)
			break
		}
		p.reqs[k] = time.Now()
		msgs = append(msgs, requestMsg(k.piece, k.begin, n)...)
	}
	t.mu.Unlock()
	if len(msgs) > 0 {
		if p.send(msgs) != nil {
			p.conn.Close()
		}
	}
}

func (t *Torrent) fillAll() {
	t.mu.Lock()
	peers := make([]*peer, 0, len(t.peers))
	for _, p := range t.peers {
		if !p.choked {
			peers = append(peers, p)
		}
	}
	t.mu.Unlock()
	for _, p := range peers {
		t.fill(p)
	}
}

func (t *Torrent) blockLen(piece, begin int) int {
	size := int(t.info.PieceSize(piece))
	if begin+blockSize > size {
		return size - begin
	}
	return blockSize
}

func (t *Torrent) newPieceLocked(i int) *pieceState {
	size := t.info.PieceSize(i)
	ps := &pieceState{buf: make([]byte, size), blocks: make([]uint8, (size+blockSize-1)/blockSize)}
	t.active[i] = ps
	return ps
}

// freeBlock returns a block of piece i that p can ask for.
// dup allows blocks another peer already asked for (end game / urgent pieces).
func (t *Torrent) freeBlockOf(p *peer, i int, ps *pieceState, dup bool) (blockKey, int, bool) {
	for b, st := range ps.blocks {
		k := blockKey{i, b * blockSize}
		if st == 0 || (dup && st == 1 && p.reqs[k].IsZero()) {
			if st == 0 {
				ps.blocks[b] = 1
			}
			return k, t.blockLen(i, k.begin), true
		}
	}
	return blockKey{}, 0, false
}

func (t *Torrent) pickLocked(p *peer) (blockKey, int, bool) {
	info := t.info
	// 1) what a player is waiting for: pieces in order from each reader's position
	if len(t.readers) > 0 {
		window := max64(32<<20, 3*info.PieceLength)
		var best []int
		for r, pos := range t.readers {
			f := info.Files[r.file]
			end := min64(pos+window, f.Offset+f.Length)
			for off := pos; off < end; off += info.PieceLength {
				i := int(off / info.PieceLength)
				if i < len(t.have) && !t.have[i] && !t.verifying[i] && p.has(i) {
					best = append(best, i)
				}
			}
		}
		for n, i := range best {
			ps := t.active[i]
			if ps == nil {
				ps = t.newPieceLocked(i)
			}
			// the very next pieces are urgent: ask several peers for the same blocks
			if k, l, ok := t.freeBlockOf(p, i, ps, n < 2); ok {
				return k, l, true
			}
		}
	}
	// 2) pieces already started
	var started []int
	for i := range t.active {
		if p.has(i) {
			started = append(started, i)
		}
	}
	sort.Ints(started)
	for _, i := range started {
		if k, l, ok := t.freeBlockOf(p, i, t.active[i], false); ok {
			return k, l, true
		}
	}
	// 3) a new piece: in order when streaming, else the rarest one
	if len(t.active) < t.maxActive {
		best, bestAvail := -1, math.MaxInt
		n := len(t.have)
		start := 0
		if !t.opt.Stream && n > 0 {
			start = mrand.Intn(n)
		}
		for j := 0; j < n; j++ {
			i := (start + j) % n
			if !t.wanted[i] || t.have[i] || t.active[i] != nil || t.verifying[i] || !p.has(i) {
				continue
			}
			if t.opt.Stream {
				best = i
				break
			}
			if a := t.avail[i]; a < bestAvail {
				best, bestAvail = i, a
				if a <= 1 {
					break
				}
			}
		}
		if best >= 0 {
			if k, l, ok := t.freeBlockOf(p, best, t.newPieceLocked(best), false); ok {
				return k, l, true
			}
		}
	}
	// 4) end game: everything left is already requested; ask this peer too
	if t.nWanted-t.nWantedHave <= len(t.active)+len(t.verifying) {
		for _, i := range started {
			if k, l, ok := t.freeBlockOf(p, i, t.active[i], true); ok {
				return k, l, true
			}
		}
	}
	return blockKey{}, 0, false
}

func (t *Torrent) gotBlock(p *peer, i, begin int, data []byte) {
	t.mu.Lock()
	k := blockKey{i, begin}
	delete(p.reqs, k)
	p.lastGot = time.Now()
	t.rx += int64(len(data))
	p.gotBytes += int64(len(data))
	if p.pipeline < 64 && p.gotBytes > int64(p.pipeline)*blockSize*4 {
		p.pipeline += 4
	}
	ps := t.active[i]
	if ps == nil || begin%blockSize != 0 || begin/blockSize >= len(ps.blocks) || len(data) != t.blockLen(i, begin) {
		t.mu.Unlock()
		return
	}
	b := begin / blockSize
	if ps.blocks[b] == 2 {
		t.mu.Unlock()
		return // duplicate (end game)
	}
	copy(ps.buf[begin:], data)
	ps.blocks[b] = 2
	ps.got++
	if ps.got < len(ps.blocks) {
		t.mu.Unlock()
		return
	}
	// complete: verify and write without holding the lock
	delete(t.active, i)
	t.verifying[i] = true
	hash := t.info.Pieces[i]
	t.mu.Unlock()

	ok := sha1.Sum(ps.buf) == hash
	var werr error
	if ok {
		werr = t.writePiece(i, ps.buf)
	}
	t.mu.Lock()
	delete(t.verifying, i)
	if ok && werr == nil {
		t.markHaveLocked(i)
	}
	done := t.nWanted > 0 && t.nWantedHave == t.nWanted
	t.mu.Unlock()
	if werr != nil {
		if !errors.Is(werr, errStopped) {
			t.finish(errors.New("could not write to disk: " + werr.Error()))
		}
		return
	}
	if done {
		t.saveState()
		t.finish(nil)
		return
	}
	// tell the others they may ask for the next piece now
	go t.fillAll()
}

// ---------- metadata exchange (BEP 9) ----------

func (t *Torrent) requestMetadata(p *peer) {
	t.mu.Lock()
	if t.info != nil || p.extIDs["ut_metadata"] == 0 || p.metaSize == 0 || p.metaRejects >= 3 {
		t.mu.Unlock()
		return
	}
	if p.metaReq > 0 && time.Since(p.metaAt) > 20*time.Second {
		p.metaReq = 0 // it never answered those: they don't count any more
	}
	if t.metaSize == 0 {
		t.metaSize = p.metaSize
		t.metaPieces = make([][]byte, (t.metaSize+blockSize-1)/blockSize)
	}
	if p.metaSize != t.metaSize {
		t.mu.Unlock()
		return
	}
	var msgs []byte
	now := time.Now()
	for i := range t.metaPieces {
		if p.metaReq >= 4 {
			break
		}
		if t.metaPieces[i] != nil {
			continue
		}
		if at, ok := t.metaReq[i]; ok && now.Sub(at) < 8*time.Second {
			continue
		}
		t.metaReq[i] = now
		p.metaReq++
		p.metaAt = now
		msgs = append(msgs, extMsg(p.extIDs["ut_metadata"], bencode(map[string]interface{}{"msg_type": 0, "piece": i}))...)
	}
	t.mu.Unlock()
	if len(msgs) > 0 {
		p.send(msgs)
	}
}

// retryMetadata asks the connected peers again while the torrent's info is still missing.
func (t *Torrent) retryMetadata() {
	t.mu.Lock()
	if t.info != nil {
		t.mu.Unlock()
		return
	}
	peers := make([]*peer, 0, len(t.peers))
	for _, p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()
	for _, p := range peers {
		t.requestMetadata(p)
	}
}

func (t *Torrent) gotMetadata(p *peer, i int, data []byte) {
	t.mu.Lock()
	if p.metaReq > 0 {
		p.metaReq--
	}
	if t.info != nil || i < 0 || i >= len(t.metaPieces) || t.metaPieces[i] != nil {
		t.mu.Unlock()
		return
	}
	want := blockSize
	if i == len(t.metaPieces)-1 {
		want = t.metaSize - i*blockSize
	}
	if len(data) != want {
		t.mu.Unlock()
		return
	}
	t.metaPieces[i] = append([]byte(nil), data...)
	delete(t.metaReq, i)
	for _, mp := range t.metaPieces {
		if mp == nil {
			t.mu.Unlock()
			return
		}
	}
	var raw []byte
	for _, mp := range t.metaPieces {
		raw = append(raw, mp...)
	}
	if sha1.Sum(raw) != t.m.InfoHash {
		// someone sent garbage: start over
		t.metaSize, t.metaPieces = 0, nil
		t.mu.Unlock()
		return
	}
	info, err := ParseInfo(raw)
	if err != nil {
		t.mu.Unlock()
		t.finish(err)
		return
	}
	t.m.Info, t.m.InfoBytes = info, raw
	t.setInfoLocked(info)
	close(t.gotInfo)
	metaOnly := t.metaOnly
	t.mu.Unlock()
	if !metaOnly {
		go t.prepare()
	}
}

// ---------- background work ----------

// discover finds peers: trackers, the DHT and peer exchange.
func (t *Torrent) discover() {
	defer t.wg.Done()
	if !t.c.NoTrackers {
		t.mu.Lock()
		trackers := append([]string(nil), t.m.Trackers...)
		t.mu.Unlock()
		for _, tr := range trackers {
			go t.trackerLoop(tr)
		}
	}
	d := t.c.getDHT()
	if d == nil {
		return
	}
	for {
		ctx, cancel := context.WithTimeout(t.ctx, 60*time.Second)
		d.getPeers(ctx, t.m.InfoHash, func(p []netip.AddrPort) { t.addPeers(p, "dht") })
		cancel()
		// look again later, sooner while we have few peers
		wait := 5 * time.Minute
		t.mu.Lock()
		if len(t.peers) < 10 {
			wait = time.Minute
		}
		t.mu.Unlock()
		select {
		case <-t.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (t *Torrent) trackerLoop(tr string) {
	event := "started"
	fails := 0
	for {
		t.mu.Lock()
		left := t.totalWant - t.doneWant
		if t.info == nil {
			left = 1 << 20
		}
		req := announceReq{InfoHash: t.m.InfoHash, PeerID: t.c.peerID, Port: t.c.Port, Downloaded: t.rx, Left: left, Event: event}
		t.mu.Unlock()
		ctx, cancel := context.WithTimeout(t.ctx, 45*time.Second)
		resp, err := announce(ctx, tr, req)
		cancel()
		if t.ctx.Err() == nil {
			n := 0
			if resp != nil {
				n = len(resp.Peers)
			}
			t.setTrackerStatus(tr, n, err)
		}
		wait := 30 * time.Minute
		if err != nil {
			fails++
			wait = time.Duration(min64(int64(30<<fails), 1800)) * time.Second
			if fails > 8 {
				return
			}
		} else {
			fails = 0
			event = ""
			t.addPeers(resp.Peers, "tracker")
			wait = resp.Interval
			if wait < 2*time.Minute {
				wait = 2 * time.Minute
			}
			t.mu.Lock()
			if len(t.peers) < 10 && wait > 5*time.Minute {
				wait = 5 * time.Minute
			}
			t.mu.Unlock()
		}
		select {
		case <-t.ctx.Done():
			// tell the tracker we left (best effort, never blocks shutdown for long)
			if event == "" {
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
					defer cancel()
					req.Event = "stopped"
					announce(ctx, tr, req)
				}()
			}
			return
		case <-time.After(wait):
		}
	}
}

// loop connects to peers, measures speed and saves progress.
func (t *Torrent) loop() {
	defer t.wg.Done()
	tk := time.NewTicker(500 * time.Millisecond)
	defer tk.Stop()
	n := 0
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-tk.C:
		}
		n++
		t.connectMore()
		if n%4 == 0 {
			t.retryMetadata() // magnets: ask again for pieces nobody delivered
		}
		if t.lim.limited() {
			go t.fillAll() // the bucket filled up again
		}
		if n%2 == 0 {
			t.mu.Lock()
			cur := float64(t.rx-t.lastRx) / 1.0
			t.lastRx = t.rx
			t.speed = t.speed*0.6 + cur*0.4
			t.mu.Unlock()
		}
		if n%20 == 0 {
			t.saveState()
			t.fillAll() // in case something got stuck
		}
	}
}

const maxPeers = 55

func (t *Torrent) connectMore() {
	t.mu.Lock()
	now := time.Now()
	var todo []netip.AddrPort
	for a, pi := range t.known {
		if len(t.peers)+t.dialing+len(todo) >= maxPeers || t.dialing+len(todo) >= 25 {
			break
		}
		if pi.connected || now.Before(pi.nextTry) || t.peers[a] != nil {
			continue
		}
		pi.connected = true // being dialled
		pi.nextTry = now.Add(time.Minute)
		todo = append(todo, a)
	}
	t.dialing += len(todo)
	t.mu.Unlock()
	for _, a := range todo {
		go t.runPeer(a)
	}
}

// ---------- streaming ----------

// Reader reads one file of the torrent, waiting for pieces and asking for them
// in playback order. It is an io.ReadSeeker, so http.ServeContent can use it.
// It keeps working after the download finished.
type Reader struct {
	t    *Torrent
	file int
	pos  int64
	ctx  context.Context
	fh   *os.File
}

// NewReader opens file i for streaming. Close it when done.
func (t *Torrent) NewReader(ctx context.Context, i int) (*Reader, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.info == nil || i < 0 || i >= len(t.info.Files) {
		return nil, errors.New("file not found")
	}
	if !t.fileWanted[i] {
		return nil, errors.New("this file was not selected for download")
	}
	r := &Reader{t: t, file: i, ctx: ctx}
	t.readers[r] = t.info.Files[i].Offset
	return r, nil
}

// Close releases the reader.
func (r *Reader) Close() error {
	r.t.mu.Lock()
	delete(r.t.readers, r)
	r.t.mu.Unlock()
	if r.fh != nil {
		r.fh.Close()
	}
	return nil
}

// Length is the file's size.
func (r *Reader) Length() int64 {
	return r.t.info.Files[r.file].Length
}

func (r *Reader) Seek(off int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		off += r.pos
	case io.SeekEnd:
		off += r.Length()
	}
	if off < 0 {
		return 0, errors.New("invalid position")
	}
	r.pos = off
	r.mark()
	return off, nil
}

// mark moves this reader's priority window to its position.
func (r *Reader) mark() {
	f := r.t.info.Files[r.file]
	r.t.mu.Lock()
	if _, ok := r.t.readers[r]; ok {
		r.t.readers[r] = f.Offset + min64(r.pos, max64(f.Length-1, 0))
	}
	r.t.mu.Unlock()
}

func (r *Reader) Read(b []byte) (int, error) {
	t := r.t
	f := t.info.Files[r.file]
	if r.pos >= f.Length {
		return 0, io.EOF
	}
	if len(b) == 0 {
		return 0, nil
	}
	abs := f.Offset + r.pos
	i := int(abs / t.info.PieceLength)
	r.mark()
	asked := false
	for {
		t.mu.Lock()
		ok := t.have[i]
		sig := t.pieceSignal
		t.mu.Unlock()
		if ok {
			break
		}
		if !asked {
			asked = true
			go t.fillAll() // the window moved: ask for these pieces now
		}
		select {
		case <-sig:
		case <-r.ctx.Done():
			return 0, r.ctx.Err()
		case <-t.done:
			t.mu.Lock()
			ok := t.have[i]
			t.mu.Unlock()
			if !ok {
				return 0, errors.New("the torrent has stopped")
			}
		case <-time.After(2 * time.Second):
			go t.fillAll()
		}
	}
	pieceEnd := int64(i)*t.info.PieceLength + t.info.PieceSize(i)
	n := min64(int64(len(b)), min64(pieceEnd-abs, f.Length-r.pos))
	if r.fh == nil {
		fh, err := os.Open(filePath(t.opt.Dir, t.info, r.file))
		if err != nil {
			return 0, err
		}
		r.fh = fh
	}
	m, err := r.fh.ReadAt(b[:n], r.pos)
	r.pos += int64(m)
	if err == io.EOF && m > 0 {
		err = nil
	}
	return m, err
}

// ---------- small helpers ----------

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func clamp64(v, lo, hi int64) int64 {
	return max64(lo, min64(hi, v))
}
