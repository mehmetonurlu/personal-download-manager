package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"pdm/internal/httpdl"
	"pdm/internal/torrent"
)

// kill stops the job: the external program, or the torrent.
func (j *job) kill() {
	if j.tor != nil {
		j.tor.Close()
		return
	}
	if j.nat != nil {
		j.nat.Stop()
		return
	}
	killTree(j.cmd)
}

type job struct {
	cmd        *exec.Cmd
	stopReason string // "", pause, delete
	deleteFile bool
	useAria    bool
	conns      int
	lastEmit   time.Time
	lastStatus string
	lastPhase  string
	lastPath   string
	removed    *Download
	tor        *torrent.Torrent // set for torrent downloads instead of cmd
	nat        *httpdl.Download // set for files downloaded by the PDM engine
	permanent  bool             // the server refused the file (403, 404…): no fallback

	// time accounting for the statistics
	markAt   time.Time
	markProc bool
	baseSet  bool

	fresh   bool   // a new download, not a resumed one
	collide string // yt-dlp found a file with the same name already there
}

type Manager struct {
	mu           sync.Mutex
	saveMu       sync.Mutex // one Save at a time: the files are written in the order the snapshots were taken
	appUpd       *AppUpdater
	dataDir      string
	settings     Settings
	downloads    map[string]*Download
	jobs         map[string]*job
	dirty        bool                 // something important changed: save within 2 s
	progDirty    bool                 // only progress numbers changed: save within 10 s
	browsers     map[string]int64     // browser id -> last seen (ms)
	bypass       map[string]time.Time // URLs the extension should leave to the browser once
	hold         int                  // >0: don't start downloads (a component is being replaced)
	afterDone    string               // "", sleep, shutdown — what to do when everything finished
	powerTimer   *time.Timer          // running "When done" countdown
	powerPending bool                 // a download ended since "When done" was chosen: count down once all are done
	tc           *torrent.Client
	tcOnce       sync.Once
	playing      int             // videos being played right now (the player keeps the computer awake)
	plays        map[string]int  // open player streams per download
	stopWatch    map[string]bool // the player was closed: end "watching" once its streams are gone
	metaMu       sync.Mutex
	metaCalls    map[[20]byte]*metaCall // magnet lookups running now, shared by everyone who asks

	Broker   *Broker
	comps    *Components
	platform Platform

	// OnSettings is called after the settings change.
	OnSettings func(Settings)
}

func NewManager(dataDir string, tools Tools, defaultDownloadDir string, p Platform) *Manager {
	m := &Manager{
		dataDir:   dataDir,
		downloads: map[string]*Download{},
		jobs:      map[string]*job{},
		browsers:  map[string]int64{},
		bypass:    map[string]time.Time{},
		plays:     map[string]int{},
		stopWatch: map[string]bool{},
		Broker:    NewBroker(),
		platform:  p,
	}
	m.comps = NewComponents(tools, func(list []ComponentInfo) { m.Broker.Publish("components", list) })
	m.comps.Swap = m.swapTools
	m.appUpd = NewAppUpdater(filepath.Join(dataDir, "update"))
	m.appUpd.OnEvent = func(i AppUpdateInfo) { m.Broker.Publish("appUpdate", i) }
	m.appUpd.OnFound = func(i AppUpdateInfo) {
		if m.platform != nil {
			m.notify("PDM %s is ready", "Open PDM and click “Restart and update”. Your downloads continue after the update.", i.Latest)
		}
	}
	_ = os.MkdirAll(dataDir, 0o755)
	_ = os.MkdirAll(m.cookieDir(), 0o700)
	m.settings = DefaultSettings(defaultDownloadDir)
	m.load()
	if m.settings.DownloadDir == "" {
		m.settings.DownloadDir = defaultDownloadDir
	}
	applyProxy(m.settings)
	go m.saver()
	go m.scheduler()
	return m
}

func (m *Manager) Components() *Components { return m.comps }

// tr translates texts shown outside the interface (notifications).
func (m *Manager) tr(en string, args ...any) string { return Tr(Lang(m.Settings()), en, args...) }

func (m *Manager) notify(title, msg string, titleArgs ...any) {
	if m.platform != nil {
		m.platform.Notify(m.tr(title, titleArgs...), m.tr(msg))
	}
}

// AppUpdater checks for and downloads new versions of PDM itself.
func (m *Manager) AppUpdater() *AppUpdater { return m.appUpd }

// AppUpdateLoop checks for new PDM versions every 15 minutes while the setting is on.
func (m *Manager) AppUpdateLoop() {
	m.appUpd.Loop(func() bool { return m.Settings().AutoCheckApp })
}

// UIConnected reports whether the interface is connected to the live event stream.
func (m *Manager) UIConnected() bool { return m.Broker.Count() > 0 }

// Start resumes downloads that were queued or running when the app last closed.
func (m *Manager) Start() { m.schedule() }

func (m *Manager) childEnv() []string {
	env := os.Environ()
	t := m.comps.Tools()
	env = append(env, "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1")
	sep := string(os.PathListSeparator)
	for i, e := range env {
		if strings.HasPrefix(strings.ToUpper(e), "PATH=") {
			env[i] = e[:5] + t.Dir + sep + t.FFmpegDir() + sep + e[5:]
		}
	}
	return env
}

// ---------- persistence ----------

