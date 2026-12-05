package torrent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"
)

const (
	msgChoke         = 0
	msgUnchoke       = 1
	msgInterested    = 2
	msgNotInterested = 3
	msgHave          = 4
	msgBitfield      = 5
	msgRequest       = 6
	msgPiece         = 7
	msgCancel        = 8
	msgExtended      = 20

	blockSize = 16 * 1024
	// our local ids for extension messages (BEP 10)
	extMetadata = 1
	extPex      = 2

	maxMsg = 2 << 20
)

const protocolName = "BitTorrent protocol"

type blockKey struct {
	piece int
	begin int
}

// peer is one connection. All fields except conn/w/wmu are guarded by the torrent's mutex.
type peer struct {
	addr netip.AddrPort
	conn net.Conn
	w    *bufio.Writer
	wmu  sync.Mutex

	choked      bool // the peer is choking us
	interested  bool // we told the peer we're interested
	bits        []bool
	rawBits     []byte // bitfield received before we knew the torrent's size
	haveAll     bool
	extIDs      map[string]int // their ids for extension messages
	metaSize    int
	metaReq     int       // outstanding metadata requests to this peer
	metaAt      time.Time // when we last asked it for metadata
	metaRejects int       // how often it said no
	reqs        map[blockKey]time.Time
	pipeline    int
	gotBytes    int64
	lastGot     time.Time
	connectedAt time.Time
	client      string
	closed      bool
}

func (p *peer) has(i int) bool {
	if p.haveAll {
		return true
	}
	return i < len(p.bits) && p.bits[i]
}

func (p *peer) send(msg []byte) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	p.conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
	if _, err := p.w.Write(msg); err != nil {
		return err
	}
	return p.w.Flush()
}

func frame(id byte, payload []byte) []byte {
	b := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(b, uint32(1+len(payload)))
	b[4] = id
	copy(b[5:], payload)
	return b
}

func requestMsg(piece, begin, length int) []byte {
	var p [12]byte
	binary.BigEndian.PutUint32(p[0:], uint32(piece))
	binary.BigEndian.PutUint32(p[4:], uint32(begin))
	binary.BigEndian.PutUint32(p[8:], uint32(length))
	return frame(msgRequest, p[:])
}

func extMsg(id int, payload []byte) []byte {
	return frame(msgExtended, append([]byte{byte(id)}, payload...))
}

// handshake opens the connection and exchanges the BitTorrent handshake.
func handshake(ctx context.Context, addr netip.AddrPort, ih, peerID [20]byte) (net.Conn, bool, error) {
	d := net.Dialer{Timeout: 7 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr.String())
	if err != nil {
		return nil, false, err
	}
	conn.SetDeadline(time.Now().Add(12 * time.Second))
	var hs bytes.Buffer
	hs.WriteByte(byte(len(protocolName)))
	hs.WriteString(protocolName)
	reserved := [8]byte{}
	reserved[5] |= 0x10 // extension protocol (BEP 10)
	hs.Write(reserved[:])
	hs.Write(ih[:])
	hs.Write(peerID[:])
	if _, err := conn.Write(hs.Bytes()); err != nil {
		conn.Close()
		return nil, false, err
	}
	resp := make([]byte, 68)
	if _, err := io.ReadFull(conn, resp); err != nil {
		conn.Close()
		return nil, false, err
	}
	if resp[0] != 19 || string(resp[1:20]) != protocolName || !bytes.Equal(resp[28:48], ih[:]) {
		conn.Close()
		return nil, false, errors.New("el sıkışma geçersiz")
	}
	if bytes.Equal(resp[48:68], peerID[:]) {
		conn.Close()
		return nil, false, errors.New("kendimize bağlandık")
	}
	conn.SetDeadline(time.Time{})
	return conn, resp[25]&0x10 != 0, nil
}

