package core

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Server struct {
	M        *Manager
	Platform Platform
	UI       fs.FS
	Ext      fs.FS
	DataDir  string
	Port     int
	Key      string // secret shared with our extension (see ExtKey)

	pendMu  sync.Mutex
	pending []map[string]interface{}
	srv     *http.Server

	outdatedMu sync.Mutex
	outdatedAt time.Time
	clipMu     sync.Mutex
	clipSeen   map[string]time.Time
	extAutoMu  sync.Mutex // one automatic extension install at a time
	pairMu     sync.Mutex
	pairs      map[string]chan bool // waiting pairing questions

	// JustUpdated is set when the installer restarted the app after an update; the
	// interface shows "PDM was updated" once.
	JustUpdated atomic.Bool
}

// KeyHeader carries the secret that proves a request comes from our own extension
// (or from the program itself). Other extensions and web pages don't know it.
const KeyHeader = "X-PDM-Key"

// DefaultDataDir is where settings, the download list and the key live.
func DefaultDataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	p := filepath.Join(base, "PDM")
	if _, err := os.Stat(p); err != nil {
		// installed before the rename (Hızlı İndir ≤ 1.0.8): keep that folder. The browser
		// extensions are loaded from it, so moving it would break them.
		if old := filepath.Join(base, "HizliIndir"); dirExists(old) {
			return old
		}
	}
	return p
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// ExtKey returns this installation's secret key, creating it on first use.
func ExtKey(dataDir string) string {
	p := filepath.Join(dataDir, "ext-key")
	if b, err := os.ReadFile(p); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		return strings.TrimSpace(string(b))
	}
	k := newID() + newID() + newID() + newID()
	_ = os.MkdirAll(dataDir, 0o755)
	_ = os.WriteFile(p, []byte(k), 0o600)
	return k
}

// PostLocal sends a command to the running program (used by the installer and second copies).
func PostLocal(port int, path string, body interface{}) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d%s", port, path), strings.NewReader(string(b)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	key := ExtKey(DefaultDataDir())
	req.Header.Set(KeyHeader, key)
	req.Header.Set("X-HZ-Key", key) // the same program before the rename (the installer closes it)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// Listen tries the app's port range and returns the listener.
func Listen() (net.Listener, int, error) {
	var lastErr error
	for p := BasePort; p < BasePort+PortCount; p++ {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return l, p, nil
		}
		lastErr = err
	}
	return nil, 0, lastErr
}

// FindRunning returns the port of an already running instance, or 0.
func FindRunning() int { return FindRunningOf(AppID) }

// LegacyAppID is what the program answered to /api/ping before it was renamed (Hızlı İndir).
const LegacyAppID = "hizliindir"

// FindRunningOf finds a running program that answers /api/ping with one of ids.
func FindRunningOf(ids ...string) int {
	cl := &http.Client{Timeout: 700 * time.Millisecond}
	for p := BasePort; p < BasePort+PortCount; p++ {
		resp, err := cl.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", p))
		if err != nil {
			continue
		}
		var v map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&v)
		resp.Body.Close()
		for _, id := range ids {
			if v["app"] == id {
				return p
			}
		}
	}
	return 0
}

// ForwardArgs sends this process' arguments to the running instance.
func ForwardArgs(port int, args []string) error {
	return PostLocal(port, "/api/activate", map[string]interface{}{"args": args})
}

