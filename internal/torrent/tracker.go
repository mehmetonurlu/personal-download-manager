package torrent

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type announceReq struct {
	InfoHash   [20]byte
	PeerID     [20]byte
	Port       int
	Downloaded int64
	Left       int64
	Event      string // "started", "stopped", "completed" or ""
}

type announceResp struct {
	Interval time.Duration
	Peers    []netip.AddrPort
}

var trackerHTTP = &http.Client{Timeout: 20 * time.Second}

// announce asks one tracker for peers. Uploaded is always reported as 0: we never upload.
func announce(ctx context.Context, tracker string, r announceReq) (*announceResp, error) {
	u, err := url.Parse(tracker)
	if err != nil {
		return nil, err
	}
	switch u.Scheme {
	case "http", "https":
		return announceHTTP(ctx, u, r)
	case "udp":
		return announceUDP(ctx, u, r)
	}
	return nil, fmt.Errorf("unsupported tracker: %s", u.Scheme)
}

func announceHTTP(ctx context.Context, u *url.URL, r announceReq) (*announceResp, error) {
	q := u.RawQuery
	if q != "" {
		q += "&"
	}
	q += "info_hash=" + url.QueryEscape(string(r.InfoHash[:])) +
		"&peer_id=" + url.QueryEscape(string(r.PeerID[:])) +
		"&port=" + strconv.Itoa(r.Port) +
		"&uploaded=0&downloaded=" + strconv.FormatInt(r.Downloaded, 10) +
		"&left=" + strconv.FormatInt(r.Left, 10) +
		"&compact=1&numwant=200"
	if r.Event != "" {
		q += "&event=" + r.Event
	}
	uu := *u
	uu.RawQuery = q
	req, err := http.NewRequestWithContext(ctx, "GET", uu.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PDM/1.0")
	resp, err := trackerHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	v, err := bdecode(body)
	if err != nil {
		return nil, fmt.Errorf("could not read the tracker response (HTTP %d)", resp.StatusCode)
	}
	d, ok := v.(map[string]interface{})
	if !ok {
		return nil, errors.New("could not read the tracker response")
	}
	if f := dstr(d, "failure reason"); f != "" {
		return nil, errors.New("tracker: " + f)
	}
	out := &announceResp{Interval: 30 * time.Minute}
	if n, ok := dint(d, "interval"); ok && n > 0 {
		out.Interval = time.Duration(n) * time.Second
	}
	switch p := d["peers"].(type) {
	case string:
		out.Peers = append(out.Peers, parseCompact([]byte(p), 6)...)
	case []interface{}:
		for _, e := range p {
			pd, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			port, _ := dint(pd, "port")
			if a, err := netip.ParseAddr(dstr(pd, "ip")); err == nil && port > 0 && port < 65536 {
				out.Peers = append(out.Peers, netip.AddrPortFrom(a.Unmap(), uint16(port)))
			}
		}
	}
	if p6 := dstr(d, "peers6"); p6 != "" {
		out.Peers = append(out.Peers, parseCompact([]byte(p6), 18)...)
	}
	return out, nil
}

// parseCompact reads packed peer addresses (6 bytes IPv4 or 18 bytes IPv6 each).
func parseCompact(b []byte, size int) []netip.AddrPort {
	var out []netip.AddrPort
	for i := 0; i+size <= len(b); i += size {
		ip, ok := netip.AddrFromSlice(b[i : i+size-2])
		if !ok {
			continue
		}
		port := binary.BigEndian.Uint16(b[i+size-2:])
		if port == 0 {
			continue
		}
		out = append(out, netip.AddrPortFrom(ip.Unmap(), port))
	}
	return out
}

// BEP 15
func announceUDP(ctx context.Context, u *url.URL, r announceReq) (*announceResp, error) {
	host := u.Host
	if !strings.Contains(host, ":") {
		return nil, errors.New("the udp tracker address has no port")
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.DialContext(ctx, "udp", host)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	ipv6 := false
	if ua, ok := conn.RemoteAddr().(*net.UDPAddr); ok && ua.IP.To4() == nil {
		ipv6 = true
	}
	tid := func() uint32 {
		var b [4]byte
		rand.Read(b[:])
		return binary.BigEndian.Uint32(b[:])
	}
	roundTrip := func(req []byte, wantAction uint32, t uint32) ([]byte, error) {
		buf := make([]byte, 2048)
		for attempt := 0; attempt < 3; attempt++ {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if _, err := conn.Write(req); err != nil {
				return nil, err
			}
			wait := time.Duration(3<<attempt) * time.Second
			conn.SetReadDeadline(time.Now().Add(wait))
			for {
				n, err := conn.Read(buf)
				if err != nil {
					var ne net.Error
					if errors.As(err, &ne) && ne.Timeout() {
						break // resend
					}
					return nil, err
				}
				if n < 8 || binary.BigEndian.Uint32(buf[4:]) != t {
					continue
				}
				act := binary.BigEndian.Uint32(buf)
				if act == 3 {
					return nil, errors.New("tracker: " + string(buf[8:n]))
				}
				if act != wantAction {
					continue
				}
				return append([]byte(nil), buf[:n]...), nil
			}
		}
		return nil, errors.New("the udp tracker did not answer")
	}
	// connect
	t := tid()
	req := make([]byte, 16)
	binary.BigEndian.PutUint64(req, 0x41727101980)
	binary.BigEndian.PutUint32(req[8:], 0)
	binary.BigEndian.PutUint32(req[12:], t)
	resp, err := roundTrip(req, 0, t)
	if err != nil {
		return nil, err
	}
	if len(resp) < 16 {
		return nil, errors.New("the udp tracker response is too short")
	}
	connID := binary.BigEndian.Uint64(resp[8:])
	// announce
	t = tid()
	a := make([]byte, 98)
	binary.BigEndian.PutUint64(a, connID)
	binary.BigEndian.PutUint32(a[8:], 1)
	binary.BigEndian.PutUint32(a[12:], t)
	copy(a[16:], r.InfoHash[:])
	copy(a[36:], r.PeerID[:])
	binary.BigEndian.PutUint64(a[56:], uint64(r.Downloaded))
	binary.BigEndian.PutUint64(a[64:], uint64(r.Left))
	binary.BigEndian.PutUint64(a[72:], 0) // uploaded: never
	ev := uint32(0)
	switch r.Event {
	case "completed":
		ev = 1
	case "started":
		ev = 2
	case "stopped":
		ev = 3
	}
	binary.BigEndian.PutUint32(a[80:], ev)
	binary.BigEndian.PutUint32(a[84:], 0) // ip
	binary.BigEndian.PutUint32(a[88:], tid())
	binary.BigEndian.PutUint32(a[92:], 0xFFFFFFFF) // num_want: default
	binary.BigEndian.PutUint16(a[96:], uint16(r.Port))
	resp, err = roundTrip(a, 1, t)
	if err != nil {
		return nil, err
	}
	if len(resp) < 20 {
		return nil, errors.New("the udp tracker response is too short")
	}
	out := &announceResp{Interval: time.Duration(binary.BigEndian.Uint32(resp[8:])) * time.Second}
	size := 6
	if ipv6 {
		size = 18
	}
	out.Peers = parseCompact(resp[20:], size)
	return out, nil
}