func (m *Manager) load() {
	if b, err := os.ReadFile(filepath.Join(m.dataDir, "settings.json")); err == nil {
		if json.Unmarshal(b, &m.settings) != nil {
			keepBroken(filepath.Join(m.dataDir, "settings.json"), b)
		}
	}
	if b, err := os.ReadFile(filepath.Join(m.dataDir, "downloads.json")); err == nil {
		var list []*Download
		if err := json.Unmarshal(b, &list); err != nil {
			// unreadable (e.g. power cut while writing): keep a copy before the next save
			// replaces it with an empty list, so nothing is lost for good
			keepBroken(filepath.Join(m.dataDir, "downloads.json"), b)
		} else {
			for _, d := range list {
				switch d.Status {
				case StDownloading, StStarting, StProcessing:
					d.Status = StQueued // resume what was running when the app closed
				}
				d.Speed, d.ETA, d.RetryAt = 0, 0, 0
				if !d.WatchOnly {
					// nobody is watching right after a start
					if d.PlayStarted && d.Status == StQueued {
						d.Status = StPaused
					}
					d.Stream, d.PlayStarted = false, false
				}
				m.downloads[d.ID] = d
			}
		}
	}
	m.cleanWatchLeftoversLocked()
}

func (m *Manager) markDirty() { m.dirty = true }

func (m *Manager) saver() {
	t := time.NewTicker(2 * time.Second)
	n := 0
	for range t.C {
		n++
		m.mu.Lock()
		if m.progDirty && n%5 == 0 {
			m.dirty = true
		}
		m.mu.Unlock()
		m.Save(false)
	}
}

func (m *Manager) Save(force bool) {
	// The periodic saver and Save(true) (quit, shutdown after downloads) may run together.
	// Holding saveMu from the snapshot to the rename keeps them from writing the same .tmp
	// file at once and from putting an older list over a newer one.
	m.saveMu.Lock()
	defer m.saveMu.Unlock()
	m.mu.Lock()
	if !m.dirty && !force {
		m.mu.Unlock()
		return
	}
	m.dirty, m.progDirty = false, false
	list := m.listLocked()
	sb, _ := json.MarshalIndent(m.settings, "", "  ")
	db, _ := json.Marshal(list)
	m.mu.Unlock()
	e1 := writeAtomic(filepath.Join(m.dataDir, "settings.json"), sb)
	e2 := writeAtomic(filepath.Join(m.dataDir, "downloads.json"), db)
	if e1 != nil || e2 != nil {
		// e.g. the disk was full or an antivirus held the file: try again on the next tick
		m.mu.Lock()
		m.dirty = true
		m.mu.Unlock()
	}
}

// keepBroken saves an unreadable data file as <name>.broken-<time>.bak next to it.
func keepBroken(p string, b []byte) {
	if len(b) == 0 {
		return
	}
	bak := fmt.Sprintf("%s.broken-%s.bak", p, time.Now().Format("20060102-150405"))
	_ = os.WriteFile(bak, b, 0o644)
}

func writeAtomic(p string, b []byte) error {
	tmp := p + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	// flush to disk before the rename: after a power cut (or "shut down when done")
	// the file is either the old or the new one, never empty
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, p)
}

func (m *Manager) listLocked() []*Download {
	list := make([]*Download, 0, len(m.downloads))
	for _, d := range m.downloads {
		list = append(list, snapshot(d))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].AddedAt > list[j].AddedAt })
	return list
}

// ---------- public API ----------

func (m *Manager) Settings() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings
}

func (m *Manager) UpdateSettings(s Settings) Settings {
	m.mu.Lock()
	old := m.settings
	s.Connections = clampInt(s.Connections, 1, 16)
	s.MaxConcurrent = clampInt(s.MaxConcurrent, 1, 10)
	if s.SpeedLimitKB < 0 {
		s.SpeedLimitKB = 0
	}
	if s.Theme != "light" {
		s.Theme = "dark"
	}
	if !validQuality(s.DefaultQuality) {
		s.DefaultQuality = old.DefaultQuality
		if !validQuality(s.DefaultQuality) {
			s.DefaultQuality = "1080"
		}
	}
	if s.DefaultMode != "audio" {
		s.DefaultMode = "video"
	}
	if strings.TrimSpace(s.DownloadDir) == "" {
		s.DownloadDir = old.DownloadDir
	}
	if s.ProxyMode != "none" && s.ProxyMode != "manual" {
		s.ProxyMode = "system"
	}
	if s.ProxyURL = strings.TrimSpace(s.ProxyURL); s.ProxyMode == "manual" {
		if _, err := ParseProxy(s.ProxyURL); err != nil {
			s.ProxyMode, s.ProxyURL = old.ProxyMode, old.ProxyURL
		}
	}
	if s.Language != "en" && s.Language != "tr" {
		s.Language = "auto"
	}
	applyProxy(s)
	// fields the program keeps itself; an older copy from the interface must not reset them
	s.LastUpdateCheck = old.LastUpdateCheck
	s.TrayHintShown = old.TrayHintShown || s.TrayHintShown
	if s.CaptureMinKB < 0 {
		s.CaptureMinKB = 0
	}
	if !validPalette(s.Palette) {
		s.Palette = "blue"
	}
	if !isHexColor(s.AccentColor) {
		s.AccentColor = old.AccentColor
		if !isHexColor(s.AccentColor) {
			s.AccentColor = "#3b82f6"
		}
	}
	s.SubLangs = cleanLangs(s.SubLangs)
	s.SchedStart = normClock(s.SchedStart, "02:00")
	s.SchedStop = normClock(s.SchedStop, "08:00")
	var days []int
	seenDay := map[int]bool{}
	for _, d := range s.SchedDays {
		if d >= 0 && d <= 6 && !seenDay[d] {
			seenDay[d] = true
			days = append(days, d)
		}
	}
	sort.Ints(days)
	if len(days) == 7 {
		days = nil
	}
	s.SchedDays = days
	m.settings = s
	m.markDirty()
	m.enforceScheduleLocked() // a window moved or the scheduler was switched on: apply it now
	m.mu.Unlock()
	if old.SpeedLimitKB != s.SpeedLimitKB {
		// running downloads that follow the general limit get the new one now
		m.mu.Lock()
		for id, j := range m.jobs {
			if d := m.downloads[id]; d != nil && d.LimitKB == 0 {
				m.applyLimitLocked(d, j)
			}
		}
		m.mu.Unlock()
	}
	if old.TorrentHandler != s.TorrentHandler && m.platform != nil {
		go m.platform.SetTorrentHandler(s.TorrentHandler)
	}
	if old.StartWithWindows != s.StartWithWindows && m.platform != nil {
		_ = m.platform.SetAutostart(s.StartWithWindows)
	}
	m.Broker.Publish("settings", s)
	if m.OnSettings != nil {
		m.OnSettings(s)
	}
	m.schedule()
	return s
}

