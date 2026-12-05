package torrent

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// TestSeed is a minimal seeder used by tests (here and in other packages).
// It is never used by the program itself, so it isn't linked into it.
type TestSeed struct {
	ln       net.Listener
	info     []byte
	data     []byte
	pieceLen int
	ih       [20]byte
	mu       sync.Mutex
	// IDs counts the message types the client sent us.
	IDs map[byte]int
}

// MakeTestTorrent builds a .torrent for the files in dir and returns it with the joined data.
func MakeTestTorrent(dir, name string, pieceLen int) ([]byte, []byte, error) {
	var names []string
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			names = append(names, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(names)
	var all []byte
	var files []interface{}
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil {
			return nil, nil, err
		}
		all = append(all, b...)
		var parts []interface{}
		for _, p := range bytes.Split([]byte(n), []byte("/")) {
			parts = append(parts, string(p))
		}
		files = append(files, map[string]interface{}{"length": len(b), "path": parts})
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
	info := bencode(map[string]interface{}{"name": name, "piece length": pieceLen, "pieces": string(pieces), "files": files})
	return bencode(map[string]interface{}{"info": rawBencode(info)}), all, nil
}

// NewTestSeed serves the torrent (info dictionary + data) on 127.0.0.1.
func NewTestSeed(torrentFile, data []byte) (*TestSeed, error) {
	m, err := ParseTorrentFile(torrentFile)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &TestSeed{ln: ln, info: m.InfoBytes, data: data, pieceLen: int(m.Info.PieceLength), ih: m.InfoHash, IDs: map[byte]int{}}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s, nil
}

// Addr is the seed's address (use it as a magnet x.pe peer).
func (s *TestSeed) Addr() netip.AddrPort { return netip.MustParseAddrPort(s.ln.Addr().String()) }

// Close stops the seed.
func (s *TestSeed) Close() { s.ln.Close() }

// Uploaded reports whether the client ever offered data (piece, unchoke or bitfield messages).
func (s *TestSeed) Uploaded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.IDs[msgPiece] > 0 || s.IDs[msgUnchoke] > 0 || s.IDs[msgBitfield] > 0
}

func (s *TestSeed) serve(c net.Conn) {
	defer c.Close()
	hs := make([]byte, 68)
	if _, err := io.ReadFull(c, hs); err != nil || !bytes.Equal(hs[28:48], s.ih[:]) {
		return
	}
	reply := append([]byte{19}, protocolName...)
	res := [8]byte{}
	res[5] = 0x10
	reply = append(reply, res[:]...)
	reply = append(reply, s.ih[:]...)
	reply = append(reply, []byte("-TESTSEED-0123456789")...)
	c.Write(reply)
	w := bufio.NewWriter(c)
	var wmu sync.Mutex
	send := func(b []byte) {
		wmu.Lock()
		w.Write(b)
		w.Flush()
		wmu.Unlock()
	}
	send(extMsg(0, bencode(map[string]interface{}{"m": map[string]interface{}{"ut_metadata": 3}, "metadata_size": len(s.info)})))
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
		s.IDs[msg[0]]++
		s.mu.Unlock()
		switch msg[0] {
		case msgInterested:
			send(frame(msgUnchoke, nil))
		case msgRequest:
			idx := int(binary.BigEndian.Uint32(msg[1:]))
			begin := int(binary.BigEndian.Uint32(msg[5:]))
			ln := int(binary.BigEndian.Uint32(msg[9:]))
			off := idx*s.pieceLen + begin
			if off+ln > len(s.data) {
				return
			}
			pl := make([]byte, 8+ln)
			binary.BigEndian.PutUint32(pl, uint32(idx))
			binary.BigEndian.PutUint32(pl[4:], uint32(begin))
			copy(pl[8:], s.data[off:off+ln])
			send(frame(msgPiece, pl))
		case msgExtended:
			if msg[1] == 0 {
				if v, err := bdecode(msg[2:]); err == nil {
					if d, ok := v.(map[string]interface{}); ok {
						if n, ok := dint(ddict(d, "m"), "ut_metadata"); ok {
							theirMeta = int(n)
						}
					}
				}
				continue
			}
			if msg[1] == 3 && theirMeta > 0 {
				v, _, err := bdecodePrefix(msg[2:])
				if err != nil {
					continue
				}
				d, _ := v.(map[string]interface{})
				piece, _ := dint(d, "piece")
				start := int(piece) * blockSize
				end := start + blockSize
				if end > len(s.info) {
					end = len(s.info)
				}
				if start >= end {
					continue
				}
				hdr := bencode(map[string]interface{}{"msg_type": 1, "piece": int(piece), "total_size": len(s.info)})
				send(extMsg(theirMeta, append(hdr, s.info[start:end]...)))
			}
		}
	}
}