func (s *Server) Serve(l net.Listener) error {
	mux := http.NewServeMux()
	api := func(p string, h http.HandlerFunc) { mux.HandleFunc(p, s.guard(h)) }

	api("/api/ping", s.hPing)
	api("/api/state", s.hState)
	api("/api/events", s.hEvents)
	api("/api/analyze", s.hAnalyze)
	api("/api/add", s.hAdd)
	api("/api/action", s.hAction)
	api("/api/bulk", s.hBulk)
	api("/api/settings", s.hSettings)
	api("/api/pick-folder", s.hPickFolder)
	api("/api/browsers", s.hBrowsers)
	api("/api/install-extension", s.hInstallExt)
	api("/api/components/install", s.hCompInstall)
	api("/api/components/refresh", s.hCompRefresh)
	api("/api/check-updates", s.hCheckUpdates)
	api("/api/app-update", s.hAppUpdate)
	api("/api/app-update/check", s.hAppUpdateCheck)
	api("/api/app-update/install", s.hAppUpdateInstall)
	api("/api/ext/add", s.hExtAdd)
	api("/api/ext/download/check", s.hExtDownloadCheck)
	api("/api/ext/download", s.hExtDownload)
	api("/api/ext/capture", s.hExtCapture)
	api("/api/leave-to-browser", s.hLeaveToBrowser)
	api("/api/ext/prepare", s.hExtPrepare)
	api("/api/ext/drag", s.hExtDrag)
	api(pairPath, s.hExtPair)
	api("/api/ext/pair/answer", s.hExtPairAnswer)
	api("/api/batch", s.hBatch)
	api("/api/checksum", s.hChecksum)
	api("/api/activate", s.hActivate)
	api("/api/show", s.hShow)
	api("/api/quit", s.hQuit)
	api("/api/tray-hint", s.hTrayHint)
	api("/api/open-url", s.hOpenURL)
	api("/api/after-done", s.hAfterDone)
	api("/api/power/cancel", s.hPowerCancel)
	api("/api/clipboard/add", s.hClipboardAdd)
	api("/api/torrent/upload", s.hTorrentUpload)
	api("/api/watch/stop", s.hWatchStop)
	api("/api/limit", s.hLimit)
	api("/api/relink", s.hRelink)
	api("/api/torrent/trackers", s.hTrackers)
	api("/api/torrent/trackers/add", s.hTrackersAdd)
	api("/api/open-player", s.hOpenPlayer)
	api("/api/stream/", s.hStream)
	api("/api/probe/", s.hProbe)
	api("/api/play/", s.hPlay)
	api("/api/subs/", s.hSubs)
	files := http.FileServer(http.FS(s.UI))
	mux.Handle("/", s.guard(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))

	s.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return s.srv.Serve(l)
}

func (s *Server) allowedOrigin(o string) bool {
	return o == "" || s.uiOrigin(o) || isExtOrigin(o)
}

// readOnly lists the only API paths that answer GET. Everything that changes
// something needs a POST with a JSON body, which web pages cannot send here
// (the browser asks first and we refuse their origin).
var readOnly = map[string]bool{
	"/api/ping": true, "/api/state": true, "/api/events": true, "/api/settings": true,
	"/api/browsers": true, "/api/ext/capture": true, "/api/app-update": true,
}

func isExtOrigin(o string) bool {
	for _, p := range []string{"chrome-extension://", "moz-extension://", "extension://"} {
		if strings.HasPrefix(o, p) {
			return true
		}
	}
	return false
}

func (s *Server) uiOrigin(o string) bool {
	return o == fmt.Sprintf("http://127.0.0.1:%d", s.Port) || o == fmt.Sprintf("http://localhost:%d", s.Port)
}

// keyOK checks the secret key (constant time).
func (s *Server) keyOK(r *http.Request) bool {
	k := r.Header.Get(KeyHeader)
	if k == "" {
		k = r.Header.Get("X-HZ-Key") // the extension of the same program before the rename, until the browser reloads it
	}
	return s.Key != "" && len(k) == len(s.Key) && subtle.ConstantTimeCompare([]byte(k), []byte(s.Key)) == 1
}

// guard blocks DNS rebinding, ordinary web pages and foreign extensions.
//   - the program's own page (same origin) may do everything;
//   - our extension and our own processes must send the secret key;
//   - anything else may only read harmless GET endpoints (and cannot read the answer cross-origin).
func (s *Server) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if hh, _, err := net.SplitHostPort(host); err == nil {
			host = hh
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		o := r.Header.Get("Origin")
		if !s.allowedOrigin(o) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// no web page may show the interface in a frame and trick the user into clicking it
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if o != "" {
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, "+KeyHeader+", X-HZ-Key")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		api := strings.HasPrefix(r.URL.Path, "/api/")
		if api && r.Method != http.MethodPost && !((r.Method == http.MethodGet || r.Method == http.MethodHead) && (readOnly[r.URL.Path] || isMediaPath(r.URL.Path))) {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "json required", http.StatusUnsupportedMediaType)
			return
		}
		trusted := s.uiOrigin(o) || s.keyOK(r)
		if api && !trusted && r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.URL.Path != "/api/ping" && r.URL.Path != pairPath {
			// e.g. <img src="http://127.0.0.1:41730/api/events">: the page cannot read the answer,
			// but it would count as a connected interface and swallow waiting links
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == pairPath && r.Method == http.MethodPost && isExtOrigin(o) {
			h(w, r) // an extension without a key asks for one; the user decides in PDM's window
			return
		}
		if api && !trusted && (r.Method == http.MethodPost || (isExtOrigin(o) && r.URL.Path != "/api/ping" && !isMediaPath(r.URL.Path))) {
			if isExtOrigin(o) {
				s.noteOutdatedExtension()
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "The browser extension is out of date. Reload PDM (↻) on the browser's extensions page.", "outdated": true})
			return
		}
		if api && r.URL.Path == "/api/ping" && isExtOrigin(o) && !trusted && r.URL.Query().Get("pair") == "" { // pair=1: a store copy that is not connected yet
			s.noteOutdatedExtension()
		}
		h(w, r)
	}
}