// UpdateCheckDue reports whether a daily yt-dlp update check should run, and records it.
func (m *Manager) UpdateCheckDue() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.settings.AutoUpdateYtdlp || time.Since(time.UnixMilli(m.settings.LastUpdateCheck)) < 20*time.Hour {
		return false
	}
	m.settings.LastUpdateCheck = nowMs()
	m.markDirty()
	return true
}

// UpdateCheckFailed makes the check due again in about an hour (no internet connection…).
func (m *Manager) UpdateCheckFailed() {
	m.mu.Lock()
	m.settings.LastUpdateCheck = time.Now().Add(-19 * time.Hour).UnixMilli()
	m.markDirty()
	m.mu.Unlock()
}

// Stats returns the number of running downloads and their total speed.
func (m *Manager) Stats() (active int, speed float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.jobs {
		active++
		if d := m.downloads[id]; d != nil {
			speed += d.Speed
		}
	}
	return
}

func (m *Manager) SetTrayHintShown() {
	m.mu.Lock()
	m.settings.TrayHintShown = true
	m.markDirty()
	m.mu.Unlock()
}

func (m *Manager) List() []*Download {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listLocked()
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// validQuality: "best" or a height like "1080" (it ends up in yt-dlp's -S and in the interface).
func validQuality(q string) bool {
	if q == "best" {
		return true
	}
	n, err := strconv.Atoi(q)
	return err == nil && n >= 100 && n <= 8640 && strconv.Itoa(n) == q
}

func categoryFor(kind, mode, name string) string {
	if kind == "media" {
		if mode == "audio" {
			return "audio"
		}
		return "video"
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mp4", ".mkv", ".webm", ".avi", ".mov", ".flv", ".m4v", ".ts":
		return "video"
	case ".mp3", ".m4a", ".wav", ".flac", ".ogg", ".opus", ".aac":
		return "audio"
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".xz", ".bz2":
		return "archive"
	case ".exe", ".msi", ".apk":
		return "program"
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".epub", ".csv":
		return "document"
	}
	return "other"
}

var subfolders = map[string]string{"video": "Video", "audio": "Music", "archive": "Archives", "program": "Programs", "document": "Documents", "other": "Other"}

// ErrDuplicate means the same link is already waiting or downloading.
var ErrDuplicate = errors.New("This download is already in the list (unfinished). You can resume it from there.")

// SegmentedDefault is the default of the "multi-connection download" switch for a link:
// off for YouTube (it slows parallel connections down), otherwise the global setting.
func SegmentedDefault(s Settings, u string) bool {
	return s.UseAria2 && !isYouTube(u)
}

// FindUnfinished returns an unfinished download of the same URL.
// For videos the mode and quality must match too (MP3 and 1080p of one video may coexist).
func (m *Manager) FindUnfinished(u, mode, quality string) *Download {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.findUnfinishedLocked(u, mode, quality)
}

func (m *Manager) findUnfinishedLocked(u, mode, quality string) *Download {
	for _, d := range m.downloads {
		if d.URL != u || d.Status == StCompleted || d.Status == StError {
			continue
		}
		if d.Kind == "media" && mode != "" && (d.Mode != mode || (mode == "video" && quality != "" && d.Quality != quality)) {
			continue
		}
		return snapshot(d)
	}
	return nil
}

func (m *Manager) Add(r AddRequest) (*Download, error) {
	if r.Kind == "torrent" {
		return m.addTorrent(r)
	}
	pu, err := url.Parse(strings.TrimSpace(r.URL))
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https" && !(pu.Scheme == "ftp" && r.Kind == "file")) || pu.Host == "" {
		return nil, errors.New("invalid link")
	}
	s := m.Settings()
	mode, q := r.Mode, r.Quality
	if r.Kind == "file" {
		mode, q = "", ""
	} else {
		if mode != "audio" {
			mode = "video"
		}
		if !validQuality(q) {
			q = s.DefaultQuality
		}
	}
	if dup := m.FindUnfinished(pu.String(), mode, q); dup != nil && !r.Playlist {
		return dup, ErrDuplicate
	}
	if !isHTTPURL(r.OrigURL) || r.Kind != "file" {
		r.OrigURL = ""
	}
	d := &Download{
		ID: newID(), URL: pu.String(), OrigURL: r.OrigURL, MediaURL: r.MediaURL, Referer: r.Referer,
		Kind: r.Kind, Mode: r.Mode, Quality: q, Playlist: r.Playlist,
		Title: r.Title, Thumbnail: r.Thumbnail, Site: r.Site, Duration: r.Duration,
		Dir: strings.TrimSpace(r.Dir), FileName: strings.TrimSpace(r.FileName),
		Status: StQueued, AddedAt: nowMs(), Total: r.Total, CookieID: r.CookieID,
		UserAgent: r.UserAgent, Subs: r.Subs && r.Kind != "file" && r.Mode != "audio",
		Scheduled: r.Scheduled && s.SchedEnabled,
	}
	if r.Segmented != nil {
		d.Single = !*r.Segmented
	} else {
		d.Single = !SegmentedDefault(s, pu.String())
	}
	if d.Kind != "file" {
		d.Kind = "media"
	}
	if d.Mode != "audio" {
		d.Mode = "video"
	}
	if d.Quality == "" {
		d.Quality = s.DefaultQuality
	}
	if d.Title == "" {
		d.Title = firstNonEmpty(d.FileName, pu.Hostname()+pu.Path)
	}
	if d.Site == "" {
		d.Site = pu.Hostname()
	}
	d.Category = categoryFor(d.Kind, d.Mode, firstNonEmpty(d.FileName, pu.Path))
	if d.Dir == "" {
		d.Dir = s.DownloadDir
		if s.SubfolderByType {
			d.Dir = filepath.Join(d.Dir, subfolders[d.Category])
		}
	}
	if err := os.MkdirAll(d.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("could not create the folder: %v", err)
	}
	if r.Paused {
		d.Status = StPaused
	}
	m.mu.Lock()
	// checked again under the lock: two requests for the same link arriving together
	// (double click, extension + clipboard) must not both get in
	if dup := m.findUnfinishedLocked(pu.String(), mode, q); dup != nil && !r.Playlist {
		m.mu.Unlock()
		return dup, ErrDuplicate
	}
	if d.Kind == "file" {
		taken := map[string]bool{}
		for _, o := range m.downloads {
			if o.FilePath != "" {
				taken[strings.ToLower(o.FilePath)] = true
			}
		}
		d.FileName = uniqueName(d.Dir, SanitizeFileName(firstNonEmpty(d.FileName, "download")), taken)
		d.FilePath = filepath.Join(d.Dir, d.FileName)
		d.Title = d.FileName
	}
	m.downloads[d.ID] = d
	m.markDirty()
	c := snapshot(d)
	m.Broker.Publish("update", c)
	m.mu.Unlock()
	m.schedule()
	return c, nil
}

