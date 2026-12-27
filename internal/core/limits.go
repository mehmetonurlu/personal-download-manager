package core

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pdm/internal/torrent"
)

// ---------- per-download speed limit ----------

// effLimitKB is the speed limit (KB/s, 0 = none) a download runs with.
func effLimitKB(d *Download, s Settings) int {
	switch {
	case d.LimitKB > 0:
		return d.LimitKB
	case d.LimitKB < 0:
		return 0
	case d.Stream:
		return 0 // something being watched right now is never held back by the general limit
	}
	if s.SpeedLimitKB < 0 {
		return 0
	}
	return s.SpeedLimitKB
}

// SetLimit gives downloads their own speed limit: kb > 0 is KB/s, -1 = no limit,
// 0 = follow the general setting. Running downloads get it right away.
func (m *Manager) SetLimit(ids []string, kb int) error {
	if kb < -1 {
		kb = -1
	}
	if kb > 10_000_000 {
		return errors.New("That limit is too high.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		d := m.downloads[id]
		if d == nil || d.Status == StCompleted {
			continue
		}
		before := effLimitKB(d, m.settings)
		d.LimitKB = kb
		if j := m.jobs[id]; j != nil && effLimitKB(d, m.settings) != before {
			m.applyLimitLocked(d, j)
		}
		m.markDirty()
		m.publishLocked(d)
	}
	return nil
}

// applyLimitLocked puts a running download on its current limit. Torrents change at once;
// yt-dlp and aria2 have no way to change it while running, so they are restarted (they
// continue where they were). Caller holds m.mu.
func (m *Manager) applyLimitLocked(d *Download, j *job) {
	if j.stopReason != "" {
		return // already stopping
	}
	if j.tor != nil {
		j.tor.SetRateLimit(int64(effLimitKB(d, m.settings)) * 1024)
		return
	}
	if j.nat != nil {
		j.nat.SetRateLimit(int64(effLimitKB(d, m.settings)) * 1024) // the PDM engine changes it at once
		return
	}
	if d.Status == StProcessing {
		return // the data is already here: nothing left to limit
	}
	j.stopReason = "restart"
	d.Phase = "Applying the speed limit…"
	go j.kill()
}

// ---------- statistics ----------

func resetStats(d *Download) {
	d.FirstStartAt, d.ActiveMs, d.ProcMs, d.PeakSpeed, d.AvgSpeed, d.Sessions, d.StatBase = 0, 0, 0, 0, 0, 0, 0
}

// beginStats runs when a job starts. withBase: the bytes already there are known now
// (torrents learn it after checking the files on disk).
func beginStats(d *Download, j *job, withBase bool) {
	j.markAt = time.Now()
	j.markProc = false
	if d.FirstStartAt == 0 {
		d.FirstStartAt = nowMs()
		if withBase {
			d.StatBase = d.Downloaded
		}
	}
	d.Sessions++
	j.baseSet = withBase
}

// tickStats adds the time since the last tick to "downloading" or "processing".
func tickStats(d *Download, j *job) {
	now := time.Now()
	if !j.markAt.IsZero() {
		ms := now.Sub(j.markAt).Milliseconds()
		if j.markProc {
			if j.tor == nil {
				d.ProcMs += ms
			} // a torrent's metadata/file check is neither download nor processing time
		} else {
			d.ActiveMs += ms
		}
	}
	j.markAt = now
	if j.tor == nil {
		j.markProc = d.Status == StProcessing
		if d.Status == StDownloading && d.Speed > d.PeakSpeed {
			d.PeakSpeed = d.Speed
		}
	}
}

// finishStats works out the average speed of a completed download.
func finishStats(d *Download) {
	d.AvgSpeed = 0
	got := d.Total - d.StatBase
	if d.Playlist || got <= 0 || d.ActiveMs < 300 {
		return
	}
	d.AvgSpeed = float64(got) / (float64(d.ActiveMs) / 1000)
	if d.PeakSpeed < d.AvgSpeed {
		d.PeakSpeed = d.AvgSpeed
	}
}

// statSummary is the short "2 min 13 s · avg 12.4 MB/s" line for the completion message.
func statSummary(d *Download, lang string) string {
	if d.ActiveMs <= 0 {
		return ""
	}
	s := fmtDuration(d.ActiveMs+d.ProcMs, lang)
	if d.AvgSpeed > 0 {
		s += " · " + Tr(lang, "avg %s", fmtSpeedTR(d.AvgSpeed))
	}
	return s
}

func fmtDuration(ms int64, lang string) string {
	sec := (ms + 500) / 1000
	switch {
	case sec < 1:
		return Tr(lang, "under 1 s")
	case sec < 60:
		return Tr(lang, "%d s", sec)
	case sec < 3600:
		if sec%60 == 0 {
			return Tr(lang, "%d min", sec/60)
		}
		return Tr(lang, "%d min %d s", sec/60, sec%60)
	}
	return Tr(lang, "%d h %d min", sec/3600, (sec%3600)/60)
}

func fmtSpeedTR(bps float64) string {
	units := []string{"B/s", "KB/s", "MB/s", "GB/s"}
	i := 0
	for bps >= 1024 && i < len(units)-1 {
		bps /= 1024
		i++
	}
	var s string
	if i <= 1 || bps >= 100 {
		s = fmt.Sprintf("%.0f", bps)
	} else {
		s = fmt.Sprintf("%.1f", bps)
	}
	return s + " " + units[i] // same form as the interface ("12.4 MB/s")
}

// ---------- torrent trackers ----------

// PublicTrackers are long-running open trackers offered with one click.
var PublicTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://open.demonii.com:1337/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.torrent.eu.org:451/announce",
	"udp://explodie.org:6969/announce",
	"udp://exodus.desync.com:6969/announce",
	"udp://tracker.dler.org:6969/announce",
	"https://tracker.opentrackr.org:443/announce",
}