// noteOutdatedExtension tells the interface (at most every 10 minutes) that a browser
// still runs the old extension, which has no key yet.
func (s *Server) noteOutdatedExtension() {
	s.outdatedMu.Lock()
	due := time.Since(s.outdatedAt) > 10*time.Minute
	if due {
		s.outdatedAt = time.Now()
	}
	s.outdatedMu.Unlock()
	if due {
		s.M.Broker.Publish("extOutdated", map[string]interface{}{})
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func readJSON(r *http.Request, v interface{}) error {
	if r.Method != http.MethodPost {
		return errors.New("POST required")
	}
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20))
	return dec.Decode(v)
}

func (s *Server) hPing(w http.ResponseWriter, r *http.Request) {
	if b := r.URL.Query().Get("browser"); b != "" {
		s.M.SeenBrowser(SanitizeFileName(b))
	}
	a1, a2 := ThemeColors(s.M.Settings())
	writeJSON(w, map[string]interface{}{"ok": true, "app": AppID, "version": AppVersion, "accent": a1, "accent2": a2, "torrent": s.M.Settings().TorrentHandler})
}

func (s *Server) hState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{
		"version":     AppVersion,
		"port":        s.Port,
		"os":          runtime.GOOS,
		"settings":    s.M.Settings(),
		"uiLang":      Lang(s.M.Settings()),
		"downloads":   s.M.List(),
		"components":  s.M.Components().List(),
		"palettes":    Palettes,
		"afterDone":   s.M.AfterDone(),
		"appUpdate":   s.M.AppUpdater().Info(),
		"justUpdated": s.JustUpdated.Swap(false),
	})
}

func (s *Server) hEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	ch := s.M.Broker.Subscribe()
	defer s.M.Broker.Unsubscribe(ch)
	fmt.Fprint(w, ": hello\n\n")
	fl.Flush()
	// deliver links that arrived before the window was ready
	s.pendMu.Lock()
	pend := s.pending
	s.pending = nil
	s.pendMu.Unlock()
	for _, p := range pend {
		b, _ := json.Marshal(Event{Type: "external", Data: p})
		fmt.Fprintf(w, "data: %s\n\n", b)
	}
	fl.Flush()
	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case b := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		case <-tick.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

func (s *Server) hAnalyze(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL      string `json:"url"`
		Playlist bool   `json:"playlist"`
		CookieID string `json:"cookieId"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	a, err := s.M.Analyze(r.Context(), req.URL, req.Playlist, req.CookieID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, a)
}

func (s *Server) hAdd(w http.ResponseWriter, r *http.Request) {
	var req AddRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	d, err := s.M.Add(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, d)
}

func (s *Server) hAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs    []string `json:"ids"`
		Action string   `json:"action"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.M.Action(req.IDs, req.Action); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hBulk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	switch req.Action {
	case "pauseAll":
		s.M.PauseAll()
	case "resumeAll":
		s.M.ResumeAll()
	case "clearCompleted":
		s.M.ClearCompleted()
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.M.Settings())
		return
	}
	var st Settings
	if err := readJSON(r, &st); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, s.M.UpdateSettings(st))
}

func (s *Server) hPickFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Start string `json:"start"`
	}
	_ = readJSON(r, &req)
	if s.Platform == nil {
		writeErr(w, errors.New("not supported"))
		return
	}
	p, err := s.Platform.PickFolder(req.Start)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]string{"path": p})
}

func (s *Server) hBrowsers(w http.ResponseWriter, r *http.Request) {
	var list []BrowserInfo
	if s.Platform != nil {
		list = s.Platform.Browsers()
	}
	seen := s.M.BrowserLastSeen()
	for i := range list {
		list[i].LastSeen = seen[list[i].ID]
	}
	writeJSON(w, list)
}

