package core

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"pdm/internal/torrent"
)

// TorFile is one file of a torrent as shown in the interface.
type TorFile struct {
	Index int    `json:"index"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	Video bool   `json:"video,omitempty"`
	Sub   bool   `json:"sub,omitempty"` // subtitle file
}

var videoExts = map[string]bool{".mp4": true, ".mkv": true, ".webm": true, ".avi": true, ".mov": true, ".m4v": true,
	".ts": true, ".m2ts": true, ".wmv": true, ".flv": true, ".mpg": true, ".mpeg": true, ".ogv": true}
var subExtsTor = map[string]bool{".srt": true, ".vtt": true}

func isVideoName(p string) bool { return videoExts[strings.ToLower(path.Ext(p))] }

// IsTorrentLink tells whether s is a magnet link or a link to a .torrent file.
func IsTorrentLink(s string) bool {
	s = strings.TrimSpace(s)
	if torrent.IsMagnet(s) {
		return true
	}
	if pu, err := url.Parse(s); err == nil && (pu.Scheme == "http" || pu.Scheme == "https") {
		return strings.EqualFold(path.Ext(pu.Path), ".torrent")
	}
	return false
}

func (m *Manager) torrentClient() *torrent.Client {
	m.tcOnce.Do(func() { m.tc = torrent.NewClient() })
	return m.tc
}

func (m *Manager) torrentDir() string { return filepath.Join(m.dataDir, "torrents") }

// watchDir holds files of "Just watch": they are deleted when the player closes.
func (m *Manager) watchDir() string { return filepath.Join(m.dataDir, "izle") }

func (m *Manager) storeTorrent(mi *torrent.MetaInfo) error {
	if err := os.MkdirAll(m.torrentDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(m.torrentDir(), mi.HexHash()+".torrent"), mi.TorrentFileBytes(), 0o644)
}

func (m *Manager) loadTorrent(hash string) (*torrent.MetaInfo, error) {
	if _, err := hex.DecodeString(hash); err != nil || len(hash) != 40 {
		return nil, errors.New("invalid torrent")
	}
	b, err := os.ReadFile(filepath.Join(m.torrentDir(), strings.ToLower(hash)+".torrent"))
	if err != nil {
		return nil, errors.New("Torrent information not found; add the link again.")
	}
	return torrent.ParseTorrentFile(b)
}

func torrentAnalysis(mi *torrent.MetaInfo, source string) *Analysis {
	a := &Analysis{Kind: "torrent", URL: source, Title: firstNonEmpty(mi.Name, mi.Info.Name), TorrentID: mi.HexHash(),
		Size: mi.Info.Length, Site: "Torrent", Count: len(mi.Info.Files)}
	for i, f := range mi.Info.Files {
		ext := strings.ToLower(path.Ext(f.Path))
		a.Files = append(a.Files, TorFile{Index: i, Path: f.Path, Size: f.Length, Video: videoExts[ext], Sub: subExtsTor[ext]})
	}
	return a
}

// AnalyzeTorrent reads a magnet link or a .torrent link and returns its file list.
func (m *Manager) AnalyzeTorrent(ctx context.Context, raw, cookieID string) (*Analysis, error) {
	raw = strings.TrimSpace(raw)
	var mi *torrent.MetaInfo
	var err error
	if torrent.IsMagnet(raw) {
		mi, err = torrent.ParseMagnet(raw)
		if err != nil {
			return nil, err
		}
		if old, lerr := m.loadTorrent(mi.HexHash()); lerr == nil {
			old.Trackers = mergeStrings(old.Trackers, mi.Trackers)
			mi = old // already known: no need to ask peers again
		} else {
			got, ferr := m.fetchMagnetInfo(ctx, mi)
			if ferr != nil {
				return nil, ferr
			}
			got.Trackers = mergeStrings(got.Trackers, mi.Trackers)
			mi = got
		}
	} else {
		b, ferr := m.fetchTorrentFile(ctx, raw, cookieID)
		if ferr != nil {
			return nil, ferr
		}
		mi, err = torrent.ParseTorrentFile(b)
		if err != nil {
			return nil, err
		}
	}
	if err := m.storeTorrent(mi); err != nil {
		return nil, err
	}
	return torrentAnalysis(mi, raw), nil
}

// metaCall is one running lookup of a magnet link's torrent information.
type metaCall struct {
	done    chan struct{}
	mi      *torrent.MetaInfo
	err     error
	waiters int
	cancel  context.CancelFunc
}

// magnetInfoTimeout is how long peers are asked for a magnet link's torrent information.
var magnetInfoTimeout = 100 * time.Second

// fetchMagnetInfo asks peers for the torrent information of a magnet link. Requests for
// the same torrent share one lookup: a second lookup next to a running one makes the
// peers see the same client twice, and most of them drop the second connection, so it
// never got the information (the window kept waiting until the time-out while the first
// lookup had long finished). The lookup stops once nobody waits for it any more.
func (m *Manager) fetchMagnetInfo(ctx context.Context, mi *torrent.MetaInfo) (*torrent.MetaInfo, error) {
	m.metaMu.Lock()
	if m.metaCalls == nil {
		m.metaCalls = map[[20]byte]*metaCall{}
	}
	c := m.metaCalls[mi.InfoHash]
	if c == nil {
		cctx, cancel := context.WithTimeout(context.Background(), magnetInfoTimeout)
		c = &metaCall{done: make(chan struct{}), mi: mi, cancel: cancel}
		m.metaCalls[mi.InfoHash] = c
		go func() {
			err := m.torrentClient().FetchInfo(cctx, c.mi)
			if err == nil {
				err = m.storeTorrent(c.mi) // the next request finds it at once
			}
			cancel()
			m.metaMu.Lock()
			c.err = err
			if m.metaCalls[mi.InfoHash] == c {
				delete(m.metaCalls, mi.InfoHash)
			}
			m.metaMu.Unlock()
			close(c.done)
		}()
	}
	c.waiters++
	m.metaMu.Unlock()
	select {
	case <-c.done:
		m.metaMu.Lock()
		c.waiters--
		m.metaMu.Unlock()
		if c.err != nil {
			return nil, c.err
		}
		cp := *c.mi // each caller gets its own copy (the info itself is only read)
		cp.Trackers = append([]string(nil), c.mi.Trackers...)
		return &cp, nil
	case <-ctx.Done():
		m.metaMu.Lock()
		c.waiters--
		if c.waiters == 0 {
			c.cancel() // nobody wants it any more (the window was closed)
			if m.metaCalls[mi.InfoHash] == c {
				delete(m.metaCalls, mi.InfoHash) // someone asking again starts afresh
			}
		}
		m.metaMu.Unlock()
		return nil, ctx.Err()
	}
}

// AnalyzeTorrentBytes handles a .torrent file the user picked or dropped.
func (m *Manager) AnalyzeTorrentBytes(b []byte) (*Analysis, error) {
	mi, err := torrent.ParseTorrentFile(b)
	if err != nil {
		return nil, err
	}
	if err := m.storeTorrent(mi); err != nil {
		return nil, err
	}
	return torrentAnalysis(mi, mi.Magnet()), nil
}

func mergeStrings(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string(nil), a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// fetchTorrentFile downloads a .torrent (with the browser's cookies when the site needs a login).
func (m *Manager) fetchTorrentFile(ctx context.Context, u, cookieID string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	if cookieID != "" {
		if c := cookieHeader(m.cookiePath(cookieID), req.URL.Hostname()); c != "" {
			req.Header.Set("Cookie", c)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("The torrent file could not be downloaded: " + err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("The torrent file could not be downloaded (HTTP %d).", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return nil, err
	}
	return b, nil
}

// cookieHeader builds a Cookie header for host from a Netscape cookie file.
func cookieHeader(file, host string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	var parts []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#HttpOnly_") {
			line = strings.TrimPrefix(line, "#HttpOnly_")
		} else if strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) < 7 {
			continue
		}
		dom := strings.TrimPrefix(strings.ToLower(c[0]), ".")
		if host == dom || strings.HasSuffix(host, "."+dom) {
			parts = append(parts, c[5]+"="+c[6])
		}
	}
	return strings.Join(parts, "; ")
}

// addTorrentLocked fills in a new torrent download. Caller holds no lock.
func (m *Manager) prepareTorrent(r AddRequest, s Settings) (*Download, error) {
	mi, err := m.loadTorrent(r.TorrentID)
	if err != nil {
		return nil, err
	}
	info := mi.Info
	sel := map[int]bool{}
	for _, i := range r.Files {
		if i >= 0 && i < len(info.Files) {
			sel[i] = true
		}
	}
	if r.Watch != "" && r.PlayFile >= 0 && r.PlayFile < len(info.Files) {
		sel[r.PlayFile] = true
	}
	if len(sel) == 0 {
		return nil, errors.New("No files were selected for download.")
	}
	if r.Watch != "" {
		// subtitles next to the video are tiny: take them along for the player
		for i, f := range info.Files {
			if subExtsTor[strings.ToLower(path.Ext(f.Path))] {
				sel[i] = true
			}
		}
	}
	var files []int
	var total, biggest int64
	bigName := ""
	for i := range sel {
		files = append(files, i)
		total += info.Files[i].Length
		if info.Files[i].Length > biggest {
			biggest, bigName = info.Files[i].Length, info.Files[i].Path
		}
	}
	sort.Ints(files)
	d := &Download{
		ID: newID(), URL: mi.Magnet(), Kind: "torrent", Title: firstNonEmpty(strings.TrimSpace(r.Title), mi.Name, info.Name),
		Site: "Torrent", Status: StQueued, AddedAt: nowMs(), Total: total, InfoHash: mi.HexHash(), TorFiles: files,
		WatchOnly: r.Watch == "watch", Stream: r.Watch != "", Scheduled: r.Scheduled && s.SchedEnabled && r.Watch == "",
	}
	if len(info.Files) == 1 {
		d.Title = firstNonEmpty(strings.TrimSpace(r.Title), info.Files[0].Path)
	}
	d.Category = categoryFor("file", "", bigName)
	for _, i := range files {
		f := info.Files[i]
		ext := strings.ToLower(path.Ext(f.Path))
		d.Files = append(d.Files, TorFile{Index: i, Path: f.Path, Size: f.Length, Video: videoExts[ext], Sub: subExtsTor[ext]})
	}
	if d.WatchOnly {
		d.Dir = filepath.Join(m.watchDir(), d.InfoHash)
	} else {
		d.Dir = strings.TrimSpace(r.Dir)
		if d.Dir == "" {
			d.Dir = s.DownloadDir
			if s.SubfolderByType {
				d.Dir = filepath.Join(d.Dir, subfolders[d.Category])
			}
		}
	}
	if err := os.MkdirAll(d.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("could not create the folder: %v", err)
	}
	d.FilePath = torrent.RootPath(d.Dir, info)
	if r.Paused {
		d.Status = StPaused
	}
	return d, nil
}

func (m *Manager) torrentStatePath(d *Download) string {
	return filepath.Join(m.torrentDir(), d.InfoHash+"-"+d.ID+".state")
}

// startTorrentLocked runs a torrent download. Caller holds m.mu.
func (m *Manager) startTorrentLocked(d *Download) {
	mi, err := m.loadTorrent(d.InfoHash)
	if err != nil {
		d.Status, d.Error = StError, err.Error()
		m.publishLocked(d)
		return
	}
	tor := m.torrentClient().Start(mi, torrent.Options{
		Dir: d.Dir, Files: d.TorFiles, StatePath: m.torrentStatePath(d), Stream: d.Stream,
		RateLimit: int64(effLimitKB(d, m.settings)) * 1024,
	})
	j := &job{tor: tor}
	m.jobs[d.ID] = j
	m.cancelPowerLocked() // something runs again: no shutdown now
	beginStats(d, j, false)
	d.Status, d.Error, d.Phase, d.Speed, d.ETA = StStarting, "", "Looking for peers…", 0, 0
	m.markDirty()
	m.publishLocked(d)
	go m.watchTorrent(d.ID, j)
}

func (m *Manager) watchTorrent(id string, j *job) {
	tk := time.NewTicker(500 * time.Millisecond)
	defer tk.Stop()
	update := func() {
		st := j.tor.Stats()
		m.mu.Lock()
		d := m.downloads[id]
		if d == nil || j.stopReason != "" {
			m.mu.Unlock()
			return
		}
		phase := ""
		status := StDownloading
		switch st.Phase {
		case "meta":
			phase, status = "Getting torrent information…", StStarting
		case "check":
			phase, status = "Checking existing files…", StStarting
		default:
			if st.Peers == 0 {
				phase, status = fmt.Sprintf("Looking for peers… (%d addresses)", st.Known), StStarting
			} else {
				phase = fmt.Sprintf("%d peers", st.Peers)
				if st.Seeds > 0 {
					phase += fmt.Sprintf(" · %d seeds", st.Seeds)
				}
			}
		}
		// statistics: checking files already on disk is not download time
		j.markProc = st.Phase == "check" || st.Phase == "meta"
		tickStats(d, j)
		if !j.baseSet && st.Phase == "download" {
			j.baseSet = true
			if d.Sessions <= 1 {
				d.StatBase = st.Done // pieces that were already there don't count for the speed
			}
		}
		if float64(st.Speed) > d.PeakSpeed {
			d.PeakSpeed = float64(st.Speed)
		}
		changed := d.Phase != phase || d.Status != status || d.Downloaded != st.Done || int64(d.Speed) != st.Speed
		d.Phase, d.Status = phase, status
		d.Downloaded, d.Total, d.Speed, d.Connections = st.Done, st.Total, float64(st.Speed), st.Peers
		if st.Total > 0 {
			d.Progress = float64(st.Done) * 100 / float64(st.Total)
		}
		d.ETA = 0
		if st.Speed > 0 {
			d.ETA = int((st.Total - st.Done) / st.Speed)
		}
		if changed {
			m.progDirty = true
			m.publishLocked(d)
		}
		m.mu.Unlock()
	}
	for {
		select {
		case <-j.tor.Done():
			err := j.tor.Err()
			j.tor.Close()
			if err != nil && !torrent.ErrStopped(err) {
				m.mu.Lock()
				if d := m.downloads[id]; d != nil {
					d.Error = "Torrent: " + err.Error()
				}
				m.mu.Unlock()
			} else if err == nil {
				update()
			}
			if torrent.ErrStopped(err) {
				err = nil
			}
			m.finish(id, j, err)
			return
		case <-tk.C:
			update()
		}
	}
}

// cleanupTorrentLocked removes a torrent's files (only the ones it downloaded) and state.
func (m *Manager) cleanupTorrentLocked(d *Download, deleteFiles bool) {
	os.Remove(m.torrentStatePath(d))
	defer m.dropTorrentInfoLocked(d.InfoHash)
	if d.WatchOnly {
		if d.InfoHash != "" {
			os.RemoveAll(filepath.Join(m.watchDir(), d.InfoHash))
		}
		return
	}
	if !deleteFiles || d.FilePath == "" {
		return
	}
	mi, err := m.loadTorrent(d.InfoHash)
	if err != nil {
		return
	}
	dirs := map[string]bool{}
	for _, i := range d.TorFiles {
		if i < 0 || i >= len(mi.Info.Files) {
			continue
		}
		p := torrentFilePath(d, mi.Info, i)
		os.Remove(p)
		for dir := filepath.Dir(p); len(dir) > len(d.Dir); dir = filepath.Dir(dir) {
			dirs[dir] = true
		}
	}
	// remove the folders left empty, deepest first
	var list []string
	for k := range dirs {
		list = append(list, k)
	}
	sort.Slice(list, func(a, b int) bool { return len(list[a]) > len(list[b]) })
	for _, dir := range list {
		os.Remove(dir) // fails (and stays) when not empty
	}
}

// dropTorrentInfoLocked deletes the kept .torrent once no download in the list needs it.
// Caller holds m.mu (d is already out of m.downloads).
func (m *Manager) dropTorrentInfoLocked(hash string) {
	if hash == "" {
		return
	}
	for _, o := range m.downloads {
		if o.InfoHash == hash {
			return
		}
	}
	os.Remove(filepath.Join(m.torrentDir(), strings.ToLower(hash)+".torrent"))
}

func torrentFilePath(d *Download, info *torrent.Info, i int) string {
	if info.Multi {
		return filepath.Join(d.Dir, info.Name, filepath.FromSlash(info.Files[i].Path))
	}
	return filepath.Join(d.Dir, info.Files[i].Path)
}

// cleanWatchLeftovers runs at start: "Just watch" downloads never survive a restart.
func (m *Manager) cleanWatchLeftoversLocked() {
	for id, d := range m.downloads {
		if d.WatchOnly {
			delete(m.downloads, id)
			os.Remove(m.torrentStatePath(d))
		}
	}
	os.RemoveAll(m.watchDir())
}

// StopWatching is called when the player closes. Once its streams are gone, a "Just watch"
// download and its files go away; any other torrent leaves playback order again (and one that
// was paused before watching is paused again).
func (m *Manager) StopWatching(id string) {
	m.mu.Lock()
	m.stopWatch[id] = true
	idle := m.plays[id] == 0
	m.mu.Unlock()
	if idle {
		time.AfterFunc(watchGrace, func() { m.endWatch(id) })
	}
}

// watchGrace: the player's own request ends a moment after it closes, and an external
// player opened from it may need a moment to connect.
const watchGrace = 3 * time.Second

func (m *Manager) endWatch(id string) {
	m.mu.Lock()
	if m.plays[id] > 0 || !m.stopWatch[id] {
		m.mu.Unlock()
		return // watching again, or already done
	}
	delete(m.stopWatch, id)
	d := m.downloads[id]
	if d == nil {
		m.mu.Unlock()
		return
	}
	if d.WatchOnly {
		m.mu.Unlock()
		_ = m.Action([]string{id}, "deleteFile")
		return
	}
	j := m.jobs[id]
	if d.Stream {
		d.Stream = false
		if j != nil && j.tor != nil {
			j.tor.SetStream(false)
			j.tor.SetRateLimit(int64(effLimitKB(d, m.settings)) * 1024) // the general limit applies again
		}
	}
	if d.PlayStarted {
		d.PlayStarted = false
		if j != nil && j.stopReason == "" {
			j.stopReason = "pause"
			d.Phase = "Pausing…"
			go j.kill()
		} else if d.Status == StQueued {
			d.Status = StPaused
		}
	}
	m.markDirty()
	m.publishLocked(d)
	m.mu.Unlock()
}

// beginStreamLocked puts a torrent into playback order while it is watched. Caller holds m.mu.
func (m *Manager) beginStreamLocked(d *Download) {
	delete(m.stopWatch, d.ID)
	if d.Kind != "torrent" || d.Stream || d.Status == StCompleted {
		return
	}
	d.Stream = true
	if j := m.jobs[d.ID]; j != nil && j.tor != nil {
		j.tor.SetStream(true)
		j.tor.SetRateLimit(int64(effLimitKB(d, m.settings)) * 1024)
	}
	m.publishLocked(d)
}

// ---------- playing ----------

// mediaSource tells the player where file i of a download is. For a running
// torrent it returns a Reader that waits for pieces; otherwise the file on disk.
func (m *Manager) mediaSource(ctx context.Context, id string, i int) (rs io.ReadSeeker, name string, size int64, closer func(), err error) {
	m.mu.Lock()
	d := m.downloads[id]
	var j *job
	if d != nil {
		j = m.jobs[id]
	}
	var dd Download
	if d != nil {
		dd = *d
	}
	m.mu.Unlock()
	if d == nil {
		return nil, "", 0, nil, errors.New("download not found")
	}
	if dd.Kind == "torrent" && dd.Status != StCompleted {
		m.mu.Lock()
		if d := m.downloads[id]; d != nil {
			if m.jobs[id] == nil {
				// the user wants to watch a torrent that is paused or waiting: start it now,
				// out of the queue (a paused one pauses again when the player closes)
				if d.Status == StPaused {
					d.PlayStarted = true
				}
				d.Status, d.Error = StQueued, ""
			}
			m.beginStreamLocked(d)
		}
		m.mu.Unlock()
		m.schedule()
		m.mu.Lock()
		j = m.jobs[id]
		m.mu.Unlock()
	}
	if dd.Kind == "torrent" {
		if j != nil && j.tor != nil {
			r, err := j.tor.NewReader(ctx, i)
			if err != nil {
				return nil, "", 0, nil, err
			}
			info := j.tor.Info()
			return r, path.Base(info.Files[i].Path), r.Length(), func() { r.Close() }, nil
		}
		mi, err := m.loadTorrent(dd.InfoHash)
		if err != nil {
			return nil, "", 0, nil, err
		}
		if i < 0 || i >= len(mi.Info.Files) {
			return nil, "", 0, nil, errors.New("dosya yok")
		}
		return openFile(torrentFilePath(&dd, mi.Info, i))
	}
	if dd.Status != StCompleted || dd.FilePath == "" {
		return nil, "", 0, nil, errors.New("the file is not ready yet")
	}
	return openFile(dd.FilePath)
}

func openFile(p string) (io.ReadSeeker, string, int64, func(), error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, "", 0, nil, errors.New("file not found")
	}
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		f.Close()
		return nil, "", 0, nil, errors.New("file not found")
	}
	return f, filepath.Base(p), st.Size(), func() { f.Close() }, nil
}

// filePathOf returns the path on disk of file i (for ffprobe on finished files).
func (m *Manager) filePathOf(id string, i int) (string, bool) {
	m.mu.Lock()
	d := m.downloads[id]
	running := d != nil && m.jobs[id] != nil
	var dd Download
	if d != nil {
		dd = *d
	}
	m.mu.Unlock()
	if d == nil || running {
		return "", false
	}
	if dd.Kind != "torrent" {
		return dd.FilePath, dd.Status == StCompleted && fileExists(dd.FilePath)
	}
	mi, err := m.loadTorrent(dd.InfoHash)
	if err != nil || i < 0 || i >= len(mi.Info.Files) {
		return "", false
	}
	p := torrentFilePath(&dd, mi.Info, i)
	return p, fileExists(p)
}

// torrentSubtitles lists subtitle files of the download that belong to video i.
func (m *Manager) torrentSubtitles(id string, i int) []TorFile {
	m.mu.Lock()
	d := m.downloads[id]
	var files []TorFile
	if d != nil {
		files = append(files, d.Files...)
	}
	m.mu.Unlock()
	var video TorFile
	for _, f := range files {
		if f.Index == i {
			video = f
		}
	}
	base := strings.ToLower(strings.TrimSuffix(path.Base(video.Path), path.Ext(video.Path)))
	var subs, same []TorFile
	for _, f := range files {
		if !f.Sub {
			continue
		}
		subs = append(subs, f)
		if strings.HasPrefix(strings.ToLower(path.Base(f.Path)), base) {
			same = append(same, f)
		}
	}
	if len(same) > 0 {
		return same
	}
	return subs
}

// nvenc reports whether ffmpeg can encode H.264 on an NVIDIA card. The answer is kept,
// but only once FFmpeg is there to ask (it may be installed after the program started).
var (
	nvencMu      sync.Mutex
	nvencChecked bool
	nvencOK      bool
)

func (m *Manager) hasNVENC() bool {
	nvencMu.Lock()
	defer nvencMu.Unlock()
	if nvencChecked {
		return nvencOK
	}
	ff := m.comps.Tools().FFmpeg()
	if !fileExists(ff) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := execCommand(ctx, ff, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=black:s=256x256:d=0.1",
		"-c:v", "h264_nvenc", "-f", "null", "-")
	nvencOK = cmd.Run() == nil
	nvencChecked = ctx.Err() == nil // a time-out (busy PC) is no answer: ask again next time
	return nvencOK
}

// AttachTorrentFile is used for .torrent files opened from Explorer.
func (m *Manager) AttachTorrentFile(p string) (*Analysis, error) {
	st, err := os.Stat(p)
	if err != nil || st.Size() > 20<<20 {
		return nil, errors.New("the torrent file could not be read")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return m.AnalyzeTorrentBytes(b)
}

func decodeBase64(s string) ([]byte, error) {
	if i := strings.Index(s, ","); i >= 0 && strings.HasPrefix(s, "data:") {
		s = s[i+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}

// playBegin/playEnd count open video streams; while one is open the "When done" countdown waits.
func (m *Manager) playBegin(id string) {
	m.mu.Lock()
	m.playing++
	m.plays[id]++
	delete(m.stopWatch, id)
	m.cancelPowerLocked()
	m.mu.Unlock()
}

func (m *Manager) playEnd(id string) {
	m.mu.Lock()
	m.playing--
	m.plays[id]--
	idle := m.plays[id] <= 0
	if idle {
		delete(m.plays, id)
	}
	stop := idle && m.stopWatch[id]
	m.checkPowerLocked() // the player was the last thing keeping the computer on
	m.mu.Unlock()
	if stop {
		time.AfterFunc(watchGrace, func() { m.endWatch(id) })
	}
}