func (m *Manager) addTorrent(r AddRequest) (*Download, error) {
	s := m.Settings()
	d, err := m.prepareTorrent(r, s)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if r.Watch == "" {
		for _, o := range m.downloads {
			if o.InfoHash == d.InfoHash && !o.WatchOnly && o.Status != StCompleted && sameInts(o.TorFiles, d.TorFiles) {
				c := snapshot(o)
				m.mu.Unlock()
				return c, ErrDuplicate
			}
		}
	}
	m.downloads[d.ID] = d
	m.markDirty()
	c := snapshot(d)
	m.Broker.Publish("update", c)
	m.mu.Unlock()
	m.schedule()
	return c, nil
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// uniqueName avoids overwriting an existing file or one another download will write.
func uniqueName(dir, name string, taken map[string]bool) string {
	free := func(n string) bool {
		p := filepath.Join(dir, n)
		return !fileExists(p) && !taken[strings.ToLower(p)]
	}
	if free(name) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		n := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if free(n) {
			return n
		}
	}
	return name
}

// AllowBrowserOnce lets the next browser download of u through without capturing it.
func (m *Manager) AllowBrowserOnce(u string) {
	m.mu.Lock()
	m.bypass[u] = time.Now()
	m.mu.Unlock()
}

// TakeBypass reports (and forgets) whether u should be left to the browser.
func (m *Manager) TakeBypass(u string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, t := range m.bypass {
		if time.Since(t) > 2*time.Minute {
			delete(m.bypass, k)
		}
	}
	if _, ok := m.bypass[u]; ok {
		delete(m.bypass, u)
		return true
	}
	return false
}