// WriteExtension copies the embedded extension into dst and tags it with the browser id.
func WriteExtension(src fs.FS, dst, browserID, key string) error {
	_ = os.RemoveAll(dst)
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		if p == "manifest.json" {
			b = setManifestVersion(b) // the extension always carries the program's version
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		return err
	}
	cfg, _ := json.Marshal(map[string]string{"browser": browserID, "app": AppID, "key": key})
	return os.WriteFile(filepath.Join(dst, "browser.json"), cfg, 0o644)
}

func (s *Server) hInstallExt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Browser string `json:"browser"`
		Auto    bool   `json:"auto"` // load it into the browser automatically (else: open the page, the user does the rest)
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	id := SanitizeFileName(req.Browser)
	if b := s.browser(id); b != nil && b.Store {
		note := b.Note
		if FirefoxAddonURL != "" {
			if _, err := s.Platform.InstallExtension(id, ""); err != nil {
				writeErr(w, err)
				return
			}
			note = ""
		}
		writeJSON(w, map[string]interface{}{"extPageUrl": FirefoxAddonURL, "manual": true, "note": note, "auto": false})
		return
	}
	dst := filepath.Join(s.DataDir, "eklenti", id)
	if req.Auto {
		if ai, ok := s.Platform.(ExtAutoInstaller); ok {
			if !s.extAutoMu.TryLock() {
				writeErr(w, errors.New("An extension installation is already running; please wait."))
				return
			}
			if err := WriteExtension(s.Ext, dst, id, s.Key); err != nil {
				s.extAutoMu.Unlock()
				writeErr(w, fmt.Errorf("the extension files could not be prepared: %v", err))
				return
			}
			go s.autoInstallExt(ai, id, dst)
			writeJSON(w, map[string]interface{}{"path": dst, "extPageUrl": s.extPage(id), "auto": true})
			return
		}
	}
	if err := WriteExtension(s.Ext, dst, id, s.Key); err != nil {
		writeErr(w, fmt.Errorf("the extension files could not be prepared: %v", err))
		return
	}
	page := ""
	if s.Platform != nil {
		var err error
		page, err = s.Platform.InstallExtension(id, dst)
		if err != nil {
			writeErr(w, err)
			return
		}
	}
	writeJSON(w, map[string]interface{}{"path": dst, "extPageUrl": page, "auto": false})
}

func (s *Server) browser(id string) *BrowserInfo {
	if s.Platform != nil {
		for _, b := range s.Platform.Browsers() {
			if b.ID == id {
				return &b
			}
		}
	}
	return nil
}

func (s *Server) extPage(id string) string {
	if b := s.browser(id); b != nil {
		return b.ExtPageURL
	}
	return "chrome://extensions"
}

