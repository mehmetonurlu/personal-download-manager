// Package torrent is a small, download-only BitTorrent client.
//
// It never uploads: peers' requests are ignored and we never unchoke anyone.
// Supported: .torrent files, magnet links (BEP 9 metadata exchange), HTTP and
// UDP trackers (BEP 3/15), the DHT (BEP 5, read-only), peer exchange (BEP 11)
// and streaming reads that fetch pieces in playback order.
package torrent

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
)

// ---------- bencode ----------

var errBencode = errors.New("bozuk bencode verisi")

type decoder struct {
	b   []byte
	pos int
	// span of the top-level "info" dictionary, needed for the info hash
	infoStart, infoEnd int
	depth              int
}

// bdecode decodes one value. Strings come back as string, integers as int64,
// lists as []interface{} and dictionaries as map[string]interface{}.
func bdecode(b []byte) (interface{}, error) {
	d := &decoder{b: b}
	v, err := d.value()
	return v, err
}

// bdecodePrefix decodes one value at the start of b and returns how many bytes it used
// (ut_metadata messages carry raw data after the dictionary).
func bdecodePrefix(b []byte) (interface{}, int, error) {
	d := &decoder{b: b}
	v, err := d.value()
	return v, d.pos, err
}

func (d *decoder) value() (interface{}, error) {
	if d.pos >= len(d.b) {
		return nil, errBencode
	}
	if d.depth > 64 {
		return nil, errBencode
	}
	switch c := d.b[d.pos]; {
	case c == 'i':
		end := bytes.IndexByte(d.b[d.pos:], 'e')
		if end < 0 {
			return nil, errBencode
		}
		n, err := strconv.ParseInt(string(d.b[d.pos+1:d.pos+end]), 10, 64)
		if err != nil {
			return nil, errBencode
		}
		d.pos += end + 1
		return n, nil
	case c == 'l':
		d.pos++
		d.depth++
		var l []interface{}
		for {
			if d.pos >= len(d.b) {
				return nil, errBencode
			}
			if d.b[d.pos] == 'e' {
				d.pos++
				d.depth--
				return l, nil
			}
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
	case c == 'd':
		d.pos++
		d.depth++
		m := map[string]interface{}{}
		for {
			if d.pos >= len(d.b) {
				return nil, errBencode
			}
			if d.b[d.pos] == 'e' {
				d.pos++
				d.depth--
				return m, nil
			}
			k, err := d.str()
			if err != nil {
				return nil, err
			}
			start := d.pos
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			if d.depth == 1 && k == "info" {
				d.infoStart, d.infoEnd = start, d.pos
			}
			m[k] = v
		}
	case c >= '0' && c <= '9':
		return d.str()
	}
	return nil, errBencode
}

func (d *decoder) str() (string, error) {
	colon := bytes.IndexByte(d.b[d.pos:], ':')
	if colon < 0 {
		return "", errBencode
	}
	n, err := strconv.Atoi(string(d.b[d.pos : d.pos+colon]))
	if err != nil || n < 0 {
		return "", errBencode
	}
	start := d.pos + colon + 1
	if start+n > len(d.b) || start+n < start {
		return "", errBencode
	}
	d.pos = start + n
	return string(d.b[start : start+n]), nil
}

// bencode encodes maps (keys sorted), strings, []byte, ints and lists.
func bencode(v interface{}) []byte {
	var buf bytes.Buffer
	benc(&buf, v)
	return buf.Bytes()
}

// rawBencode is inserted into the output as-is (an already encoded value).
type rawBencode []byte

func benc(buf *bytes.Buffer, v interface{}) {
	switch x := v.(type) {
	case rawBencode:
		buf.Write(x)
	case string:
		fmt.Fprintf(buf, "%d:%s", len(x), x)
	case []byte:
		fmt.Fprintf(buf, "%d:", len(x))
		buf.Write(x)
	case int:
		fmt.Fprintf(buf, "i%de", x)
	case int64:
		fmt.Fprintf(buf, "i%de", x)
	case []interface{}:
		buf.WriteByte('l')
		for _, e := range x {
			benc(buf, e)
		}
		buf.WriteByte('e')
	case []string:
		buf.WriteByte('l')
		for _, e := range x {
			benc(buf, e)
		}
		buf.WriteByte('e')
	case map[string]interface{}:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('d')
		for _, k := range keys {
			benc(buf, k)
			benc(buf, x[k])
		}
		buf.WriteByte('e')
	default:
		panic(fmt.Sprintf("bencode: desteklenmeyen tür %T", v))
	}
}

// small helpers for reading decoded dictionaries
func dstr(m map[string]interface{}, k string) string {
	s, _ := m[k].(string)
	return s
}

func dint(m map[string]interface{}, k string) (int64, bool) {
	n, ok := m[k].(int64)
	return n, ok
}

func ddict(m map[string]interface{}, k string) map[string]interface{} {
	x, _ := m[k].(map[string]interface{})
	return x
}

func dlist(m map[string]interface{}, k string) []interface{} {
	x, _ := m[k].([]interface{})
	return x
}
