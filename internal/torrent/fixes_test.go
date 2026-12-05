package torrent

import (
	"net/netip"
	"testing"
	"time"
)

func testTorrent(pieces int) *Torrent {
	info := &Info{Name: "x", PieceLength: 16384, Pieces: make([][20]byte, pieces), Length: int64(pieces) * 16384,
		Files: []File{{Path: "x", Length: int64(pieces) * 16384}}}
	return &Torrent{m: &MetaInfo{}, info: info, avail: make([]int, pieces), have: make([]bool, pieces),
		wanted: make([]bool, pieces), peers: map[netip.AddrPort]*peer{}, metaReq: map[int]time.Time{}}
}

// A peer that sends a bitfield and then "have all" (or "have all" twice) counts once per piece.
func TestHaveAllCountsOnce(t *testing.T) {
	tr := testTorrent(4)
	p := &peer{}
	tr.handleMsg(p, []byte{msgBitfield, 0b1100_0000}) // pieces 0 and 1
	tr.handleMsg(p, []byte{14})
	tr.handleMsg(p, []byte{14})
	tr.handleMsg(p, []byte{msgBitfield, 0b1000_0000}) // ignored after "have all"
	for i, a := range tr.avail {
		if a != 1 {
			t.Fatalf("piece %d counted %d times: %v", i, a, tr.avail)
		}
	}
}

// A metadata "reject" must not make us ask the same peer again at once (that loops forever).
// The peer has no connection here: sending anything would panic.
func TestMetadataRejectDoesNotLoop(t *testing.T) {
	tr := testTorrent(1)
	tr.info = nil
	tr.metaSize = 100
	tr.metaPieces = make([][]byte, 1)
	tr.metaReq[0] = time.Now()
	p := &peer{extIDs: map[string]int{"ut_metadata": 3}, metaSize: 100, metaReq: 1, metaAt: time.Now()}
	reject := append([]byte{msgExtended, extMetadata}, bencode(map[string]interface{}{"msg_type": 2, "piece": 0})...)
	for i := 0; i < 3; i++ {
		if !tr.handleMsg(p, reject) {
			t.Fatal("connection should stay")
		}
	}
	if p.metaRejects != 3 {
		t.Fatalf("rejects = %d", p.metaRejects)
	}
	tr.requestMetadata(p) // 3 rejects: this peer is not asked any more (would panic otherwise)
}