func (m *Manager) torrentOf(id string) (*Download, *job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d := m.downloads[id]
	if d == nil {
		return nil, nil, errors.New("Download not found.")
	}
	if d.Kind != "torrent" {
		return nil, nil, errors.New("This is not a torrent download.")
	}
	return d, m.jobs[id], nil
}

// TorrentTrackers lists a torrent's trackers; for a running one with their last results.
func (m *Manager) TorrentTrackers(id string) ([]torrent.TrackerStatus, error) {
	d, j, err := m.torrentOf(id)
	if err != nil {
		return nil, err
	}
	if j != nil && j.tor != nil {
		return j.tor.Trackers(), nil
	}
	mi, err := m.loadTorrent(d.InfoHash)
	if err != nil {
		return nil, err
	}
	out := make([]torrent.TrackerStatus, 0, len(mi.Trackers))
	for _, u := range mi.Trackers {
		out = append(out, torrent.TrackerStatus{URL: u})
	}
	return out, nil
}

// ParseTrackerText picks tracker addresses out of pasted text (one per line, or a magnet link).
func ParseTrackerText(text string) (valid []string, invalid []string) {
	seen := map[string]bool{}
	for _, f := range strings.Fields(text) {
		f = strings.Trim(f, ",;\"'")
		if f == "" {
			continue
		}
		if torrent.IsMagnet(f) {
			if mi, err := torrent.ParseMagnet(f); err == nil {
				for _, t := range mi.Trackers {
					if c, err := torrent.CleanTracker(t); err == nil && !seen[c] {
						seen[c] = true
						valid = append(valid, c)
					}
				}
			}
			continue
		}
		c, err := torrent.CleanTracker(f)
		if err != nil {
			invalid = append(invalid, f)
			continue
		}
		if !seen[c] {
			seen[c] = true
			valid = append(valid, c)
		}
	}
	return
}

// AddTrackers adds trackers to a torrent: they are kept with the torrent (so they are used
// again after a restart) and a running download starts asking them right away.
func (m *Manager) AddTrackers(id string, list []string) (int, error) {
	if len(list) == 0 {
		return 0, errors.New("No valid tracker address found.")
	}
	d, _, err := m.torrentOf(id)
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	mi, err := m.loadTorrent(d.InfoHash)
	if err != nil {
		return 0, err
	}
	if len(mi.Trackers) >= torrent.MaxTrackers {
		return 0, fmt.Errorf("Bir torrente en fazla %d izleyici eklenebilir.", torrent.MaxTrackers)
	}
	added := mi.MergeTrackers(list)
	if len(added) > 0 {
		if err := m.storeTorrent(mi); err != nil {
			return 0, err
		}
	}
	magnet := mi.Magnet()
	for did, o := range m.downloads {
		if o.InfoHash != d.InfoHash {
			continue
		}
		if o.URL != magnet {
			o.URL = magnet
			m.markDirty()
			m.publishLocked(o)
		}
		if j := m.jobs[did]; j != nil && j.tor != nil {
			j.tor.AddTrackers(list)
		}
	}
	return len(added), nil
}

// ---------- HTTP ----------

func (s *Server) hLimit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
		KB  int      `json:"kb"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.M.SetLimit(req.IDs, req.KB); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hRelink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.M.Relink(req.ID, req.URL); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hTrackers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	list, err := s.M.TorrentTrackers(req.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]interface{}{"trackers": list, "publicCount": len(PublicTrackers)})
}

func (s *Server) hTrackersAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		Text   string `json:"text"`
		Public bool   `json:"public"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, err)
		return
	}
	valid, invalid := ParseTrackerText(req.Text)
	if req.Public {
		valid = append(valid, PublicTrackers...)
	}
	if len(valid) == 0 && len(invalid) > 0 {
		writeErr(w, fmt.Errorf("These are not tracker addresses: %s (they must start with http://, https:// or udp://)", strings.Join(firstN(invalid, 3), ", ")))
		return
	}
	n, err := s.M.AddTrackers(req.ID, valid)
	if err != nil {
		writeErr(w, err)
		return
	}
	list, _ := s.M.TorrentTrackers(req.ID)
	writeJSON(w, map[string]interface{}{"added": n, "invalid": invalid, "trackers": list})
}

func firstN(a []string, n int) []string {
	if len(a) > n {
		return a[:n]
	}
	return a
}
