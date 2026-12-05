package torrent

import (
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ---------- trackers added while running ----------

// TrackerStatus tells the interface how one tracker is doing.
type TrackerStatus struct {
	URL    string `json:"url"`
	State  string `json:"state"` // "" (not asked yet) | "ok" | "error"
	Peers  int    `json:"peers"` // addresses it gave in its last answer
	Error  string `json:"error,omitempty"`
	LastAt int64  `json:"lastAt,omitempty"` // ms
}

// MaxTrackers caps how many trackers one torrent keeps.
const MaxTrackers = 100

// CleanTracker checks a tracker address and returns it in its usual form.
func CleanTracker(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty address")
	}
	if len(s) > 512 {
		return "", errors.New("address too long")
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", errors.New("invalid address")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "udp":
	default:
		return "", errors.New("only http, https and udp trackers are supported")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	return u.String(), nil
}

// MergeTrackers adds the new trackers to m (skipping ones it has) and returns the added ones.
func (m *MetaInfo) MergeTrackers(list []string) []string {
	have := map[string]bool{}
	for _, t := range m.Trackers {
		have[t] = true
	}
	var added []string
	for _, t := range list {
		if have[t] || len(m.Trackers) >= MaxTrackers {
			continue
		}
		have[t] = true
		m.Trackers = append(m.Trackers, t)
		added = append(added, t)
	}
	return added
}

// AddTrackers starts asking the given trackers too (they are also kept in the torrent's
// metainfo). Returns how many were new.
func (t *Torrent) AddTrackers(list []string) int {
	t.mu.Lock()
	added := t.m.MergeTrackers(list)
	running := t.ctx.Err() == nil && !t.c.NoTrackers
	t.mu.Unlock()
	if running {
		for _, tr := range added {
			go t.trackerLoop(tr)
		}
	}
	return len(added)
}

// Trackers returns the trackers with their last results, in order.
func (t *Torrent) Trackers() []TrackerStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]TrackerStatus, 0, len(t.m.Trackers))
	for _, u := range t.m.Trackers {
		st := TrackerStatus{URL: u}
		if s := t.trk[u]; s != nil {
			st = *s
		}
		out = append(out, st)
	}
	return out
}

func (t *Torrent) setTrackerStatus(u string, peers int, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.trk == nil {
		t.trk = map[string]*TrackerStatus{}
	}
	st := &TrackerStatus{URL: u, State: "ok", Peers: peers, LastAt: time.Now().UnixMilli()}
	if err != nil {
		st.State, st.Error = "error", err.Error()
	}
	t.trk[u] = st
}

// ---------- speed limit ----------

// rateLimiter is a token bucket for block requests: we only ask peers for as much
// data as the limit allows, so the data arrives at about that speed.
type rateLimiter struct {
	mu     sync.Mutex
	rate   float64 // bytes per second; 0 = no limit
	tokens float64
	last   time.Time
}

func (l *rateLimiter) set(bps int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if bps < 0 {
		bps = 0
	}
	l.rate = float64(bps)
	l.tokens = 0
	l.last = time.Now()
}

func (l *rateLimiter) limited() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.rate > 0
}

// take reserves n bytes. It says no when the bucket is empty.
func (l *rateLimiter) take(n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.rate <= 0 {
		return true
	}
	now := time.Now()
	l.tokens += now.Sub(l.last).Seconds() * l.rate
	l.last = now
	// at most a second's worth (but always room for a couple of blocks) can pile up
	burst := l.rate
	if burst < 2*blockSize {
		burst = 2 * blockSize
	}
	if l.tokens > burst {
		l.tokens = burst
	}
	if l.tokens < float64(n) {
		return false
	}
	l.tokens -= float64(n)
	return true
}

// give back bytes reserved for a request that was not sent.
func (l *rateLimiter) give(n int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.rate > 0 {
		l.tokens += float64(n)
	}
}

// SetRateLimit limits the download speed (bytes per second; 0 = no limit).
// It can be changed while the torrent runs.
func (t *Torrent) SetRateLimit(bps int64) {
	t.lim.set(bps)
	go t.fillAll()
}

// SetStream switches between playback order (watching) and rarest-first while running.
func (t *Torrent) SetStream(on bool) {
	t.mu.Lock()
	t.opt.Stream = on
	t.mu.Unlock()
	go t.fillAll()
}