// Action applies a user command to one or more downloads.
func (m *Manager) Action(ids []string, action string) error {
	for _, id := range ids {
		m.mu.Lock()
		d := m.downloads[id]
		j := m.jobs[id]
		if d == nil {
			m.mu.Unlock()
			continue
		}
		switch action {
		case "pause":
			if j != nil {
				j.stopReason = "pause"
				d.Phase = "Pausing…"
				go j.kill()
			} else if d.Status == StQueued {
				d.Status = StPaused
				stopWaiting(d)
			}
		case "resume":
			stopWaiting(d) // "Try now" while it waits for the connection
			if j == nil && d.Status == StError && d.Kind == "file" && d.Downloaded == 0 {
				d.NoNative, d.NoAria = false, false // nothing to continue: begin with the best way again
			}
			if j == nil && (d.Status == StPaused || d.Status == StError) {
				d.Status, d.Error = StQueued, ""
			}
		case "retry":
			if j == nil {
				d.Status, d.Error, d.Progress, d.Downloaded = StQueued, "", 0, 0
				d.NoAria, d.NoSubs, d.NoNative = false, false, false
				d.changes, d.retries = 0, 0
				stopWaiting(d)
				if d.Kind == "file" {
					httpdl.Discard(d.FilePath) // really from the start
				}
				resetStats(d)
			}
		case "schedule": // wait for the scheduler's time window
			d.Scheduled = true
			if j != nil {
				m.enforceScheduleLocked() // stops it only if the scheduler is on and its window closed
			} else if d.Status == StPaused || d.Status == StError {
				d.Status, d.Error = StQueued, ""
			}
		case "now": // leave the scheduler and start as soon as possible
			d.Scheduled = false
			stopWaiting(d)
			if j == nil && (d.Status == StPaused || d.Status == StError || d.Status == StQueued) {
				d.Status, d.Error = StQueued, ""
			}
		case "delete", "deleteFile":
			delete(m.downloads, id)
			if j != nil {
				j.stopReason = "delete"
				j.deleteFile = action == "deleteFile"
				j.removed = d
				go j.kill()
			} else {
				m.cleanupLocked(d, action == "deleteFile")
			}
			m.markDirty()
			m.mu.Unlock()
			m.Broker.Publish("remove", []string{id})
			continue
		case "open":
			p := d.FilePath
			m.mu.Unlock()
			if p == "" || !fileExists(p) {
				return errors.New("File not found; it may have been moved or deleted.")
			}
			if m.platform != nil {
				if err := m.platform.OpenPath(p); err != nil {
					return err
				}
			}
			continue
		case "browser":
			u := d.URL
			m.mu.Unlock()
			m.AllowBrowserOnce(u)
			if m.platform != nil {
				if err := m.platform.OpenPath(u); err != nil {
					return err
				}
			}
			continue
		case "folder":
			p := firstNonEmpty(d.FilePath, d.Dir)
			if d.Playlist || !fileExists(p) {
				p = d.Dir
			}
			m.mu.Unlock()
			if m.platform != nil {
				return m.platform.RevealPath(p)
			}
			continue
		}
		m.markDirty()
		m.publishLocked(d)
		m.mu.Unlock()
	}
	m.schedule()
	return nil
}

// stopWaiting ends the pause after a lost connection.
func stopWaiting(d *Download) {
	if d.RetryAt != 0 {
		d.RetryAt, d.Phase = 0, ""
	}
}

func (m *Manager) PauseAll() {
	m.mu.Lock()
	var ids []string
	for id, d := range m.downloads {
		if d.Status == StQueued || m.jobs[id] != nil {
			ids = append(ids, id)
		}
	}
	m.mu.Unlock()
	_ = m.Action(ids, "pause")
}

func (m *Manager) ResumeAll() {
	m.mu.Lock()
	var ids []string
	for id, d := range m.downloads {
		if d.Status == StPaused {
			ids = append(ids, id)
		}
	}
	m.mu.Unlock()
	_ = m.Action(ids, "resume")
}

func (m *Manager) ClearCompleted() {
	m.mu.Lock()
	var ids []string
	var gone []*Download
	for id, d := range m.downloads {
		if d.Status == StCompleted && m.jobs[id] == nil && !d.WatchOnly { // "Just watch" goes when the player closes
			ids = append(ids, id)
			delete(m.downloads, id)
			gone = append(gone, d)
		}
	}
	for _, d := range gone {
		m.cleanupLocked(d, false) // leftovers like cookie files, torrent state and .torrent (not the downloaded files)
	}
	m.markDirty()
	m.mu.Unlock()
	if len(ids) > 0 {
		m.Broker.Publish("remove", ids)
	}
}

func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.jobs)
}

// StopAll kills every running process (used on exit). Downloads resume on next start.
func (m *Manager) StopAll() {
	m.mu.Lock()
	var jobs []*job
	for _, j := range m.jobs {
		j.stopReason = "exit"
		jobs = append(jobs, j)
	}
	m.mu.Unlock()
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j *job) { defer wg.Done(); j.kill() }(j)
	}
	wg.Wait()
	m.Save(true)
}

func (m *Manager) cleanupLocked(d *Download, deleteFiles bool) {
	if d.Kind == "torrent" {
		m.cleanupTorrentLocked(d, deleteFiles)
		return
	}
	if d.CookieID != "" {
		os.Remove(m.cookiePath(d.CookieID))
	}
	if !deleteFiles {
		return
	}
	for _, t := range d.TempFiles {
		for _, suf := range []string{"", ".part", ".ytdl", ".aria2", ".part.aria2", ".part-Frag1"} {
			os.Remove(t + suf)
		}
	}
	if d.FilePath != "" && !d.Playlist {
		httpdl.Discard(d.FilePath)
		os.Remove(d.FilePath)
		os.Remove(d.FilePath + ".aria2")
		os.Remove(d.FilePath + ".part")
	}
}

// ---------- component updates ----------

// ReplaceComponent re-installs a component (e.g. updates yt-dlp). Running downloads keep the
// copy they started with (the old file is only renamed), so nothing waits for them; new
// downloads wait only while the files are swapped (see swapTools).
func (m *Manager) ReplaceComponent(id string) error {
	return m.comps.Install(id)
}

// swapTools runs place while no new download may start.
func (m *Manager) swapTools(place func() error) error {
	m.mu.Lock()
	m.hold++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.hold--
		m.mu.Unlock()
		m.schedule()
	}()
	return place()
}