// readMsg reads one length-prefixed message. A nil slice is a keep-alive.
func readMsg(r *bufio.Reader, buf []byte) ([]byte, error) {
	var lb [4]byte
	if _, err := io.ReadFull(r, lb[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(lb[:])
	if n == 0 {
		return nil, nil
	}
	if n > maxMsg {
		return nil, errors.New("çok büyük mesaj")
	}
	if int(n) > cap(buf) {
		buf = make([]byte, n)
	}
	buf = buf[:n]
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// runPeer drives one connection until it fails or the torrent stops.
func (t *Torrent) runPeer(addr netip.AddrPort) {
	conn, ext, err := handshake(t.ctx, addr, t.m.InfoHash, t.c.peerID)
	if err != nil {
		t.peerFailed(addr, false)
		return
	}
	p := &peer{addr: addr, conn: conn, w: bufio.NewWriterSize(conn, 32<<10), choked: true,
		reqs: map[blockKey]time.Time{}, pipeline: 32, connectedAt: time.Now(), lastGot: time.Now()}
	if !t.addPeer(p) {
		conn.Close()
		return
	}
	defer t.removePeer(p)
	stop := context.AfterFunc(t.ctx, func() { conn.Close() })
	defer stop()

	if ext {
		hs := map[string]interface{}{
			"m":    map[string]interface{}{"ut_metadata": extMetadata, "ut_pex": extPex},
			"v":    "Hizli Indir",
			"reqq": 250,
		}
		if p.send(extMsg(0, bencode(hs))) != nil {
			return
		}
	}
	t.afterConnect(p)

	// keep-alive and request time-outs
	go func() {
		tk := time.NewTicker(15 * time.Second)
		defer tk.Stop()
		n := 0
		for {
			select {
			case <-tk.C:
			case <-t.ctx.Done():
				return
			}
			if t.peerTick(p) {
				conn.Close()
				return
			}
			n++
			if n%6 == 0 && p.send([]byte{0, 0, 0, 0}) != nil {
				conn.Close()
				return
			}
		}
	}()

	r := bufio.NewReaderSize(conn, 64<<10)
	buf := make([]byte, 0, blockSize+64)
	for {
		conn.SetReadDeadline(time.Now().Add(3 * time.Minute))
		msg, err := readMsg(r, buf)
		if err != nil {
			return
		}
		if msg == nil {
			continue
		}
		if !t.handleMsg(p, msg) {
			return
		}
	}
}

// handleMsg processes one message; false closes the connection.
func (t *Torrent) handleMsg(p *peer, msg []byte) bool {
	id, pl := msg[0], msg[1:]
	switch id {
	case msgChoke:
		t.mu.Lock()
		p.choked = true
		t.releaseRequestsLocked(p)
		t.mu.Unlock()
	case msgUnchoke:
		t.mu.Lock()
		p.choked = false
		t.mu.Unlock()
		t.fill(p)
	case msgHave:
		if len(pl) != 4 {
			return false
		}
		i := int(binary.BigEndian.Uint32(pl))
		t.mu.Lock()
		ok := t.peerHaveLocked(p, i)
		t.mu.Unlock()
		if !ok {
			return false
		}
		t.updateInterest(p)
		t.fill(p)
	case msgBitfield:
		t.mu.Lock()
		ok := t.peerBitfieldLocked(p, pl)
		t.mu.Unlock()
		if !ok {
			return false
		}
		t.updateInterest(p)
	case 14: // have all (fast extension; harmless to understand)
		t.mu.Lock()
		if !p.haveAll {
			if t.info != nil {
				for i := range t.avail {
					if !(i < len(p.bits) && p.bits[i]) { // pieces it announced before are counted already
						t.avail[i]++
					}
				}
			}
			p.haveAll, p.bits, p.rawBits = true, nil, nil
		}
		t.mu.Unlock()
		t.updateInterest(p)
	case msgPiece:
		if len(pl) < 8 {
			return false
		}
		idx := int(binary.BigEndian.Uint32(pl))
		begin := int(binary.BigEndian.Uint32(pl[4:]))
		t.gotBlock(p, idx, begin, pl[8:])
		t.fill(p)
	case msgExtended:
		if len(pl) < 1 {
			return false
		}
		return t.handleExt(p, pl[0], pl[1:])
	case msgRequest, msgInterested, msgNotInterested, msgCancel:
		// we never upload: requests and interest from the peer are ignored
	}
	return true
}

func (t *Torrent) handleExt(p *peer, id byte, pl []byte) bool {
	switch id {
	case 0: // extended handshake
		v, err := bdecode(pl)
		if err != nil {
			return true
		}
		d, _ := v.(map[string]interface{})
		if d == nil {
			return true
		}
		ids := map[string]int{}
		for k, x := range ddict(d, "m") {
			if n, ok := x.(int64); ok && n > 0 && n < 256 {
				ids[k] = int(n)
			}
		}
		t.mu.Lock()
		p.extIDs = ids
		if n, ok := dint(d, "metadata_size"); ok && n > 0 && n < 16<<20 {
			p.metaSize = int(n)
		}
		p.client = dstr(d, "v")
		t.mu.Unlock()
		t.requestMetadata(p)
	case extMetadata:
		v, n, err := bdecodePrefix(pl)
		if err != nil {
			return true
		}
		d, _ := v.(map[string]interface{})
		if d == nil {
			return true
		}
		typ, _ := dint(d, "msg_type")
		piece, _ := dint(d, "piece")
		switch typ {
		case 1:
			t.gotMetadata(p, int(piece), pl[n:])
			t.requestMetadata(p)
		case 2: // reject: don't ask this peer again right away (that would loop); the piece is
			// asked again after its cool-down, by the next answer or the periodic retry in loop()
			t.mu.Lock()
			if p.metaReq > 0 {
				p.metaReq--
			}
			p.metaRejects++
			t.mu.Unlock()
		}
	case extPex:
		v, err := bdecode(pl)
		if err != nil {
			return true
		}
		d, _ := v.(map[string]interface{})
		if d == nil {
			return true
		}
		var add []netip.AddrPort
		add = append(add, parseCompact([]byte(dstr(d, "added")), 6)...)
		add = append(add, parseCompact([]byte(dstr(d, "added6")), 18)...)
		if len(add) > 200 {
			add = add[:200]
		}
		t.addPeers(add, "pex")
	}
	return true
}
