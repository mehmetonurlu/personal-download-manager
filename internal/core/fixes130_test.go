package core

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pdm/internal/httpdl"
)

func randomBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }

func one(t *testing.T, m *Manager, id string) *Download {
	t.Helper()
	for _, d := range m.List() {
		if d.ID == id {
			return d
		}
	}
	t.Fatal("download vanished")
	return nil
}

func addFile(t *testing.T, m *Manager, r AddRequest) *Download {
	t.Helper()
	r.Kind = "file"
	d, err := m.Add(r)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func mustContent(t *testing.T, d *Download, want []byte) {
	t.Helper()
	got, err := os.ReadFile(d.FilePath)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("wrong content (%d bytes instead of %d, %v)", len(got), len(want), err)
	}
}

// The connection is lost in the middle: the progress stays, PDM waits and finishes by itself.
func TestLostConnectionKeepsProgress(t *testing.T) {
	old := retryUnit
	retryUnit = 20 * time.Millisecond
	t.Cleanup(func() { retryUnit = old })
	data := randomBytes(8 << 20)
	var served atomic.Int64
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"x"`)
		http.ServeContent(&countRW{&slowRW{w, 600 << 10}, &served}, r, "f.bin", time.Time{}, bytes.NewReader(data))
	})
	srv := httptest.NewServer(h)
	addr := srv.Listener.Addr().String()
	m, dir := newPlainManager(t)
	os.MkdirAll(filepath.Join(dir, "tools"), 0o755)
	os.WriteFile(filepath.Join(dir, "tools", "yt-dlp"), []byte("#!/bin/sh\necho 'ERROR: no connection'\nexit 1\n"), 0o755)
	m.Start()
	d := addFile(t, m, AddRequest{URL: srv.URL + "/f.bin", FileName: "f.bin", Dir: filepath.Join(dir, "out")})
	time.Sleep(1500 * time.Millisecond)
	srv.Listener.Close()
	srv.CloseClientConnections()
	deadline := time.Now().Add(80 * time.Second)
	for one(t, m, d.ID).RetryAt == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("never waited for the connection: %+v", one(t, m, d.ID))
		}
		time.Sleep(20 * time.Millisecond)
	}
	x := one(t, m, d.ID)
	if x.Downloaded == 0 || x.NoNative {
		t.Fatalf("progress lost: %+v", x)
	}
	if _, err := os.Stat(httpdl.PartPath(x.FilePath)); err != nil {
		t.Fatal("the unfinished file was deleted")
	}
	before := served.Load()
	l, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skip("the port was taken by another program")
	}
	back := &http.Server{Handler: h}
	go back.Serve(l)
	defer back.Close()
	m.Action([]string{d.ID}, "resume") // "Try now"
	done := waitStatus(t, m, d.ID, StCompleted, StError)
	if done.Status != StCompleted {
		t.Fatalf("%s %v", done.Error, done.Log)
	}
	mustContent(t, done, data)
	if again := served.Load() - before; again > int64(len(data))-x.Downloaded+(2<<20) {
		t.Fatalf("downloaded %d bytes again although only %d were missing", again, int64(len(data))-x.Downloaded)
	}
}

type countRW struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (c *countRW) Write(p []byte) (int, error) {
	n, err := c.ResponseWriter.Write(p)
	c.n.Add(int64(n))
	return n, err
}

// A sign-in page instead of the file must neither replace the progress nor be saved as the file.
func TestWebPageInsteadOfFile(t *testing.T) {
	data := randomBytes(6 << 20)
	var expired atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if expired.Load() {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><html>Please sign in</html>")
			return
		}
		w.Header().Set("ETag", `"x"`)
		http.ServeContent(&slowRW{w, 400 << 10}, r, "f.zip", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	m, dir := newPlainManager(t)
	m.Start()
	d := addFile(t, m, AddRequest{URL: srv.URL + "/f.zip", FileName: "f.zip", Dir: filepath.Join(dir, "out")})
	time.Sleep(1200 * time.Millisecond)
	m.Action([]string{d.ID}, "pause")
	p := waitStatus(t, m, d.ID, StPaused)
	expired.Store(true)
	m.Action([]string{d.ID}, "resume")
	x := waitStatus(t, m, d.ID, StCompleted, StError)
	if x.Status != StError || !strings.Contains(x.Error, "web page") || x.Downloaded < p.Downloaded {
		t.Fatalf("status %s error %q downloaded %d (was %d)", x.Status, x.Error, x.Downloaded, p.Downloaded)
	}
	// the link works again: it goes on and finishes
	expired.Store(false)
	m.Action([]string{d.ID}, "resume")
	mustContent(t, waitStatus(t, m, d.ID, StCompleted), data)
	// from the very start: an error, not a "finished" page
	expired.Store(true)
	e := addFile(t, m, AddRequest{URL: srv.URL + "/g.zip", FileName: "g.zip", Dir: filepath.Join(dir, "out")})
	if x := waitStatus(t, m, e.ID, StCompleted, StError); x.Status != StError {
		t.Fatal("the web page was saved as the file")
	}
	// a page that really is wanted, and a server that calls everything HTML, still work
	h := addFile(t, m, AddRequest{URL: srv.URL + "/page.html", FileName: "page.html", Dir: filepath.Join(dir, "out")})
	waitStatus(t, m, h.ID, StCompleted)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}))
	defer bad.Close()
	b := addFile(t, m, AddRequest{URL: bad.URL + "/b.zip", FileName: "b.zip", Dir: filepath.Join(dir, "out")})
	mustContent(t, waitStatus(t, m, b.ID, StCompleted), data)
}

// Several machines behind one address give the same file different ETags.
func TestDifferentETagsDoNotLoop(t *testing.T) {
	for _, dated := range []bool{true, false} {
		t.Run(fmt.Sprint("lastModified=", dated), func(t *testing.T) {
			data := randomBytes(6 << 20)
			var n atomic.Int64
			mod := time.Time{}
			if dated {
				mod = time.Unix(1700000000, 0)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("ETag", fmt.Sprintf(`"node%d"`, n.Add(1)%2))
				http.ServeContent(&slowRW{w, 3 << 20}, r, "f.bin", mod, bytes.NewReader(data))
			}))
			defer srv.Close()
			m, dir := newPlainManager(t)
			m.Start()
			d := addFile(t, m, AddRequest{URL: srv.URL + "/f.bin", FileName: "f.bin", Dir: filepath.Join(dir, "out")})
			x := waitStatus(t, m, d.ID, StCompleted, StError)
			if x.Status != StCompleted || n.Load() > 100 {
				t.Fatalf("status %s after %d requests: %s", x.Status, n.Load(), x.Error)
			}
			mustContent(t, x, data)
		})
	}
}

// The link before the redirect is kept, and used when the final address has expired.
func TestExpiredRedirectTarget(t *testing.T) {
	data := randomBytes(3 << 20)
	var sig atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/release/app.zip" {
			http.Redirect(w, r, fmt.Sprintf("/cdn/app.zip?sig=%d", sig.Load()), http.StatusFound)
			return
		}
		if r.URL.Query().Get("sig") != fmt.Sprint(sig.Load()) {
			http.Error(w, "expired", http.StatusForbidden)
			return
		}
		http.ServeContent(w, r, "app.zip", time.Time{}, bytes.NewReader(data))
	}))
	defer srv.Close()
	m, dir := newPlainManager(t)
	m.Start()
	a, err := m.Analyze(t.Context(), srv.URL+"/release/app.zip", false, "")
	if err != nil || a.URL != srv.URL+"/release/app.zip" || a.Size != int64(len(data)) {
		t.Fatalf("%+v %v", a, err)
	}
	d := addFile(t, m, AddRequest{URL: srv.URL + "/cdn/app.zip?sig=old", OrigURL: srv.URL + "/release/app.zip", FileName: "app.zip", Dir: filepath.Join(dir, "out")})
	x := waitStatus(t, m, d.ID, StCompleted, StError)
	if x.Status != StCompleted {
		t.Fatalf("%s %v", x.Error, x.Log)
	}
	mustContent(t, x, data)
}

func testServer(t *testing.T) (*Server, string) {
	t.Helper()
	m, dir := newPlainManager(t)
	s := &Server{M: m, DataDir: dir, Port: BasePort, Key: ExtKey(dir)}
	return s, dir
}

func call(h http.HandlerFunc, method, target, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:41730"+target, strings.NewReader(body))
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func TestGuardFramesAndCrossSite(t *testing.T) {
	s, _ := testServer(t)
	ok := s.guard(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	w := call(ok, "GET", "/", "", nil)
	if w.Header().Get("X-Frame-Options") != "DENY" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("the interface can be shown in a frame")
	}
	cross := map[string]string{"Sec-Fetch-Site": "cross-site"}
	if c := call(ok, "GET", "/api/events", "", cross).Code; c != 403 {
		t.Fatalf("a web page can connect to the events: %d", c)
	}
	if c := call(ok, "GET", "/api/ping", "", cross).Code; c != 200 {
		t.Fatalf("ping: %d", c)
	}
	if c := call(ok, "GET", "/api/ext/capture", "", map[string]string{"Sec-Fetch-Site": "cross-site", KeyHeader: s.Key}).Code; c != 200 {
		t.Fatalf("our extension: %d", c)
	}
	if c := call(ok, "GET", "/api/events", "", map[string]string{"Sec-Fetch-Site": "same-origin"}).Code; c != 200 {
		t.Fatalf("our own page: %d", c)
	}
}

func TestPairing(t *testing.T) {
	s, _ := testServer(t)
	old := pairTimeout
	pairTimeout = 300 * time.Millisecond
	defer func() { pairTimeout = old }()
	ch := s.M.Broker.Subscribe()
	defer s.M.Broker.Unsubscribe(ch)
	pair, answer := s.guard(s.hExtPair), s.guard(s.hExtPairAnswer)
	ext := map[string]string{"Origin": "moz-extension://1234"}
	ui := map[string]string{"Origin": "http://127.0.0.1:41730"}
	ask := func(answerWith string, hdr map[string]string) *httptest.ResponseRecorder {
		res := make(chan *httptest.ResponseRecorder, 1)
		go func() { res <- call(pair, "POST", pairPath, `{"browser":"firefox","code":"4831"}`, ext) }()
		for {
			select {
			case b := <-ch:
				var ev struct {
					Type string
					Data map[string]interface{}
				}
				json.Unmarshal(b, &ev)
				if ev.Type == "extPair" && answerWith != "" {
					if ev.Data["code"] != "4831" {
						t.Fatalf("%v", ev.Data)
					}
					call(answer, "POST", "/api/ext/pair/answer", fmt.Sprintf(`{"id":%q,"allow":%s}`, ev.Data["id"], answerWith), hdr)
				}
			case w := <-res:
				return w
			}
		}
	}
	if w := ask("true", ui); w.Code != 200 || !strings.Contains(w.Body.String(), s.Key) {
		t.Fatalf("allowed: %d %s", w.Code, w.Body)
	}
	if w := ask("false", ui); w.Code != 403 || strings.Contains(w.Body.String(), s.Key) {
		t.Fatalf("refused: %d %s", w.Code, w.Body)
	}
	if w := ask("true", ext); w.Code != 403 {
		t.Fatal("an extension could allow itself")
	}
	if w := ask("true", map[string]string{"Origin": "chrome-extension://x", KeyHeader: s.Key}); w.Code != 403 {
		t.Fatal("only PDM's window may answer")
	}
	for _, o := range []string{"", "https://evil.example", "http://127.0.0.1:41730"} {
		if w := call(pair, "POST", pairPath, `{"browser":"x","code":"4831"}`, map[string]string{"Origin": o}); w.Code == 200 {
			t.Fatalf("origin %q got the key", o)
		}
	}
}

func TestBatchAndChecksum(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/page":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<html>")
		case strings.HasPrefix(r.URL.Path, "/gone"):
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
			http.ServeContent(w, r, "", time.Time{}, strings.NewReader("hello"))
		}
	}))
	defer srv.Close()
	s, dir := testServer(t)
	body, _ := json.Marshal(map[string]interface{}{"dir": filepath.Join(dir, "out"), "mode": "audio", "scheduled": false,
		"urls": []string{srv.URL + "/a.zip", srv.URL + "/getfile", srv.URL + "/page", srv.URL + "/a.zip", srv.URL + "/gone.zip", "nonsense", "magnet:?xt=urn:btih:x"}})
	w := call(s.guard(s.hBatch), "POST", "/api/batch", string(body), map[string]string{"Origin": "http://127.0.0.1:41730"})
	var res struct {
		Added, Duplicates int
		Failed            []batchFail
	}
	json.Unmarshal(w.Body.Bytes(), &res)
	if res.Added != 3 || res.Duplicates != 1 || len(res.Failed) != 3 {
		t.Fatalf("%s", w.Body)
	}
	kinds := map[string]string{}
	id := ""
	for _, d := range s.M.List() {
		kinds[strings.TrimPrefix(d.URL, srv.URL)] = d.Kind + d.Mode
		if strings.HasSuffix(d.URL, "/a.zip") {
			id = d.ID
		}
	}
	if kinds["/a.zip"] != "filevideo" || kinds["/getfile"] != "filevideo" || kinds["/page"] != "mediaaudio" {
		t.Fatalf("%v", kinds)
	}
	waitStatus(t, s.M, id, StCompleted)
	w = call(s.hChecksum, "POST", "/api/checksum", `{"id":"`+id+`"}`, nil)
	for _, want := range []string{"2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824", "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d", "5d41402abc4b2a76b9719d911017c592"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s", w.Body)
		}
	}
}

func TestProxyChoice(t *testing.T) {
	defer applyProxy(Settings{ProxyMode: "system"})
	u, _ := url.Parse("https://example.com/x")
	local, _ := url.Parse("http://127.0.0.1:41730/")
	applyProxy(Settings{ProxyMode: "manual", ProxyURL: "user:pw@proxy.lan:8080"})
	if p, err := proxyForURL(u); err != nil || p.String() != "http://user:pw@proxy.lan:8080" {
		t.Fatal(p, err)
	}
	if p, _ := proxyForURL(local); p != nil {
		t.Fatal("PDM's own address went through the proxy")
	}
	if a := strings.Join(aria2DirectArgs(&Download{URL: u.String()}, Settings{}, "x", ""), " "); !strings.Contains(a, "--all-proxy=http://user:pw@proxy.lan:8080") {
		t.Fatal(a)
	}
	applyProxy(Settings{ProxyMode: "manual", ProxyURL: "broken://"})
	if _, err := proxyForURL(u); err == nil {
		t.Fatal("a broken proxy must not mean a direct connection")
	}
	applyProxy(Settings{ProxyMode: "none"})
	if a := ytdlpArgs(&Download{URL: u.String()}, Settings{}, Tools{}, false, ""); !strings.Contains(strings.Join(a, "|"), "--proxy||") {
		t.Fatal(a)
	}
	for _, bad := range []string{"", "ftp://x:1", "http://"} {
		if _, err := ParseProxy(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
	m, _ := newPlainManager(t)
	s := m.Settings()
	s.ProxyMode, s.ProxyURL = "manual", "ftp://x"
	if got := m.UpdateSettings(s); got.ProxyMode != "system" {
		t.Fatalf("%+v", got)
	}
}

func TestFindChecksum(t *testing.T) {
	a, b := strings.Repeat("a1", 32), strings.Repeat("B2", 32)
	list := a + "  yt-dlp\n" + b + " *yt-dlp.exe\r\n"
	if findChecksum(list, "yt-dlp.exe") != b || findChecksum(list, "yt-dlp") != a || findChecksum(list, "other") != "" {
		t.Fatal("wrong line")
	}
	if findChecksum("\r\nAlgorithm : SHA256\r\nHash      : "+b+"\r\nPath      : C:\\a\\deno.zip\r\n", "deno.zip") != b {
		t.Fatal("Get-FileHash output")
	}
}

// A component whose checksum is wrong is not installed.
func TestComponentChecksum(t *testing.T) {
	sum := "deadbeef"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/sums") {
			fmt.Fprintf(w, "%s  tool.exe\n", sum)
			return
		}
		fmt.Fprint(w, "hello")
	}))
	defer srv.Close()
	s := &compSpec{sums: "sums"}
	dst := filepath.Join(t.TempDir(), "x")
	if err := s.fetch(srv.URL+"/tool.exe", dst, nil); err == nil {
		t.Fatal("no checksum, but installed")
	}
	sum = strings.Repeat("0", 64)
	if err := s.fetch(srv.URL+"/tool.exe", dst, nil); !errors.Is(err, errChecksum) {
		t.Fatal(err)
	}
	sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if err := s.fetch(srv.URL+"/tool.exe", dst, nil); err != nil {
		t.Fatal(err)
	}
}

func TestFinishedFilesAreMarked(t *testing.T) {
	got := make(chan string, 4)
	MarkFromInternet = func(p, host, ref string) error { got <- filepath.Base(p) + " " + host + " " + ref; return nil }
	defer func() { MarkFromInternet = nil }()
	srv := fileServer([]byte("hello"), 1<<20, nil)
	defer srv.Close()
	m, dir := newPlainManager(t)
	m.Start()
	d := addFile(t, m, AddRequest{URL: srv.URL + "/a.exe", Referer: "https://site.example/", FileName: "a.exe", Dir: filepath.Join(dir, "out")})
	waitStatus(t, m, d.ID, StCompleted)
	select {
	case g := <-got:
		if g != "a.exe "+srv.URL+"/a.exe https://site.example/" {
			t.Fatal(g)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("not marked")
	}
}