func logMentionsSubs(log []string) bool {
	for i := len(log) - 1; i >= 0 && i >= len(log)-6; i-- {
		l := strings.ToLower(log[i])
		if strings.Contains(l, "subtitle") && (strings.Contains(l, "error") || strings.Contains(l, "unable")) {
			return true
		}
	}
	return false
}

// ---------- cookies from the extension ----------

func (m *Manager) cookieDir() string { return filepath.Join(m.dataDir, "cerez") }
func (m *Manager) cookiePath(id string) string {
	return filepath.Join(m.cookieDir(), SanitizeFileName(id)+".txt")
}

func (m *Manager) StoreCookies(cookies []ExtCookie) string {
	if len(cookies) == 0 {
		return ""
	}
	id := newID()
	if err := writeNetscapeCookies(m.cookiePath(id), cookies); err != nil {
		return ""
	}
	go m.cleanStaleCookies()
	return id
}

// cleanStaleCookies removes cookie files older than a day that no download in the list
// uses any more (e.g. a "New download" window that was closed without downloading).
// A paused or scheduled download keeps its cookies however old they are.
func (m *Manager) cleanStaleCookies() {
	m.mu.Lock()
	used := map[string]bool{}
	for _, d := range m.downloads {
		if d.CookieID != "" {
			used[strings.ToLower(filepath.Base(m.cookiePath(d.CookieID)))] = true
		}
	}
	m.mu.Unlock()
	entries, _ := os.ReadDir(m.cookieDir())
	for _, e := range entries {
		if used[strings.ToLower(e.Name())] {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(m.cookieDir(), e.Name()))
		}
	}
}

// ---------- browsers seen ----------

func (m *Manager) SeenBrowser(id string) {
	if id == "" {
		return
	}
	m.mu.Lock()
	prev := m.browsers[id]
	now := nowMs()
	m.browsers[id] = now
	m.mu.Unlock()
	if prev == 0 || now-prev > 30_000 { // first contact, or back after a while (e.g. extension reinstalled)
		m.Broker.Publish("browserSeen", map[string]interface{}{"id": id, "at": now})
	}
}

func (m *Manager) BrowserLastSeen() map[string]int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]int64{}
	for k, v := range m.browsers {
		out[k] = v
	}
	return out
}

// ---------- scheduling & running ----------

func (m *Manager) schedule() {
	m.mu.Lock()
	defer m.mu.Unlock()
	max := clampInt(m.settings.MaxConcurrent, 1, 10)
	// with the scheduler switched off, scheduled downloads simply run
	open := !m.settings.SchedEnabled || m.schedOpenLocked()
	var queued []*Download
	now := nowMs()
	for _, d := range m.downloads {
		if d.Status == StQueued && m.jobs[d.ID] == nil && d.RetryAt <= now && (!d.Scheduled || open) {
			if d.Stream {
				// something the user is watching right now never waits in the queue
				m.startLocked(d)
				continue
			}
			queued = append(queued, d)
		}
	}
	sort.Slice(queued, func(i, j int) bool { return queued[i].AddedAt < queued[j].AddedAt })
	for _, d := range queued {
		if len(m.jobs) >= max {
			break
		}
		if m.hold > 0 && d.Kind != "torrent" {
			continue // a tool is being replaced; torrents don't use those tools
		}
		m.startLocked(d)
	}
}

func (m *Manager) startLocked(d *Download) {
	if d.Kind == "torrent" {
		m.startTorrentLocked(d)
		return
	}
	t := m.comps.Tools()
	s := m.settings
	proxy, _ := childProxy(d.URL)
	// aria2 cannot use SOCKS proxies, and going around the user's proxy would be worse than slow
	hasAria := fileExists(t.Aria2()) && !isSocks(proxy)
	var cmd *exec.Cmd
	j := &job{}
	cookieFile := ""
	if d.CookieID != "" {
		if p := m.cookiePath(d.CookieID); fileExists(p) && !isYouTube(d.URL) {
			cookieFile = p
		}
	}
	if d.Kind == "file" && !d.NoNative && isHTTPURL(d.URL) {
		m.startNativeLocked(d, cookieFile)
		return
	}
	if d.Kind == "file" && strings.HasPrefix(strings.ToLower(d.URL), "ftp:") && !hasAria {
		d.Status, d.Error = StError, "aria2 is needed for FTP downloads. Install it in Preferences > Components."
		if isSocks(proxy) {
			d.Error = "FTP downloads do not work through a SOCKS proxy."
		}
		m.publishLocked(d)
		return
	}
	if d.Kind == "file" && hasAria && !d.NoAria {
		fs := s
		if d.Single {
			fs.Connections = 1
		}
		cmd = exec.Command(t.Aria2(), aria2DirectArgs(d, fs, d.FileName, cookieFile)...)
		j.useAria = true
		j.conns = clampInt(fs.Connections, 1, 16)
	} else {
		if !fileExists(t.YtDlp()) {
			d.Status, d.Error = StError, "yt-dlp is not installed. Install it in Preferences > Components."
			m.publishLocked(d)
			return
		}
		// segmented download goes through aria2 unless the user switched it off for this download
		j.useAria = hasAria && !d.NoAria && !d.Single && d.Kind == "media"
		if j.useAria {
			j.conns = clampInt(s.Connections, 1, 16)
		}
		dd := *d
		if d.Kind == "file" {
			// plain file without aria2: let yt-dlp fetch it under the same name
			dd.Kind, dd.Mode = "media", "video"
			dd.FileName = strings.TrimSuffix(d.FileName, filepath.Ext(d.FileName))
		}
		cmd = exec.Command(t.YtDlp(), ytdlpArgs(&dd, s, t, j.useAria, cookieFile)...)
	}
	cmd.Env = m.childEnv()
	cmd.Dir = d.Dir
	HideConsole(cmd)
	pr, pw, err := os.Pipe()
	if err != nil {
		d.Status, d.Error = StError, err.Error()
		m.publishLocked(d)
		return
	}
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		pw.Close()
		pr.Close()
		d.Status, d.Error = StError, "Could not start: "+err.Error()
		m.publishLocked(d)
		return
	}
	pw.Close()
	j.cmd = cmd
	j.fresh = d.Kind == "media" && !d.Playlist && d.Sessions == 0
	m.jobs[d.ID] = j
	m.cancelPowerLocked() // something runs again: no shutdown now
	beginStats(d, j, true)
	d.Status, d.Error, d.Phase, d.Speed, d.ETA = StStarting, "", "Connecting…", 0, 0
	d.Connections = j.conns
	m.markDirty()
	m.publishLocked(d)
	go m.readOutput(d.ID, j, pr)
}

