package torrent

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"net"
	"net/netip"
	"sort"
	"sync"
	"time"
)

// dht is a minimal, read-only DHT client (BEP 5 + BEP 43): it only looks up
// peers for an info hash. It doesn't store anything for others and marks its
// queries read-only so other nodes don't add it to their routing tables.
type dht struct {
	conn *net.UDPConn
	id   [20]byte

	mu      sync.Mutex
	pending map[string]chan map[string]interface{}
	good    map[netip.AddrPort][20]byte // nodes that answered, reused for later lookups
	seq     uint16
}

var dhtBootstrap = []string{
	"router.bittorrent.com:6881",
	"dht.transmissionbt.com:6881",
	"router.utorrent.com:6881",
	"dht.libtorrent.org:25401",
}

func newDHT() (*dht, error) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{})
	if err != nil {
		return nil, err
	}
	d := &dht{conn: conn, pending: map[string]chan map[string]interface{}{}, good: map[netip.AddrPort][20]byte{}}
	rand.Read(d.id[:])
	go d.readLoop()
	return d, nil
}

func (d *dht) close() { d.conn.Close() }

func (d *dht) readLoop() {
	buf := make([]byte, 4096)
	for {
		n, from, err := d.conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return
		}
		v, err := bdecode(buf[:n])
		if err != nil {
			continue
		}
		msg, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if dstr(msg, "y") != "r" && dstr(msg, "y") != "e" {
			continue // queries from others are ignored (read-only node)
		}
		t := dstr(msg, "t")
		d.mu.Lock()
		ch := d.pending[t]
		delete(d.pending, t)
		if ch != nil && dstr(msg, "y") == "r" {
			if r := ddict(msg, "r"); r != nil {
				var id [20]byte
				if s := dstr(r, "id"); len(s) == 20 {
					copy(id[:], s)
					if len(d.good) < 500 {
						d.good[from] = id
					}
				}
			}
		}
		d.mu.Unlock()
		if ch != nil {
			ch <- msg
		}
	}
}

// query sends a KRPC query and waits for the answer.
func (d *dht) query(ctx context.Context, to netip.AddrPort, q string, args map[string]interface{}) map[string]interface{} {
	d.mu.Lock()
	d.seq++
	var tb [2]byte
	binary.BigEndian.PutUint16(tb[:], d.seq)
	t := string(tb[:])
	ch := make(chan map[string]interface{}, 1)
	d.pending[t] = ch
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		delete(d.pending, t)
		d.mu.Unlock()
	}()
	args["id"] = string(d.id[:])
	msg := map[string]interface{}{"t": t, "y": "q", "q": q, "a": args, "ro": 1}
	if _, err := d.conn.WriteToUDPAddrPort(bencode(msg), to); err != nil {
		return nil
	}
	select {
	case m := <-ch:
		if dstr(m, "y") != "r" {
			return nil
		}
		return ddict(m, "r")
	case <-time.After(4 * time.Second):
	case <-ctx.Done():
	}
	return nil
}

type dhtNode struct {
	addr netip.AddrPort
	id   [20]byte
}

func xorLess(target, a, b [20]byte) bool {
	for i := 0; i < 20; i++ {
		x, y := a[i]^target[i], b[i]^target[i]
		if x != y {
			return x < y
		}
	}
	return false
}

// getPeers does one iterative lookup and reports peers as they come in.
func (d *dht) getPeers(ctx context.Context, ih [20]byte, found func([]netip.AddrPort)) {
	var start []dhtNode
	d.mu.Lock()
	for a, id := range d.good {
		start = append(start, dhtNode{a, id})
	}
	d.mu.Unlock()
	for _, h := range dhtBootstrap {
		ua, err := net.ResolveUDPAddr("udp4", h)
		if err != nil {
			continue
		}
		if ap := ua.AddrPort(); ap.IsValid() {
			var id [20]byte
			copy(id[:], ih[:]) // unknown id: treat bootstrap nodes as close so they are asked first
			start = append(start, dhtNode{netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port()), id})
		}
	}
	var mu sync.Mutex
	queried := map[netip.AddrPort]bool{}
	cand := start
	const alpha = 8
	for round := 0; round < 12 && ctx.Err() == nil; round++ {
		mu.Lock()
		sort.Slice(cand, func(i, j int) bool { return xorLess(ih, cand[i].id, cand[j].id) })
		var batch []dhtNode
		for _, n := range cand {
			if !queried[n.addr] {
				queried[n.addr] = true
				batch = append(batch, n)
				if len(batch) == alpha*2 {
					break
				}
			}
		}
		mu.Unlock()
		if len(batch) == 0 {
			return
		}
		var wg sync.WaitGroup
		for _, n := range batch {
			wg.Add(1)
			go func(n dhtNode) {
				defer wg.Done()
				r := d.query(ctx, n.addr, "get_peers", map[string]interface{}{"info_hash": string(ih[:])})
				if r == nil {
					return
				}
				var peers []netip.AddrPort
				for _, v := range dlist(r, "values") {
					if s, ok := v.(string); ok {
						switch len(s) {
						case 6, 18:
							peers = append(peers, parseCompact([]byte(s), len(s))...)
						}
					}
				}
				if len(peers) > 0 {
					found(peers)
				}
				nodes := []byte(dstr(r, "nodes"))
				var fresh []dhtNode
				for i := 0; i+26 <= len(nodes); i += 26 {
					var id [20]byte
					copy(id[:], nodes[i:i+20])
					ip, _ := netip.AddrFromSlice(nodes[i+20 : i+24])
					port := binary.BigEndian.Uint16(nodes[i+24:])
					if port == 0 || ip.IsUnspecified() || bytes.Equal(id[:], d.id[:]) {
						continue
					}
					fresh = append(fresh, dhtNode{netip.AddrPortFrom(ip, port), id})
				}
				mu.Lock()
				cand = append(cand, fresh...)
				mu.Unlock()
			}(n)
		}
		wg.Wait()
		mu.Lock()
		if len(cand) > 2000 { // keep the closest ones
			sort.Slice(cand, func(i, j int) bool { return xorLess(ih, cand[i].id, cand[j].id) })
			cand = cand[:2000]
		}
		mu.Unlock()
	}
}
