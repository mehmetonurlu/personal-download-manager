package torrent

import (
	"crypto/sha1"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// File is one file inside a torrent.
type File struct {
	Path   string `json:"path"`   // relative path with "/" separators, already made safe
	Length int64  `json:"length"` // bytes
	Offset int64  `json:"-"`      // position inside the torrent's byte stream
}

// Info is the parsed "info" dictionary.
type Info struct {
	Name        string
	PieceLength int64
	Pieces      [][20]byte
	Files       []File
	Length      int64 // total bytes
	Multi       bool  // files live inside a folder named Name
}

// NumPieces returns the number of pieces.
func (i *Info) NumPieces() int { return len(i.Pieces) }

// PieceSize returns the size of piece p (the last one is usually shorter).
func (i *Info) PieceSize(p int) int64 {
	if p == len(i.Pieces)-1 {
		if r := i.Length - int64(p)*i.PieceLength; r > 0 {
			return r
		}
	}
	return i.PieceLength
}

// MetaInfo is everything needed to start a download.
type MetaInfo struct {
	InfoHash  [20]byte
	InfoBytes []byte // raw bencoded info dictionary (nil until known for magnets)
	Info      *Info
	Name      string // display name (from info or the magnet's dn)
	Trackers  []string
	Peers     []netip.AddrPort // peers given directly (magnet x.pe)
}

// HexHash returns the info hash as lowercase hex.
func (m *MetaInfo) HexHash() string { return hex.EncodeToString(m.InfoHash[:]) }

// ParseTorrentFile reads a .torrent file.
func ParseTorrentFile(b []byte) (*MetaInfo, error) {
	d := &decoder{b: b}
	v, err := d.value()
	if err != nil {
		return nil, errors.New("this is not a .torrent file")
	}
	top, ok := v.(map[string]interface{})
	if !ok || d.infoEnd <= d.infoStart {
		return nil, errors.New("this is not a .torrent file")
	}
	raw := b[d.infoStart:d.infoEnd]
	info, err := ParseInfo(raw)
	if err != nil {
		return nil, err
	}
	m := &MetaInfo{InfoHash: sha1.Sum(raw), InfoBytes: append([]byte(nil), raw...), Info: info, Name: info.Name}
	seen := map[string]bool{}
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u != "" && !seen[u] {
			seen[u] = true
			m.Trackers = append(m.Trackers, u)
		}
	}
	add(dstr(top, "announce"))
	for _, tier := range dlist(top, "announce-list") {
		if l, ok := tier.([]interface{}); ok {
			for _, u := range l {
				if s, ok := u.(string); ok {
					add(s)
				}
			}
		}
	}
	return m, nil
}

// ParseInfo parses a raw info dictionary (from a .torrent or a peer).
func ParseInfo(raw []byte) (*Info, error) {
	v, err := bdecode(raw)
	if err != nil {
		return nil, errors.New("the torrent information could not be read")
	}
	d, ok := v.(map[string]interface{})
	if !ok {
		return nil, errors.New("the torrent information could not be read")
	}
	if ddict(d, "file tree") != nil && dstr(d, "pieces") == "" {
		return nil, errors.New("this torrent is BitTorrent v2 only, which is not supported")
	}
	info := &Info{}
	info.Name = pickUTF8(dstr(d, "name.utf-8"), dstr(d, "name"))
	pl, _ := dint(d, "piece length")
	if pl <= 0 || pl > 1<<28 {
		return nil, errors.New("invalid piece length")
	}
	info.PieceLength = pl
	ps := dstr(d, "pieces")
	if len(ps) == 0 || len(ps)%20 != 0 {
		return nil, errors.New("invalid piece list")
	}
	info.Pieces = make([][20]byte, len(ps)/20)
	for i := range info.Pieces {
		copy(info.Pieces[i][:], ps[i*20:])
	}
	safeName := safeElem(info.Name)
	if safeName == "" {
		safeName = "torrent"
	}
	info.Name = safeName
	if files := dlist(d, "files"); files != nil {
		info.Multi = true
		var off int64
		for _, fv := range files {
			fd, ok := fv.(map[string]interface{})
			if !ok {
				return nil, errors.New("invalid file list")
			}
			n, _ := dint(fd, "length")
			if n < 0 {
				return nil, errors.New("invalid file size")
			}
			pl := dlist(fd, "path.utf-8")
			if pl == nil {
				pl = dlist(fd, "path")
			}
			var parts []string
			for _, p := range pl {
				if s, ok := p.(string); ok {
					if e := safeElem(s); e != "" {
						parts = append(parts, e)
					}
				}
			}
			if attr := dstr(fd, "attr"); strings.Contains(attr, "p") {
				off += n // BEP 47 padding file: takes room in the stream but is never saved
				continue
			}
			if len(parts) == 0 {
				parts = []string{"dosya" + strconv.Itoa(len(info.Files)+1)}
			}
			info.Files = append(info.Files, File{Path: path.Join(parts...), Length: n, Offset: off})
			off += n
		}
		info.Length = off
	} else {
		n, _ := dint(d, "length")
		if n < 0 {
			return nil, errors.New("invalid file size")
		}
		info.Files = []File{{Path: safeName, Length: n}}
		info.Length = n
	}
	if want := (info.Length + pl - 1) / pl; int64(len(info.Pieces)) != want {
		return nil, fmt.Errorf("piece count mismatch (%d / %d)", len(info.Pieces), want)
	}
	return info, nil
}

