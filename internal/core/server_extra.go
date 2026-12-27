package core

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ---------- several links at once ----------

const maxBatch = 200

type batchFail struct {
	URL   string `json:"url"`
	Error string `json:"error"`
}

// hBatch adds a list of links. Whether a link is a file or a page with a video is found out
// here; the videos themselves are only looked at when their turn comes.
func (s *Server) hBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URLs      []string `json:"urls"`
		Dir       string   `json:"dir"`
		Mode      string   `json:"mode"`
		Quality   string   `json:"quality"`
		Scheduled bool     `json:"scheduled"`
		Subs      bool     `json:"subs"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if len(req.URLs) > maxBatch {
		writeErr(w, errors.New("Add at most 200 links at a time."))
		return
	}
	reqs := make([]AddRequest, len(req.URLs))
	errs := make([]error, len(req.URLs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, u := range req.URLs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			reqs[i], errs[i] = classifyLink(r.Context(), strings.TrimSpace(u))
		}()
	}
	wg.Wait()
	if r.Context().Err() != nil {
		return // the window was closed meanwhile
	}
	added, dups := 0, 0
	failed := []batchFail{}
	for i, a := range reqs { // one after the other, so they stay in the order of the list
		err := errs[i]
		if err == nil {
			a.Dir, a.Scheduled = req.Dir, req.Scheduled
			if a.Kind == "media" {
				a.Mode, a.Quality, a.Subs = req.Mode, req.Quality, req.Subs
			}
			_, err = s.M.Add(a)
		}
		switch {
		case err == nil:
			added++
		case errors.Is(err, ErrDuplicate):
			dups++
		default:
			failed = append(failed, batchFail{req.URLs[i], err.Error()})
		}
	}
	writeJSON(w, map[string]interface{}{"added": added, "duplicates": dups, "failed": failed})
}

func classifyLink(ctx context.Context, raw string) (AddRequest, error) {
	if IsTorrentLink(raw) {
		return AddRequest{}, errors.New("Torrents are added one at a time, so that you can choose the files.")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "ftp") {
		return AddRequest{}, errors.New("Enter a valid link (http, https or ftp).")
	}
	file := func(a *Analysis) AddRequest {
		return AddRequest{URL: a.URL, Kind: "file", FileName: a.FileName, Title: a.Title, Site: a.Site, Total: a.Size}
	}
	if u.Scheme == "ftp" {
		return file(ftpAnalysis(u)), nil
	}
	media := AddRequest{URL: raw, Kind: "media"}
	ext := strings.ToLower(path.Ext(u.Path))
	direct := directExts[ext]
	if !direct && isMediaPage(u) {
		return media, nil // a known video site: no need to ask
	}
	a, err := probeFile(ctx, raw)
	switch {
	case err != nil && direct:
		return AddRequest{}, err
	case err != nil:
		return media, nil // many sites refuse simple requests; yt-dlp knows how to talk to them
	case !direct && (strings.Contains(a.ContentType, "html") || strings.Contains(a.ContentType, "mpegurl") || strings.Contains(a.ContentType, "dash+xml")):
		return media, nil
	}
	return file(a), nil
}

// ---------- checksums ----------

func (s *Server) hChecksum(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	s.M.mu.Lock()
	d := s.M.downloads[req.ID]
	p := ""
	if d != nil && d.Status == StCompleted && !d.Playlist {
		p = d.FilePath
	}
	s.M.mu.Unlock()
	f, err := os.Open(p)
	if err != nil {
		writeErr(w, errors.New("File not found; it may have been moved or deleted."))
		return
	}
	defer f.Close()
	h256, h1, h5 := sha256.New(), sha1.New(), md5.New()
	n, err := io.CopyBuffer(io.MultiWriter(h256, h1, h5), ctxReader{r.Context(), f}, make([]byte, 1<<20))
	if err != nil {
		writeErr(w, errors.New("the file could not be read"))
		return
	}
	hx := func(b []byte) string { return hex.EncodeToString(b) }
	writeJSON(w, map[string]interface{}{"name": filepath.Base(p), "size": n,
		"sha256": hx(h256.Sum(nil)), "sha1": hx(h1.Sum(nil)), "md5": hx(h5.Sum(nil))})
}

// ctxReader stops reading when the window that asked is closed.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// ---------- installing the extension by dragging it into the browser ----------

func (s *Server) extDir(browser string) string {
	return filepath.Join(s.DataDir, "eklenti", SanitizeFileName(browser))
}

// hExtPrepare writes the extension's folder, opens the browser's extensions page next to PDM
// and switches on Developer mode there. The interface follows through "extInstall" events
// (prepare → prepared | prepare-failed).
func (s *Server) hExtPrepare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Browser string `json:"browser"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	id := SanitizeFileName(req.Browser)
	b := s.browser(id)
	if b == nil || !b.Supported || b.Store {
		writeErr(w, errors.New("the extension cannot be installed this way in this browser"))
		return
	}
	dir := s.extDir(id)
	dr, ok := s.Platform.(ExtDragger)
	if ok && !s.extAutoMu.TryLock() {
		writeErr(w, errors.New("An extension installation is already running; please wait."))
		return
	}
	if err := WriteExtension(s.Ext, dir, id, s.Key); err != nil {
		if ok {
			s.extAutoMu.Unlock()
		}
		writeErr(w, errors.New("the extension files could not be prepared: "+err.Error()))
		return
	}
	page := b.ExtPageURL
	if ok {
		go func() {
			defer s.extAutoMu.Unlock()
			pub := func(state, msg string) {
				s.M.Broker.Publish("extInstall", map[string]string{"id": id, "state": state, "msg": msg})
			}
			if err := dr.PrepareExtensionPage(id, func(m string) { pub("prepare", m) }); err != nil {
				pub("prepare-failed", err.Error())
				return
			}
			pub("prepared", "")
		}()
	} else if p, err := s.Platform.InstallExtension(id, dir); err == nil {
		page = p
	}
	writeJSON(w, map[string]interface{}{"path": dir, "extPageUrl": page, "drag": ok})
}