// snapshot copies a download including its slices so it can be serialised safely.
func snapshot(d *Download) *Download {
	c := *d
	c.Log = append([]string(nil), d.Log...)
	c.TempFiles = append([]string(nil), d.TempFiles...)
	return &c
}

// publishLocked sends an update while m.mu is held, so updates keep their order.
func (m *Manager) publishLocked(d *Download) {
	m.Broker.Publish("update", snapshot(d))
}

func (m *Manager) readOutput(id string, j *job, r io.ReadCloser) {
	defer r.Close()
	p := &progressParser{fresh: j.fresh}
	buf := make([]byte, 32*1024)
	var pending []byte
	flushLine := func(line string) {
		m.mu.Lock()
		d := m.downloads[id]
		if d == nil {
			m.mu.Unlock()
			return
		}
		changed, logLine := p.handleLine(d, line)
		tickStats(d, j)
		if logLine != "" {
			d.Log = append(d.Log, logLine)
			if len(d.Log) > 40 {
				d.Log = d.Log[len(d.Log)-40:]
			}
		}
		if changed && (time.Since(j.lastEmit) > 250*time.Millisecond || d.Status != StDownloading || d.Phase != j.lastPhase) {
			j.lastEmit = time.Now()
			if d.Status != j.lastStatus || d.Phase != j.lastPhase || d.FilePath != j.lastPath {
				m.markDirty() // a step changed: worth saving soon
			} else {
				m.progDirty = true // just numbers: the 10-second save is enough
			}
			j.lastStatus, j.lastPhase, j.lastPath = d.Status, d.Phase, d.FilePath
			m.publishLocked(d)
		}
		m.mu.Unlock()
	}
	for {
		n, err := r.Read(buf)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			for {
				i := indexAny(pending, '\n', '\r')
				if i < 0 {
					break
				}
				line := string(pending[:i])
				pending = pending[i+1:]
				flushLine(line)
			}
		}
		if err != nil {
			break
		}
	}
	if len(pending) > 0 {
		flushLine(string(pending))
	}
	werr := j.cmd.Wait()
	j.collide = p.collided
	m.finish(id, j, werr)
}

func indexAny(b []byte, a, c byte) int {
	for i, x := range b {
		if x == a || x == c {
			return i
		}
	}
	return -1
}