func pickUTF8(a, b string) string {
	if a != "" && utf8.ValidString(a) {
		return a
	}
	if utf8.ValidString(b) {
		return b
	}
	return strings.ToValidUTF8(b, "_")
}

var badChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var reserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true}

// safeElem makes one path element safe on Windows and blocks "..": a torrent
// must never be able to write outside its download folder.
func safeElem(s string) string {
	s = strings.ToValidUTF8(s, "_")
	s = badChars.ReplaceAllString(s, "_")
	s = strings.TrimRight(strings.TrimSpace(s), ". ")
	if s == "" || s == "." || s == ".." {
		return ""
	}
	if r := []rune(s); len(r) > 200 {
		ext := path.Ext(s)
		if len(ext) > 0 && len(ext) <= 12 {
			s = string(r[:200-len([]rune(ext))]) + ext
		} else {
			s = string(r[:200])
		}
	}
	base := s
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	if reserved[strings.ToUpper(base)] {
		s = "_" + s
	}
	return s
}

// TorrentFileBytes builds a .torrent file (used to keep a magnet's metadata).
func (m *MetaInfo) TorrentFileBytes() []byte {
	d := map[string]interface{}{"info": rawBencode(m.InfoBytes)}
	if len(m.Trackers) > 0 {
		d["announce"] = m.Trackers[0]
		var tiers []interface{}
		for _, t := range m.Trackers {
			tiers = append(tiers, []interface{}{t})
		}
		d["announce-list"] = tiers
	}
	return bencode(d)
}

// IsMagnet tells whether s looks like a magnet link.
func IsMagnet(s string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "magnet:?")
}

// ParseMagnet reads a magnet link.
func ParseMagnet(s string) (*MetaInfo, error) {
	s = strings.TrimSpace(s)
	if !IsMagnet(s) {
		return nil, errors.New("not a magnet link")
	}
	q, err := url.ParseQuery(s[len("magnet:?"):])
	if err != nil {
		return nil, errors.New("the magnet link could not be read")
	}
	m := &MetaInfo{}
	found := false
	v2only := false
	for _, xt := range q["xt"] {
		low := strings.ToLower(xt)
		switch {
		case strings.HasPrefix(low, "urn:btih:"):
			h := xt[len("urn:btih:"):]
			var b []byte
			switch len(h) {
			case 40:
				b, err = hex.DecodeString(h)
			case 32:
				b, err = base32.StdEncoding.DecodeString(strings.ToUpper(h))
			default:
				err = errors.New("bad hash")
			}
			if err != nil || len(b) != 20 {
				return nil, errors.New("the torrent ID in the magnet link is damaged")
			}
			copy(m.InfoHash[:], b)
			found = true
		case strings.HasPrefix(low, "urn:btmh:"):
			v2only = true
		}
	}
	if !found {
		if v2only {
			return nil, errors.New("this magnet is BitTorrent v2 only, which is not supported")
		}
		return nil, errors.New("the magnet link has no torrent ID")
	}
	m.Name = safeElem(q.Get("dn"))
	seen := map[string]bool{}
	for _, tr := range q["tr"] {
		if tr != "" && !seen[tr] {
			seen[tr] = true
			m.Trackers = append(m.Trackers, tr)
		}
	}
	for _, pe := range q["x.pe"] {
		if ap, err := netip.ParseAddrPort(pe); err == nil {
			m.Peers = append(m.Peers, ap)
		} else if host, port, err := net.SplitHostPort(pe); err == nil {
			if ips, err := net.LookupIP(host); err == nil && len(ips) > 0 {
				if a, ok := netip.AddrFromSlice(ips[0]); ok {
					p, _ := strconv.Atoi(port)
					m.Peers = append(m.Peers, netip.AddrPortFrom(a.Unmap(), uint16(p)))
				}
			}
		}
	}
	return m, nil
}

// Magnet builds a magnet link for this torrent.
func (m *MetaInfo) Magnet() string {
	// the usual order and form ("xt" first, "urn:btih:" unescaped) that every program understands
	var b strings.Builder
	b.WriteString("magnet:?xt=urn:btih:" + m.HexHash())
	if m.Name != "" {
		b.WriteString("&dn=" + url.QueryEscape(m.Name))
	}
	for _, t := range m.Trackers {
		b.WriteString("&tr=" + url.QueryEscape(t))
	}
	return b.String()
}