// hExtDrag starts a drag of the extension's folder; the answer comes when the button is released.
func (s *Server) hExtDrag(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Browser string `json:"browser"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	dr, ok := s.Platform.(ExtDragger)
	dir := s.extDir(req.Browser)
	if !ok || !fileExists(filepath.Join(dir, "manifest.json")) {
		writeErr(w, errors.New("the extension files are not ready"))
		return
	}
	dropped, err := dr.DragExtension(dir)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"dropped": dropped})
}

// ---------- pairing ----------
//
// The extension PDM installs carries the key in its folder. One installed from a browser's
// add-on site has none: it asks here, and only the user, in PDM's own window, can hand the
// key over. The code shown on both sides makes sure it is this extension that is asking.

const pairPath = "/api/ext/pair"

var pairTimeout = 90 * time.Second // a variable only so tests can shorten it

var pairCodeRe = regexp.MustCompile(`^\d{4}$`)

func (s *Server) hExtPair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Browser string `json:"browser"`
		Code    string `json:"code"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	refuse := func(msg string) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":"`+msg+`"}`)
	}
	// an Origin is required: only a browser sets chrome-extension:// or moz-extension://
	if !isExtOrigin(r.Header.Get("Origin")) || !pairCodeRe.MatchString(req.Code) || s.M.Broker.Count() == 0 && s.Platform == nil {
		refuse("PDM cannot connect this extension.")
		return
	}
	id, answer := newID(), make(chan bool, 1)
	s.pairMu.Lock()
	if len(s.pairs) > 0 {
		s.pairMu.Unlock()
		refuse("PDM is already asking about another extension.")
		return
	}
	s.pairs = map[string]chan bool{id: answer}
	s.pairMu.Unlock()
	defer func() {
		s.pairMu.Lock()
		delete(s.pairs, id)
		s.pairMu.Unlock()
		s.M.Broker.Publish("extPairEnd", map[string]string{"id": id})
	}()
	if s.Platform != nil {
		s.Platform.ShowWindow()
	}
	ask := map[string]string{"id": id, "browser": SanitizeFileName(req.Browser), "code": req.Code}
	for i := 0; i < 40 && s.M.Broker.Count() == 0; i++ { // the window may be loading
		time.Sleep(250 * time.Millisecond)
	}
	s.M.Broker.Publish("extPair", ask)
	select {
	case ok := <-answer:
		if !ok {
			refuse("The connection was not allowed in PDM.")
			return
		}
		s.M.SeenBrowser(SanitizeFileName(req.Browser))
		writeJSON(w, map[string]string{"key": s.Key})
	case <-time.After(pairTimeout):
		refuse("Nobody answered in PDM.")
	case <-r.Context().Done():
	}
}

func (s *Server) hExtPairAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Allow bool   `json:"allow"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if !s.uiOrigin(r.Header.Get("Origin")) { // not even another extension with the key
		writeErr(w, errors.New("only PDM's window can answer"))
		return
	}
	s.pairMu.Lock()
	ch := s.pairs[req.ID]
	s.pairMu.Unlock()
	if ch != nil {
		select {
		case ch <- req.Allow:
		default:
		}
	}
	writeJSON(w, map[string]bool{"ok": true})
}