// autoInstallExt loads the extension into the browser and waits until it calls in.
// The interface follows along through "extInstall" events (running → done | failed).
func (s *Server) autoInstallExt(ai ExtAutoInstaller, id, dir string) {
	defer s.extAutoMu.Unlock()
	start := nowMs()
	pub := func(state, msg string) {
		s.M.Broker.Publish("extInstall", map[string]string{"id": id, "state": state, "msg": msg})
	}
	pub("running", "Starting…")
	if err := ai.AutoInstallExtension(id, dir, func(m string) { pub("running", m) }); err != nil {
		pub("failed", err.Error())
		return
	}
	pub("running", "Waiting for the extension to connect to the app…")
	for i := 0; i < 40; i++ {
		if s.M.BrowserLastSeen()[id] >= start {
			pub("done", "")
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	pub("failed", "The extension was loaded but did not connect to the app. Check the extensions page for a red error under PDM.")
}

func (s *Server) hCompInstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	comps := s.M.Components()
	ids := []string{req.ID}
	if req.ID == "missing" {
		ids = comps.Missing()
	}
	for _, id := range ids {
		go func(id string) {
			var err error
			if comps.Installed(id) {
				err = s.M.ReplaceComponent(id)
			} else {
				err = comps.Install(id)
			}
			if err == nil {
				s.M.Broker.Publish("toast", map[string]string{"kind": "success", "msg": "Component ready: " + comps.Name(id)})
			}
		}(id)
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hCompRefresh(w http.ResponseWriter, r *http.Request) {
	go s.M.Components().Refresh()
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hCheckUpdates(w http.ResponseWriter, r *http.Request) {
	latest, err := LatestYtdlpVersion()
	if err != nil {
		writeErr(w, errors.New("Could not check for updates."))
		return
	}
	cur := ""
	for _, c := range s.M.Components().List() {
		if c.ID == "ytdlp" {
			cur = c.Version
		}
	}
	writeJSON(w, map[string]interface{}{"current": cur, "latest": latest, "update": cur != "" && cur != latest})
}

func (s *Server) hAppUpdate(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.M.AppUpdater().Info())
}

// hAppUpdateCheck: "Check for updates" (a new version is downloaded right away).
func (s *Server) hAppUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := s.M.AppUpdater().Check(ctx, true)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, info)
}

// hAppUpdateInstall downloads the new version if needed, starts its installer and closes the app.
func (s *Server) hAppUpdateInstall(w http.ResponseWriter, r *http.Request) {
	inst, ok := s.Platform.(AppInstaller)
	if !ok {
		writeErr(w, errors.New("Updates can only be installed in the Windows app."))
		return
	}
	upd := s.M.AppUpdater()
	p, err := upd.Prepare()
	if err != nil {
		writeErr(w, err)
		return
	}
	upd.SetInstalling(true)
	if err := inst.InstallAppUpdate(p); err != nil {
		upd.SetInstalling(false)
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// HandleExternal processes a link coming from our extension (which proved itself with the key).
func (s *Server) HandleExternal(req ExtRequest) { s.handleExternal(req, true) }

// handleExternal: allowQuick=false always opens the "New download" window. pdm:// links
// can be opened by any web page, so they never start a download without the user's OK,
// even when "Quick add" is on.
func (s *Server) handleExternal(req ExtRequest, allowQuick bool) {
	s.M.SeenBrowser(SanitizeFileName(req.Browser))
	cookieID := req.CookieID
	if cookieID == "" {
		cookieID = s.M.StoreCookies(req.Cookies)
	}
	pageURL := firstNonEmpty(req.PageURL, req.MediaURL)
	st := s.M.Settings()
	if allowQuick && st.QuickExtDownloads && !IsTorrentLink(pageURL) {
		_, err := s.M.Add(AddRequest{
			URL: pageURL, MediaURL: req.MediaURL, Referer: req.Referer, Kind: "media",
			Mode: st.DefaultMode, Quality: st.DefaultQuality, Title: req.Title, CookieID: cookieID,
		})
		if err == nil {
			s.M.Broker.Publish("toast", map[string]string{"kind": "info", "msg": "Added to the queue: " + req.Title})
			if s.Platform != nil {
				s.Platform.Notify(s.M.tr("Download started"), req.Title)
			}
		}
		return
	}
	s.showExternal(map[string]interface{}{
		"pageUrl": pageURL, "mediaUrl": req.MediaURL, "title": req.Title,
		"referer": req.Referer, "cookieId": cookieID, "browser": req.Browser,
	})
}

// showExternal brings the window up and opens the "New download" dialog with payload.
func (s *Server) showExternal(payload map[string]interface{}) {
	if s.Platform != nil {
		s.Platform.ShowWindow()
	}
	if s.M.Broker.Count() == 0 {
		s.pendMu.Lock()
		s.pending = append(s.pending, payload)
		s.pendMu.Unlock()
		return
	}
	s.M.Broker.Publish("external", payload)
}

func (s *Server) hExtAdd(w http.ResponseWriter, r *http.Request) {
	var req ExtRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if firstNonEmpty(req.PageURL, req.MediaURL) == "" {
		writeErr(w, errors.New("no link"))
		return
	}
	s.HandleExternal(req)
	writeJSON(w, map[string]interface{}{"ok": true, "quick": s.M.Settings().QuickExtDownloads})
}

// captureDecision decides whether a browser download should be taken over.
func (s *Server) captureDecision(req ExtDownload) (bool, string) {
	st := s.M.Settings()
	if isTorrentDownload(req) && st.TorrentHandler {
		// .torrent files are tiny: size and type rules don't apply, the user wants them here
		if s.M.TakeBypass(req.URL) {
			return false, "left to the browser"
		}
		return true, ""
	}
	if !st.CaptureDownloads {
		return false, "off"
	}
	pu, err := url.Parse(req.URL)
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") || pu.Host == "" {
		return false, "unsupported address"
	}
	h := strings.ToLower(pu.Hostname())
	if h == "127.0.0.1" || h == "localhost" {
		return false, "local address"
	}
	if s.M.TakeBypass(req.URL) {
		return false, "left to the browser"
	}
	if req.Size > 0 && st.CaptureMinKB > 0 && req.Size < int64(st.CaptureMinKB)*1024 {
		return false, "small file"
	}
	name := strings.ToLower(firstNonEmpty(req.Filename, path.Base(pu.Path)))
	ext := strings.TrimPrefix(path.Ext(name), ".")
	if ext != "" {
		for _, x := range strings.Fields(strings.ToLower(strings.ReplaceAll(st.CaptureSkipExts, ",", " "))) {
			if strings.TrimPrefix(x, ".") == ext {
				return false, "skipped type"
			}
		}
	}
	return true, ""
}

func isTorrentDownload(req ExtDownload) bool {
	return IsTorrentLink(req.URL) || strings.EqualFold(path.Ext(req.Filename), ".torrent") || strings.Contains(strings.ToLower(req.Mime), "bittorrent")
}

// hExtDownloadCheck only answers "would you take it?" — nothing is added yet,
// so the browser download is never touched unless we really take it.
func (s *Server) hExtDownloadCheck(w http.ResponseWriter, r *http.Request) {
	var req ExtDownload
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	s.M.SeenBrowser(SanitizeFileName(req.Browser))
	ok, why := s.captureDecision(req)
	writeJSON(w, map[string]interface{}{"accept": ok, "reason": why})
}

// hExtDownload adds a browser download that the extension has already cancelled.
func (s *Server) hExtDownload(w http.ResponseWriter, r *http.Request) {
	var req ExtDownload
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if dup := s.M.FindUnfinished(req.URL, "", ""); dup != nil {
		s.M.Broker.Publish("toast", map[string]string{"kind": "info", "msg": "Already downloading: " + dup.Title})
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	cookieID := s.M.StoreCookies(req.Cookies)
	if isTorrentDownload(req) {
		// a .torrent: show its files so the user can choose (and watch)
		s.showExternal(map[string]interface{}{"pageUrl": req.URL, "referer": req.Referer, "cookieId": cookieID, "browser": req.Browser, "torrent": true})
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	name := strings.TrimSpace(req.Filename)
	size := req.Size
	if name == "" || size <= 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		if a, err := probeFile(ctx, req.URL); err == nil && !strings.Contains(a.ContentType, "text/html") {
			if name == "" {
				name = a.FileName
			}
			if size <= 0 {
				size = a.Size
			}
		}
		cancel()
	}
	if name == "" {
		if pu, err := url.Parse(req.URL); err == nil {
			name = path.Base(pu.Path)
		}
	}
	if name == "" || name == "/" || name == "." {
		name = "download"
	}
	name = SanitizeFileName(name)
	s.M.SeenBrowser(SanitizeFileName(req.Browser))

	if s.M.Settings().QuickExtDownloads {
		d, err := s.M.Add(AddRequest{
			URL: req.URL, OrigURL: req.OrigURL, Referer: req.Referer, Kind: "file", FileName: name, Title: name,
			Total: size, CookieID: cookieID, UserAgent: req.UserAgent,
		})
		if err != nil && err != ErrDuplicate {
			writeErr(w, err)
			return
		}
		s.M.Broker.Publish("toast", map[string]string{"kind": "success", "msg": "Taken over from the browser: " + d.Title})
		if s.Platform != nil {
			s.Platform.Notify(s.M.tr("Download started"), d.Title)
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	// ask first: open the "New download" window already filled in
	host := ""
	if pu, err := url.Parse(req.URL); err == nil {
		host = pu.Hostname()
	}
	s.showExternal(map[string]interface{}{
		"pageUrl": req.URL, "referer": req.Referer, "cookieId": cookieID, "browser": req.Browser,
		"userAgent": req.UserAgent, "origUrl": req.OrigURL,
		"file": map[string]interface{}{"fileName": name, "size": size, "site": host, "mime": req.Mime},
	})
	writeJSON(w, map[string]bool{"ok": true})
}

// hLeaveToBrowser gives a captured download back to the browser (opens the link once without capturing).
func (s *Server) hLeaveToBrowser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		writeErr(w, errors.New("invalid address"))
		return
	}
	s.M.AllowBrowserOnce(req.URL)
	if s.Platform != nil {
		_ = s.Platform.OpenPath(req.URL)
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// hExtCapture reads or switches download capturing (popup switch).
func (s *Server) hExtCapture(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req struct {
			On bool `json:"on"`
		}
		if err := readJSON(r, &req); err != nil {
			writeErr(w, err)
			return
		}
		st := s.M.Settings()
		st.CaptureDownloads = req.On
		s.M.UpdateSettings(st)
	}
	writeJSON(w, map[string]bool{"on": s.M.Settings().CaptureDownloads})
}

// ParseProtocolURL understands pdm://add?url=...&media=...&title=...
func ParseProtocolURL(raw string) (ExtRequest, bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, AppID) {
		return ExtRequest{}, false
	}
	q := u.Query()
	req := ExtRequest{PageURL: q.Get("url"), MediaURL: q.Get("media"), Title: q.Get("title"), Referer: q.Get("referer"), Browser: q.Get("browser")}
	if req.PageURL == "" && req.MediaURL == "" {
		return req, false
	}
	return req, true
}

func (s *Server) HandleArgs(args []string) {
	for _, a := range args {
		if req, ok := ParseProtocolURL(a); ok {
			s.handleExternal(req, false)
			return
		}
		if IsTorrentLink(a) {
			// a magnet link clicked anywhere in Windows
			s.showExternal(map[string]interface{}{"pageUrl": a, "torrent": true})
			return
		}
		if strings.EqualFold(filepath.Ext(a), ".torrent") && fileExists(a) {
			// a .torrent file opened from Explorer
			if an, err := s.M.AttachTorrentFile(a); err == nil {
				s.showExternal(map[string]interface{}{"analysis": an})
			} else {
				s.M.Broker.Publish("toast", map[string]string{"kind": "error", "msg": err.Error()})
				if s.Platform != nil {
					s.Platform.ShowWindow()
				}
			}
			return
		}
	}
	if s.Platform != nil {
		for _, a := range args {
			if a == "--tray" {
				return
			}
			if a == "--updated" {
				s.JustUpdated.Store(true)
			}
		}
		s.Platform.ShowWindow()
	}
}

func (s *Server) hActivate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Args []string `json:"args"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	s.HandleArgs(req.Args)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hShow(w http.ResponseWriter, r *http.Request) {
	if s.Platform != nil {
		s.Platform.ShowWindow()
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hQuit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]bool{"ok": true})
	if s.Platform != nil {
		go s.Platform.Quit()
	}
}

func (s *Server) hTrayHint(w http.ResponseWriter, r *http.Request) {
	s.M.SetTrayHintShown()
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hOpenURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if !strings.HasPrefix(req.URL, "https://") {
		writeErr(w, errors.New("invalid address"))
		return
	}
	if s.Platform != nil {
		_ = s.Platform.OpenPath(req.URL)
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// hAfterDone sets what happens when all downloads are finished (nothing | sleep | shutdown).
func (s *Server) hAfterDone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]string{"action": s.M.SetAfterDone(req.Action)})
}

func (s *Server) hPowerCancel(w http.ResponseWriter, r *http.Request) {
	var req struct{}
	_ = readJSON(r, &req)
	s.M.CancelPower()
	writeJSON(w, map[string]bool{"ok": true})
}

// Clipboard is called by the platform when a new link was copied. It returns true
// when the user should be asked whether to download it.
func (s *Server) Clipboard(text string) bool {
	if !s.M.Settings().ClipboardWatch {
		return false
	}
	u, ok := LooksDownloadable(text)
	if !ok || s.M.FindUnfinished(u, "", "") != nil {
		return false
	}
	s.clipMu.Lock()
	defer s.clipMu.Unlock()
	if s.clipSeen == nil {
		s.clipSeen = map[string]time.Time{}
	}
	for k, t := range s.clipSeen {
		if time.Since(t) > 10*time.Minute {
			delete(s.clipSeen, k)
		}
	}
	if _, seen := s.clipSeen[u]; seen {
		return false // asked about this one a moment ago
	}
	s.clipSeen[u] = time.Now()
	return true
}

// OpenAdd shows the window with the "New download" dialog for url.
func (s *Server) OpenAdd(url string) {
	s.showExternal(map[string]interface{}{"pageUrl": url})
}

// hClipboardAdd: the interface's "Download" button on the clipboard notice.
func (s *Server) hClipboardAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	s.OpenAdd(req.URL)
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) Shutdown() {
	if s.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = s.srv.Shutdown(ctx)
	}
}
