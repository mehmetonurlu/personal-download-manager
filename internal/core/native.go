package core

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"pdm/internal/httpdl"
)

// The PDM engine (internal/httpdl) downloads plain http(s) files: one file written in place,
// work stealing between connections and auto boost. aria2 (and then yt-dlp) remain as the
// fallback if it fails for a reason other than the server refusing the file.

func isHTTPURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && (p.Scheme == "http" || p.Scheme == "https")
}

func nativeConns(d *Download, s Settings) (conns, max int) {
	conns = clampInt(s.Connections, 1, 16)
	if d.Single {
		return 1, 1
	}
	max = conns
	if s.AutoBoost {
		max = clampInt(conns*2, conns, 32)
	}
	return conns, max
}

// startNativeLocked runs a file download with the PDM engine. Caller holds m.mu.
func (m *Manager) startNativeLocked(d *Download, cookieFile string) {
	s := m.settings
	conns, max := nativeConns(d, s)
	if fileExists(d.FilePath + ".aria2") {
		// an unfinished aria2 download of the same file (before a new link): its data is in
		// another layout, so it cannot be continued here
		os.Remove(d.FilePath)
		os.Remove(d.FilePath + ".aria2")
	}
	h := http.Header{}
	h.Set("User-Agent", firstNonEmpty(d.UserAgent, userAgent))
	if d.Referer != "" {
		h.Set("Referer", d.Referer)
	}
	if cookieFile != "" {
		if pu, err := url.Parse(d.URL); err == nil {
			if c := cookieHeader(cookieFile, strings.ToLower(pu.Hostname())); c != "" {
				h.Set("Cookie", c)
			}
		}
	}
	id := d.ID
	nd := httpdl.Start(httpdl.Options{
		URL: d.URL, Path: d.FilePath, Header: h, Conns: conns, MaxConns: max,
		RateLimit: int64(effLimitKB(d, s)) * 1024,
		Logf: func(f string, a ...any) {
			line := fmt.Sprintf(f, a...)
			m.mu.Lock()
			if d := m.downloads[id]; d != nil {
				d.Log = append(d.Log, line)
				if len(d.Log) > 40 {
					d.Log = d.Log[len(d.Log)-40:]
				}
			}
			m.mu.Unlock()
		},
	})
	j := &job{nat: nd, conns: conns}
	m.jobs[d.ID] = j
	m.cancelPowerLocked()
	beginStats(d, j, true)
	d.Status, d.Error, d.Phase, d.Speed, d.ETA = StStarting, "", "Connecting…", 0, 0
	d.Connections = conns
	m.markDirty()
	m.publishLocked(d)
	go m.watchNative(id, j)
}

func (m *Manager) watchNative(id string, j *job) {
	tk := time.NewTicker(500 * time.Millisecond)
	defer tk.Stop()
	update := func() {
		st := j.nat.Stats()
		m.mu.Lock()
		defer m.mu.Unlock()
		d := m.downloads[id]
		if d == nil || j.stopReason != "" {
			return
		}
		status, phase := StDownloading, ""
		if !st.Started {
			status, phase = StStarting, "Connecting…"
		} else if !st.Resumable {
			phase = "Single connection (the server does not support resuming)"
		}
		tickStats(d, j)
		changed := d.Status != status || d.Phase != phase || d.Downloaded != st.Done || int64(d.Speed) != st.Speed || d.Connections != st.Conns
		d.Status, d.Phase = status, phase
		d.Downloaded, d.Speed, d.Connections = st.Done, float64(st.Speed), st.Conns
		if st.Total >= 0 {
			d.Total = st.Total
		}
		if d.Total > 0 {
			d.Progress = float64(st.Done) * 100 / float64(d.Total)
		}
		d.ETA = 0
		if st.Speed > 0 && d.Total > 0 {
			d.ETA = int((d.Total - st.Done) / st.Speed)
		}
		if changed {
			m.progDirty = true
			m.publishLocked(d)
		}
	}
	for {
		select {
		case <-j.nat.Done():
			err := j.nat.Err()
			if errors.Is(err, httpdl.ErrStopped) {
				err = nil
			}
			update()
			m.mu.Lock()
			if d := m.downloads[id]; d != nil {
				switch {
				case err == nil && j.stopReason == "":
					d.FilePath = j.nat.FinalPath()
				case errors.Is(err, httpdl.ErrChanged) && j.stopReason == "":
					// the saved progress belongs to another version of the file: start again
					httpdl.Discard(d.FilePath)
					d.Downloaded, d.Progress = 0, 0
					d.Log = append(d.Log, "The file on the server has changed since the download started; downloading it again from the beginning.")
					j.stopReason = "restart"
					err = nil
				case err != nil:
					var pe *httpdl.PermanentError
					if errors.As(err, &pe) {
						j.permanent = true
					}
					d.Error = FriendlyError(err.Error())
					d.Log = append(d.Log, "PDM engine: "+err.Error())
				}
			}
			m.mu.Unlock()
			m.finish(id, j, err)
			return
		case <-tk.C:
			update()
		}
	}
}
