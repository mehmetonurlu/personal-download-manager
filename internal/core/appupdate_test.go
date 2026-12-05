package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.1.0", "1.1.0", 0},
		{"v1.2.0", "1.1.0", 1},
		{"1.1.0", "1.2", -1},
		{"1.10.0", "1.9.9", 1},
		{"1.2", "1.2.0", 0},
		{"1.2.0-beta", "1.2.0", -1},
		{"1.2.0", "1.2.0-beta", 1},
		{"2.0.0", "1.99.99", 1},
		{"garbage", "1.0.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// fakeGitHub serves a release API answer and the installer asset.
func fakeGitHub(t *testing.T, tag string, body []byte, digest string) (*httptest.Server, *int32, *int32) {
	t.Helper()
	var apiCalls, notModified int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/latest":
			atomic.AddInt32(&apiCalls, 1)
			if r.Header.Get("If-None-Match") == `"v1"` {
				atomic.AddInt32(&notModified, 1)
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"v1"`)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"tag_name": tag, "body": "- New things", "html_url": "https://github.com/" + UpdateRepo + "/releases/tag/" + tag,
				"published_at": "2026-12-05T10:00:00Z",
				"assets": []map[string]interface{}{
					{"name": "PDM-source.zip", "size": 10, "browser_download_url": srv.URL + "/dl/" + tag + "/PDM-source.zip"},
					{"name": UpdateAsset, "size": len(body), "digest": digest, "browser_download_url": srv.URL + "/dl/" + tag + "/" + UpdateAsset},
				},
			})
		case "/dl/" + tag + "/" + UpdateAsset:
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	updateAPIURL = srv.URL + "/api/latest"
	updateAssetPrefix = srv.URL + "/dl/"
	t.Cleanup(func() {
		srv.Close()
		updateAPIURL = "https://api.github.com/repos/" + UpdateRepo + "/releases/latest"
		updateAssetPrefix = "https://github.com/" + UpdateRepo + "/releases/download/"
	})
	return srv, &apiCalls, &notModified
}

func fakeExe() []byte {
	b := []byte("MZ")
	for i := 0; i < 5000; i++ {
		b = append(b, byte(i))
	}
	return b
}

func TestAppUpdateFindsDownloadsAndVerifies(t *testing.T) {
	body := fakeExe()
	sum := sha256.Sum256(body)
	_, calls, notMod := fakeGitHub(t, "v99.0.0", body, "sha256:"+hex.EncodeToString(sum[:]))
	dir := t.TempDir()
	u := NewAppUpdater(dir)
	var found int32
	u.OnFound = func(AppUpdateInfo) { atomic.AddInt32(&found, 1) }

	info, err := u.Check(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "99.0.0" || !info.HasAsset || info.Size != int64(len(body)) {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.State != "" {
		t.Fatalf("nothing should be downloaded by a check without download: %q", info.State)
	}
	p, err := u.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != string(body) {
		t.Fatal("installer content differs")
	}
	if u.Info().State != "ready" || atomic.LoadInt32(&found) != 1 {
		t.Fatalf("state %q, found %d", u.Info().State, found)
	}

	// a second check uses the ETag (304) and keeps the ready installer
	info, err = u.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if info.State != "ready" || atomic.LoadInt32(notMod) != 1 || atomic.LoadInt32(calls) != 2 {
		t.Fatalf("state %q, 304s %d, calls %d", info.State, *notMod, *calls)
	}
	if atomic.LoadInt32(&found) != 1 {
		t.Fatal("OnFound must be called once per version")
	}

	// after a restart, the installer on disk is reused without downloading again
	u2 := NewAppUpdater(dir)
	info, _ = u2.Check(context.Background(), false)
	if info.State != "ready" {
		t.Fatalf("expected the downloaded installer to be reused, state %q", info.State)
	}
}

func TestAppUpdateRejectsBadChecksum(t *testing.T) {
	body := fakeExe()
	fakeGitHub(t, "v99.0.0", body, "sha256:"+hex.EncodeToString(make([]byte, 32)))
	dir := t.TempDir()
	u := NewAppUpdater(dir)
	if _, err := u.Check(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Prepare(); err == nil {
		t.Fatal("a file with the wrong checksum must be refused")
	}
	if u.Info().State != "" || u.Info().Error == "" {
		t.Fatalf("unexpected info %+v", u.Info())
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatalf("nothing should be left behind, found %d files", len(files))
	}
}

func TestAppUpdateNotNewer(t *testing.T) {
	fakeGitHub(t, "v"+AppVersion, fakeExe(), "")
	dir := t.TempDir()
	// an installer of the running version left over from the last update is removed
	old := filepath.Join(dir, "PDM-Setup-"+AppVersion+".exe")
	_ = os.WriteFile(old, []byte("MZ"), 0o644)
	u := NewAppUpdater(dir)
	if _, err := os.Stat(old); err == nil {
		t.Fatal("old installer should be cleaned up")
	}
	info, err := u.Check(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if info.Available || info.State != "" {
		t.Fatalf("same version must not be offered: %+v", info)
	}
	if _, err := u.Prepare(); err == nil {
		t.Fatal("Prepare without an update must fail")
	}
}
