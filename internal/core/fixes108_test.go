package core

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Tests for the 1.0.8 fixes.

func newPlainManager(t *testing.T) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	m := NewManager(dir, Tools{Dir: filepath.Join(dir, "tools")}, filepath.Join(dir, "indirilenler"), nil)
	return m, dir
}

func setOld(t *testing.T, p string) {
	t.Helper()
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
}

// A paused download keeps its cookies however old they are; unused old ones go.
func TestStaleCookiesKeepUsedOnes(t *testing.T) {
	m, _ := newPlainManager(t)
	used := m.StoreCookies([]ExtCookie{{Domain: ".example.com", Path: "/", Name: "a", Value: "b"}})
	unused := m.StoreCookies([]ExtCookie{{Domain: ".example.org", Path: "/", Name: "c", Value: "d"}})
	if _, err := m.Add(AddRequest{URL: "https://example.com/big.zip", Kind: "file", CookieID: used, Paused: true}); err != nil {
		t.Fatal(err)
	}
	setOld(t, m.cookiePath(used))
	setOld(t, m.cookiePath(unused))
	m.cleanStaleCookies()
	if !fileExists(m.cookiePath(used)) {
		t.Fatal("cookie file of a paused download was deleted")
	}
	if fileExists(m.cookiePath(unused)) {
		t.Fatal("old unused cookie file was kept")
	}
}

// Saves running at the same time never leave a broken file, and the last one wins.
func TestConcurrentSavesStayValid(t *testing.T) {
	m, dir := newPlainManager(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = m.Add(AddRequest{URL: "https://example.com/f" + string(rune('a'+i)) + ".zip", Kind: "file", Paused: true})
			m.Save(true)
		}(i)
	}
	wg.Wait()
	m.Save(true)
	b, err := os.ReadFile(filepath.Join(dir, "downloads.json"))
	if err != nil {
		t.Fatal(err)
	}
	var list []*Download
	if err := json.Unmarshal(b, &list); err != nil {
		t.Fatalf("downloads.json is broken: %v", err)
	}
	if len(list) != 20 {
		t.Fatalf("saved %d downloads, want 20", len(list))
	}
	if fileExists(filepath.Join(dir, "downloads.json.tmp")) {
		t.Fatal("temporary file left behind")
	}
}

// An unreadable downloads.json is kept as a .bak instead of being overwritten with nothing.
func TestBrokenDownloadsFileIsKept(t *testing.T) {
	dir := t.TempDir()
	broken := []byte(`[{"id":"abc","url":"https://exa`)
	if err := os.WriteFile(filepath.Join(dir, "downloads.json"), broken, 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewManager(dir, Tools{Dir: dir}, filepath.Join(dir, "dl"), nil)
	m.Save(true)
	baks, _ := filepath.Glob(filepath.Join(dir, "downloads.json.bozuk-*.bak"))
	if len(baks) != 1 {
		t.Fatalf("want one backup, got %v", baks)
	}
	if b, _ := os.ReadFile(baks[0]); string(b) != string(broken) {
		t.Fatal("backup content differs")
	}
}

// The same link sent many times at once ends up in the list only once.
func TestConcurrentAddSameLink(t *testing.T) {
	m, _ := newPlainManager(t)
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = m.Add(AddRequest{URL: "https://example.com/same.zip", Kind: "file", Paused: true})
		}()
	}
	wg.Wait()
	if n := len(m.List()); n != 1 {
		t.Fatalf("%d downloads for one link, want 1", n)
	}
}

// hizliindir:// links (any web page can open one) always show the dialog, even with "Hızlı ekle";
// our own extension (with the key) still adds right away.
func TestProtocolLinkNeverQuickAdds(t *testing.T) {
	m, _ := newPlainManager(t)
	st := m.Settings()
	st.QuickExtDownloads = true
	m.UpdateSettings(st)
	s := &Server{M: m}

	s.HandleArgs([]string{"hizliindir://add?url=" + "https%3A%2F%2Fexample.com%2Fwatch%3Fv%3D1"})
	if n := len(m.List()); n != 0 {
		t.Fatalf("protocol link added %d downloads without asking", n)
	}
	s.pendMu.Lock()
	pend := len(s.pending)
	s.pendMu.Unlock()
	if pend != 1 {
		t.Fatalf("protocol link did not open the dialog (pending=%d)", pend)
	}

	s.HandleExternal(ExtRequest{PageURL: "https://example.com/watch?v=2", Title: "x"})
	if n := len(m.List()); n != 1 {
		t.Fatalf("extension quick add: %d downloads, want 1", n)
	}
}

// A downloaded .html file served by /api/stream can't run as a page on the program's address.
func TestStreamHeadersSandbox(t *testing.T) {
	m, dir := newPlainManager(t)
	p := filepath.Join(dir, "sayfa.html")
	os.WriteFile(p, []byte("<script>alert(1)</script>"), 0o644)
	m.mu.Lock()
	m.downloads["h1"] = &Download{ID: "h1", Kind: "file", Status: StCompleted, FilePath: p, Dir: dir}
	m.mu.Unlock()
	s := &Server{M: m, Port: 41730}
	w := httptest.NewRecorder()
	s.hStream(w, httptest.NewRequest("GET", "http://127.0.0.1:41730/api/stream/h1/0", nil))
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("nosniff missing")
	}
	if !strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal("CSP sandbox missing")
	}
}