func (m *Manager) finish(id string, j *job, werr error) {
	m.mu.Lock()
	delete(m.jobs, id)
	d := m.downloads[id]
	notify := false
	var title, statTxt, statLoc string
	if d != nil {
		tickStats(d, j)
	}
	switch {
	case j.stopReason == "delete":
		// the download was already removed from the list; clean up its files.
		if j.removed != nil {
			m.cleanupLocked(j.removed, j.deleteFile)
		}
		d = nil
	case d == nil:
	case j.stopReason == "pause":
		d.Status, d.Speed, d.ETA, d.Phase = StPaused, 0, 0, ""
	case j.stopReason == "exit":
		d.Status, d.Speed, d.ETA = StQueued, 0, 0
	case j.stopReason == "sched" || j.stopReason == "restart":
		d.Status, d.Speed, d.ETA, d.Phase = StQueued, 0, 0, ""
	case werr == nil && j.collide != "":
		// another video with the same name is already there: download this one as "name (1)"
		name := freeMediaName(j.collide)
		d.FileName, d.FilePath, d.TempFiles = name, "", nil
		d.Status, d.Speed, d.ETA, d.Phase, d.Progress, d.Downloaded, d.Total = StQueued, 0, 0, "", 0, 0, 0
		resetStats(d)
		d.Log = append(d.Log, "A file with this name already exists; downloading as \""+name+"\".")
	case werr == nil:
		d.Status, d.Speed, d.ETA = StCompleted, 0, 0
		d.Progress, d.Phase, d.Error = 100, "", ""
		if d.Total > 0 {
			d.Downloaded = d.Total
		}
		if d.FilePath != "" {
			if st, err := os.Stat(d.FilePath); err == nil && !st.IsDir() {
				d.Total, d.Downloaded = st.Size(), st.Size()
			}
		}
		d.CompletedAt = nowMs()
		d.retries, d.lastDone = 0, 0
		markFiles(d)
		finishStats(d)
		statTxt = statSummary(d, "en") // the interface translates it
		statLoc = statSummary(d, Lang(m.settings))
		d.Log = nil // not needed any more; keeps downloads.json small
		if !d.Playlist {
			d.TempFiles = nil // a playlist keeps them for "Delete with file"
		}
		if d.CookieID != "" {
			os.Remove(m.cookiePath(d.CookieID))
		}
		notify = m.settings.Notify && !d.WatchOnly
		title = d.Title
	case d.Subs && !d.NoSubs && logMentionsSubs(d.Log):
		// subtitles could not be fetched (YouTube often rate-limits them): get the video without them
		d.NoSubs = true
		d.Status, d.Error = StQueued, ""
		d.Log = append(d.Log, "Subtitles could not be downloaded; downloading the video without them…")
	case j.nat != nil && j.permanent && d.OrigURL != "" && d.OrigURL != d.URL && !httpdl.IsDiskError(werr):
		// the final address behind a redirect often works only for a while: the original link
		// leads to a fresh one. The engine checks that it is the same file.
		d.URL, d.OrigURL = d.OrigURL, ""
		d.Status, d.Error = StQueued, ""
		d.Log = append(d.Log, "The link has expired; trying the original link…")
	case j.nat != nil && m.retryNativeLocked(d, j, werr):
	case j.nat != nil && !j.permanent && !j.nat.Stats().Resumable && !d.NoNative && (hasAriaTool(m) || fileExists(m.comps.Tools().YtDlp())):
		// the PDM engine could not finish it: try aria2 / yt-dlp once
		d.NoNative = true
		d.Status, d.Error = StQueued, ""
		httpdl.Discard(d.FilePath)
		d.Log = append(d.Log, "Trying again with aria2…")
	case j.useAria && !d.NoAria && !strings.Contains(d.Error, "404") && !strings.Contains(d.Error, "not found"):
		// aria2 failed: retry once with yt-dlp's own downloader
		d.NoAria = true
		d.Status, d.Error = StQueued, ""
		d.Log = append(d.Log, "aria2 failed; trying again with the standard downloader…")
	default:
		d.Status, d.Speed, d.ETA, d.Phase = StError, 0, 0, ""
		if d.Error == "" {
			d.Error = "The download failed."
			if len(d.Log) > 0 {
				d.Error = FriendlyError(d.Log[len(d.Log)-1])
			}
		}
	}
	if d != nil && j.stopReason == "restart" && d.Status == StQueued && m.hold == 0 {
		// restarted for a new speed limit: it keeps its place instead of going to the back of the queue
		m.startLocked(d)
	}
	if d != nil {
		m.markDirty()
		m.publishLocked(d)
	}
	if d != nil && !d.WatchOnly && (d.Status == StCompleted || d.Status == StError) {
		m.notePowerLocked() // also when the last one failed: the computer should not stay on all night
	} else {
		m.checkPowerLocked()
	}
	m.mu.Unlock()
	if notify && m.platform != nil {
		msg := title
		if statLoc != "" {
			msg += "\n" + statLoc
		}
		m.platform.Notify(m.tr("Download complete"), msg)
	}
	if notify {
		msg := "Completed: " + title
		if statTxt != "" {
			msg += " · " + statTxt
		}
		m.Broker.Publish("toast", map[string]string{"kind": "success", "msg": msg})
	}
	m.schedule()
}

// markFiles tells Windows that the files of a finished download come from the internet.
func markFiles(d *Download) {
	if MarkFromInternet == nil || d.WatchOnly || d.Kind == "media" {
		return // videos and MP3 made by yt-dlp / FFmpeg cannot run anything
	}
	paths := []string{d.FilePath} // for a torrent with several files: its folder
	host := d.URL
	if d.Kind == "torrent" {
		host = ""
		for _, f := range d.Files {
			paths = append(paths, filepath.Join(d.FilePath, filepath.FromSlash(f.Path)))
		}
	}
	go func(ref string) {
		for _, p := range paths {
			if fileExists(p) {
				_ = MarkFromInternet(p, host, ref)
			}
		}
	}(d.Referer)
}

func hasAriaTool(m *Manager) bool { return fileExists(m.comps.Tools().Aria2()) }

// Relink gives a file download a new address (the old one expired, or a faster mirror) and
// keeps what is already downloaded. The PDM engine checks that the new address serves a file
// of the same size; if not, it starts again from the beginning and says so in the log.
func (m *Manager) Relink(id, raw string) error {
	pu, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https" && pu.Scheme != "ftp") || pu.Host == "" {
		return errors.New("Enter a valid link (http, https or ftp).")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	d := m.downloads[id]
	if d == nil {
		return errors.New("Download not found.")
	}
	if d.Kind != "file" {
		return errors.New("Only file downloads can get a new link. For videos, add the page again.")
	}
	if d.Status == StCompleted {
		return errors.New("This download is already complete.")
	}
	if m.jobs[id] != nil {
		return errors.New("Pause the download first.")
	}
	if strings.HasPrefix(d.URL, "ftp:") != (pu.Scheme == "ftp") {
		// a different downloader takes over: the progress of the other one cannot be used
		d.Downloaded, d.Progress = 0, 0
	}
	d.URL, d.OrigURL = pu.String(), ""
	d.NoNative, d.NoAria, d.Error = false, false, ""
	if d.Status == StError {
		d.Status = StPaused
	}
	d.Log = append(d.Log, "New link: "+d.URL)
	m.markDirty()
	m.publishLocked(d)
	return nil
}
