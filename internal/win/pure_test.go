package win

import (
	"net/url"
	"strings"
	"testing"
)

func TestProxyConfig(t *testing.T) {
	per := "http=web:3128;https=sec:3129;socks=sox:1081"
	for _, c := range []struct{ server, bypass, addr, want string }{
		{"proxy:8080", "", "https://example.com/a", "http://proxy:8080"},
		{"proxy", "", "http://example.com/", "http://proxy:80"},
		{"http://proxy:8080/", "", "ftp://example.com/", "http://proxy:8080"},
		{"https://proxy", "", "http://example.com/", "https://proxy:443"},
		{"[::1]:8080", "", "http://example.com/", "http://[::1]:8080"},
		{"a:1 b:2", "", "http://example.com/", "http://a:1"},
		{per, "", "http://example.com/", "http://web:3128"},
		{per, "", "https://example.com/", "http://sec:3129"},
		{per, "", "ftp://example.com/", "socks5://sox:1081"},
		{"http=web:3128", "", "https://example.com/", ""},
		{"socks=sox", "", "https://example.com/", "socks5://sox:1080"},
		{"", "", "https://example.com/", ""},
		{";;=;http=", "", "https://example.com/", ""},
		// loopback, always direct
		{"proxy:1", "", "http://localhost:41730/", ""},
		{"proxy:1", "<-loopback>", "http://127.0.0.5/", ""},
		{"proxy:1", "", "http://[::1]:80/", ""},
		{"proxy:1", "", "http://a.localhost/", ""},
		// exceptions
		{"proxy:1", "<local>", "http://nas/", ""},
		{"proxy:1", "<local>", "http://nas.home/", "http://proxy:1"},
		{"proxy:1", "*.corp.local; 10.*", "http://A.Corp.Local/x", ""},
		{"proxy:1", "*.corp.local; 10.*", "http://corp.local/x", "http://proxy:1"},
		{"proxy:1", "*.corp.local; 10.*", "https://10.1.2.3/x", ""},
		{"proxy:1", "10.*", "https://110.1.2.3/x", "http://proxy:1"},
		{"proxy:1", ".corp.local", "http://a.corp.local/", ""},
		{"proxy:1", "exact.com", "http://exact.com/", ""},
		{"proxy:1", "exact.com", "http://notexact.com/", "http://proxy:1"},
		{"proxy:1", "exact.com", "http://exactxcom/", "http://proxy:1"},
		{"proxy:1", "a.com:8080", "http://a.com:8080/", ""},
		{"proxy:1", "a.com:8080", "http://a.com/", "http://proxy:1"},
		{"proxy:1", "a.com:443", "https://a.com/", ""},
		{"proxy:1", "https://a.com", "http://a.com/", "http://proxy:1"},
		{"proxy:1", "https://a.com", "https://a.com/", ""},
		{"proxy:1", "[fe80::1]", "http://[fe80::1]/", ""},
		{"proxy:1", "*", "http://a.com/", ""},
	} {
		u, err := url.Parse(c.addr)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if p := parseProxyConfig(c.server, c.bypass).forURL(u); p != nil {
			got = p.String()
		}
		if got != c.want {
			t.Errorf("%q / %q: %s → %q, want %q", c.server, c.bypass, c.addr, got, c.want)
		}
	}
}

func TestZoneIdentifier(t *testing.T) {
	got := zoneIdentifier("https://user:pw@dl.example.com/a%20b/setup.exe?token=secret#x", "https://example.com/page?q=1")
	want := "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl=https://example.com/page\r\nHostUrl=https://dl.example.com/a%20b/setup.exe\r\n"
	if got != want {
		t.Errorf("got %q", got)
	}
	for _, bad := range []string{"", "magnet:?xt=urn:btih:abc", "javascript:alert(1)", "http://a\r\nZoneId=0", "about:blank"} {
		if got := zoneIdentifier(bad, bad); got != "[ZoneTransfer]\r\nZoneId=3\r\n" {
			t.Errorf("%q → %q", bad, got)
		}
	}
}

func TestSideBySide(t *testing.T) {
	const pw, ph, bw = 940, 580, 560
	in := func(o, r rect) bool {
		return r.Left >= o.Left && r.Top >= o.Top && r.Right <= o.Right && r.Bottom <= o.Bottom
	}
	for _, work := range []rect{{0, 0, 1920, 1040}, {0, 40, 2560, 1440}, {-1920, 0, 0, 1040}, {0, 0, 1500, 900}} {
		for _, right := range []bool{false, true} {
			pdm, br := sideBySide(work, pw, ph, bw, right)
			if !in(work, pdm) || !in(work, br) {
				t.Errorf("%v: outside the screen: %v %v", work, pdm, br)
			}
			if pdm.Right > br.Left && br.Right > pdm.Left {
				t.Errorf("%v: they overlap: %v %v", work, pdm, br)
			}
			if pdm.Right-pdm.Left < pw || br.Right-br.Left < bw {
				t.Errorf("%v: too narrow: %v %v", work, pdm, br)
			}
			if right != (pdm.Left > br.Left) {
				t.Errorf("%v: wrong side: %v %v", work, pdm, br)
			}
		}
	}
	// a small screen: the browser fills it, PDM covers the bottom left; the page's Developer
	// mode switch (top right) and a strip to drop on stay free
	work := rect{0, 0, 1366, 728}
	pdm, br := sideBySide(work, pw, ph, bw, true)
	if br != work || !in(work, pdm) || pdm.Left != 0 || pdm.Top < 100 || work.Right-pdm.Right < 200 {
		t.Errorf("small screen: %v %v", pdm, br)
	}
	// smaller than PDM itself
	if pdm, _ := sideBySide(rect{0, 0, 800, 500}, pw, ph, bw, false); pdm != (rect{0, 0, 800, 500}) {
		t.Errorf("tiny screen: %v", pdm)
	}
}

func TestScriptFitsCommandLine(t *testing.T) {
	s := compactPS("[Console]::OutputEncoding=[Text.Encoding]::UTF8;" + "\n" + extAutoScript)
	if n := len(encodePS(s)); n > 30000 {
		t.Errorf("the encoded script has %d characters; Windows allows 32767 for the whole command line", n)
	}
	if !strings.Contains(s, "\n'@\n") || strings.Contains(s, "\n# ") {
		t.Error("the script was cut wrongly")
	}
}
