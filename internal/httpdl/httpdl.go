// Package httpdl is PDM's own multi-connection HTTP downloader.
//
// How it works:
//   - Everything is written straight into one pre-allocated file (name.pdmpart) at the right
//     offsets, so there is no merging step at the end.
//   - The first request asks for the whole file ("Range: bytes=0-"). If the server answers 206
//     with a valid Content-Range, the remaining bytes are split between the starting connections.
//   - Every connection asks for "from my position to the end of the file". When it reaches the
//     end of its own piece and the piece to its right has not started yet, it simply keeps
//     reading and takes that piece over: no new request.
//   - A connection that finishes early takes work from the piece with the most bytes left by
//     splitting it in two ("work stealing"), so slow connections never hold the download back.
//   - Auto boost: while the speed is steady, more connections are added; if the speed did not
//     grow with them, boosting stops.
//   - Responses are checked strictly (status, Content-Range, total size); errors such as 403/404
//     stop at once instead of retrying forever. A file that changed on the server since the
//     download started is detected (If-Range) and downloaded again from the beginning.
//   - Progress is saved to name.pdmstate every second, so a paused or interrupted download
//     continues where it left off.
package httpdl

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options describe one download.
type Options struct {
	URL       string
	Path      string      // final file path; data goes to Path+".pdmpart" until it is complete
	Header    http.Header // extra headers: User-Agent, Referer, Cookie…
	Conns     int         // connections to start with (1 = a single connection, no boost)
	MaxConns  int         // auto boost may go up to this many (<= Conns: no boost)
	MinSplit  int64       // a piece is only split if both halves get at least this much (default 1 MiB)
	RateLimit int64       // bytes per second, 0 = no limit
	Client    *http.Client
	Proxy     func(*http.Request) (*url.URL, error) // nil = from the environment; ignored with Client
	Logf      func(format string, a ...any)
}

// Stats is a snapshot of the progress.
type Stats struct {
	Done      int64 // bytes on disk
	Total     int64 // -1 = unknown
	Speed     int64 // bytes per second (last second)
	Conns     int   // connections downloading right now
	Started   bool  // the server answered and data is flowing
	Resumable bool  // the server supports ranges (pause keeps the progress)
}

// PermanentError is an HTTP status that retrying will not fix (403, 404, 410…).
type PermanentError struct{ Status int }

func (e *PermanentError) Error() string {
	switch e.Status {
	case 401, 403:
		return fmt.Sprintf("HTTP %d: access denied (the link may have expired)", e.Status)
	case 404, 410:
		return fmt.Sprintf("HTTP %d: file not found", e.Status)
	case 451:
		return "HTTP 451: unavailable for legal reasons"
	}
	return fmt.Sprintf("HTTP %d", e.Status)
}

// ErrStopped is returned by Err after Stop.
var ErrStopped = errors.New("stopped")

// ErrChanged: the file on the server is not the one the saved progress belongs to.
var ErrChanged = errors.New("the file on the server has changed")

// ErrWebPage: the server answered with a web page (a sign-in page, "this link has expired"…)
// where the file should be. Retrying does not help and the progress is still good.
var ErrWebPage = errors.New("the server sent a web page instead of the file; the link may have expired or need your browser's session")

// errAgain: ask again at once, without counting it as a failure.
var errAgain = errors.New("ask again")

// IsNetworkError tells whether err looks like a lost or missing connection, so that waiting
// for the network may help.
func IsNetworkError(err error) bool {
	var op *net.OpError
	var dns *net.DNSError
	var ne net.Error
	return errors.As(err, &op) || errors.As(err, &dns) || (errors.As(err, &ne) && ne.Timeout()) ||
		errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || errors.Is(err, errIdle)
}

// IsDiskError tells whether err comes from writing the file (disk full, drive removed…).
func IsDiskError(err error) bool {
	var pe *os.PathError
	return errors.As(err, &pe)
}

var errIdle = fmt.Errorf("no data for %d seconds", int(readTimeout.Seconds()))

var permanent = map[int]bool{400: true, 401: true, 403: true, 404: true, 405: true, 410: true, 451: true}

const (
	bufSize       = 64 * 1024
	readTimeout   = 30 * time.Second
	maxRetries    = 8
	boostStep     = 4
	defaultSplit  = 1 << 20
	stateInterval = time.Second
)

// PartPath and StatePath are the working files next to the final file.
func PartPath(p string) string  { return p + ".pdmpart" }
func StatePath(p string) string { return p + ".pdmstate" }

type seg struct {
	Start, Pos, End int64 // End is inclusive
	busy            bool
}

func (s *seg) left() int64 { return s.End - s.Pos + 1 }

type state struct {
	URL          string     `json:"url"`
	Total        int64      `json:"total"`
	ETag         string     `json:"etag,omitempty"`
	LastModified string     `json:"lastModified,omitempty"`
	Segs         [][3]int64 `json:"segs"`
}

// Download is one running download. Create it with Start.
type Download struct {
	buf    int
	opt    Options
	ctx    context.Context
	cancel context.CancelFunc
	client *http.Client

	mu        sync.Mutex
	segs      []*seg
	total     int64
	ranges    bool
	etag      string
	lastMod   string
	active    int
	started   bool
	failErr   error // first fatal error
	lastErr   error // last retryable error, reported if every connection gives up
	stopped   bool
	finalPath string

	file    *os.File
	wg      sync.WaitGroup
	done    chan struct{}
	err     error
	speed   atomic.Int64
	session atomic.Int64 // bytes received in this session (for the speed)

	limit   atomic.Int64
	limMu   sync.Mutex
	tokens  float64
	limLast time.Time

	// auto boost
	hist       []int64
	boostDone  bool
	boostAt    time.Time
	boostBase  int
	boostSpeed float64
}

// Start begins (or continues) a download in the background.
func Start(opt Options) *Download {
	if opt.Conns < 1 {
		opt.Conns = 1
	}
	if opt.MaxConns < opt.Conns {
		opt.MaxConns = opt.Conns
	}
	if opt.MinSplit <= 0 {
		opt.MinSplit = defaultSplit
	}
	if opt.Logf == nil {
		opt.Logf = func(string, ...any) {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &Download{buf: bufSize, opt: opt, ctx: ctx, cancel: cancel, total: -1, done: make(chan struct{}), finalPath: opt.Path}
	if opt.MinSplit < int64(d.buf) {
		d.buf = int(opt.MinSplit) // a write must never cross into a piece split off meanwhile
	}
	d.client = opt.Client
	if d.client == nil {
		d.client = NewClient(opt.Proxy)
	}
	d.limit.Store(opt.RateLimit)
	go d.run()
	return d
}

// NewClient returns an HTTP/1.1 client: with HTTP/2 every "connection" would share one TCP
// connection, which is exactly what multi-connection downloading tries to avoid.
func NewClient(proxy func(*http.Request) (*url.URL, error)) *http.Client {
	if proxy == nil {
		proxy = http.ProxyFromEnvironment
	}
	tr := &http.Transport{
		Proxy:                 proxy,
		DialContext:           (&net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   20 * time.Second,
		ResponseHeaderTimeout: readTimeout,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       60 * time.Second,
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	return &http.Client{Transport: tr}
}

func (d *Download) Done() <-chan struct{} { return d.done }

// Err is the result once Done is closed: nil = complete, ErrStopped = paused.
func (d *Download) Err() error { return d.err }

// FinalPath is where the file ended up (differs from Options.Path only if that name was taken).
func (d *Download) FinalPath() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.finalPath
}

// Stop pauses the download; the progress is kept.
func (d *Download) Stop() {
	d.mu.Lock()
	d.stopped = true
	d.mu.Unlock()
	d.cancel()
}

// SetRateLimit changes the speed limit at once (bytes per second, 0 = none).
func (d *Download) SetRateLimit(bps int64) { d.limit.Store(bps) }

func (d *Download) Stats() Stats {
	d.mu.Lock()
	defer d.mu.Unlock()
	return Stats{Done: d.doneLocked(), Total: d.total, Speed: d.speed.Load(), Conns: d.active, Started: d.started, Resumable: d.ranges}
}

func (d *Download) doneLocked() int64 {
	var n int64
	for _, s := range d.segs {
		n += s.Pos - s.Start
	}
	return n
}

// ---------------------------------------------------------------- main loop

func (d *Download) run() {
	err := d.download()
	if d.file != nil {
		d.file.Close()
	}
	d.mu.Lock()
	stopped, ranges := d.stopped, d.ranges
	d.mu.Unlock()
	switch {
	case err == nil:
		err = d.complete()
	case stopped:
		err = ErrStopped
	}
	if err != nil && err != ErrStopped && !ranges {
		// nothing can be continued without ranges: start from zero next time
		os.Remove(StatePath(d.opt.Path))
	}
	d.err = err
	close(d.done)
}

func (d *Download) download() error {
	if err := os.MkdirAll(filepath.Dir(d.opt.Path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(PartPath(d.opt.Path), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	d.file = f
	resumed := d.loadState()

	stopTick := make(chan struct{})
	tickDone := make(chan struct{})
	go d.ticker(stopTick, tickDone)
	defer func() {
		close(stopTick)
		<-tickDone
		d.saveState()
	}()

	if resumed {
		d.mu.Lock()
		d.started = true
		d.mu.Unlock()
		d.spawn(d.opt.Conns)
	} else {
		if err := d.first(); err != nil {
			return err
		}
	}
	d.wg.Wait()

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopped {
		return ErrStopped
	}
	if d.failErr != nil {
		return d.failErr
	}
	if d.ranges {
		for _, s := range d.segs {
			if s.left() > 0 {
				if d.lastErr != nil {
					return d.lastErr
				}
				return errors.New("the download could not be finished")
			}
		}
	}
	return nil
}

// first sends the opening request and decides how the file will be downloaded.
func (d *Download) first() error {
	attempt := 0
	for {
		resp, err := d.get(0, true)
		if err == nil {
			cr := resp.Header.Get("Content-Range")
			switch {
			case resp.StatusCode < 300 && d.isWebPage(resp):
				resp.Body.Close()
				return ErrWebPage
			case resp.StatusCode == http.StatusPartialContent:
				start, _, total, ok := parseContentRange(cr)
				if !ok || start != 0 || total < 0 {
					resp.Body.Close()
					return d.single()
				}
				d.mu.Lock()
				d.total, d.ranges, d.started = total, true, true
				d.etag, d.lastMod = strongETag(resp.Header.Get("ETag")), resp.Header.Get("Last-Modified")
				d.segs = []*seg{{Start: 0, Pos: 0, End: total - 1, busy: true}}
				d.active = 1
				d.mu.Unlock()
				if err := d.file.Truncate(total); err != nil {
					resp.Body.Close()
					return err
				}
				if total == 0 {
					resp.Body.Close()
					d.mu.Lock()
					d.active = 0
					d.mu.Unlock()
					return nil
				}
				d.saveState()
				first := d.segs[0]
				d.wg.Add(1)
				go d.worker(first, resp)
				d.splitInitial(first)
				return nil
			case resp.StatusCode == http.StatusOK:
				return d.stream(resp)
			case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && strings.HasSuffix(cr, "/0"):
				resp.Body.Close() // an empty file
				d.mu.Lock()
				d.total, d.ranges, d.started = 0, true, true
				d.mu.Unlock()
				return d.file.Truncate(0)
			default:
				resp.Body.Close()
				if permanent[resp.StatusCode] {
					return &PermanentError{resp.StatusCode}
				}
				err = fmt.Errorf("HTTP %d", resp.StatusCode)
			}
		}
		if d.ctx.Err() != nil {
			return ErrStopped
		}
		attempt++
		if attempt >= maxRetries {
			return err
		}
		d.opt.Logf("connection failed (%v), retrying…", err)
		if !d.sleep(backoff(attempt)) {
			return ErrStopped
		}
	}
}

// single downloads with the plain request again (used when Content-Range is unusable).
func (d *Download) single() error {
	resp, err := d.get(-1, false)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if permanent[resp.StatusCode] {
			return &PermanentError{resp.StatusCode}
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return d.stream(resp)
}

// stream reads a 200 response from the start: one connection, no resume.
func (d *Download) stream(resp *http.Response) error {
	defer resp.Body.Close()
	total := resp.ContentLength
	d.mu.Lock()
	d.ranges, d.started, d.total = false, true, total
	if total < 0 {
		d.total = -1
	}
	s := &seg{Start: 0, Pos: 0, End: 1<<62 - 1, busy: true}
	if total >= 0 {
		s.End = total - 1
	}
	d.segs = []*seg{s}
	d.active = 1
	d.mu.Unlock()
	os.Remove(StatePath(d.opt.Path))
	if err := d.file.Truncate(0); err != nil {
		return err
	}
	defer func() {
		d.mu.Lock()
		d.active = 0
		d.mu.Unlock()
	}()
	body := d.watchdog(resp)
	buf := make([]byte, d.buf)
	for {
		n, err := body.Read(buf)
		d.wait(n)
		if n > 0 {
			d.mu.Lock()
			pos := s.Pos
			d.mu.Unlock()
			if _, werr := d.file.WriteAt(buf[:n], pos); werr != nil {
				return werr
			}
			d.mu.Lock()
			s.Pos += int64(n)
			d.mu.Unlock()
			d.session.Add(int64(n))
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			if d.ctx.Err() != nil {
				return ErrStopped
			}
			return err
		}
	}
	d.mu.Lock()
	got := s.Pos
	d.total = got
	s.End = got - 1
	d.mu.Unlock()
	if total >= 0 && got != total {
		return fmt.Errorf("the connection closed early (%d of %d bytes)", got, total)
	}
	return d.file.Truncate(got)
}

// splitInitial divides the first piece between the starting connections.
func (d *Download) splitInitial(first *seg) {
	d.mu.Lock()
	n := d.opt.Conns - 1
	var fresh []*seg
	if n > 0 {
		fresh = d.splitLocked(first, n+1)
	}
	d.mu.Unlock()
	for _, s := range fresh {
		d.wg.Add(1)
		go d.worker(s, nil)
	}
}

// spawn starts up to n more connections (on resume, and for auto boost).
func (d *Download) spawn(n int) int {
	started := 0
	for i := 0; i < n; i++ {
		d.mu.Lock()
		if d.active >= d.opt.MaxConns {
			d.mu.Unlock()
			break
		}
		s := d.takeWorkLocked()
		if s != nil {
			d.active++
		}
		d.mu.Unlock()
		if s == nil {
			break
		}
		d.wg.Add(1)
		go d.worker(s, nil)
		started++
	}
	return started
}

// splitLocked cuts the rest of s into k pieces: s keeps the first, the others are returned
// marked busy (their connections are about to start). The pieces must be worth it.
func (d *Download) splitLocked(s *seg, k int) []*seg {
	left := s.left()
	for k > 1 && left/int64(k) < d.opt.MinSplit {
		k--
	}
	if k < 2 {
		return nil
	}
	size := left / int64(k)
	oldEnd := s.End
	s.End = s.Pos + size + left%int64(k) - 1
	var out []*seg
	start := s.End + 1
	for i := 1; i < k; i++ {
		ns := &seg{Start: start, Pos: start, End: start + size - 1, busy: true}
		out = append(out, ns)
		start += size
	}
	out[len(out)-1].End = oldEnd
	d.insertLocked(s, out)
	d.active += len(out)
	return out
}

func (d *Download) insertLocked(after *seg, add []*seg) {
	i := d.indexLocked(after) + 1
	d.segs = append(d.segs[:i], append(add, d.segs[i:]...)...)
}

func (d *Download) indexLocked(s *seg) int {
	for i, x := range d.segs {
		if x == s {
			return i
		}
	}
	return -1
}

// takeWorkLocked finds work for a free connection: an idle unfinished piece first, otherwise
// half of the piece with the most bytes left. The returned piece is marked busy; the caller
// counts the connection in d.active.
func (d *Download) takeWorkLocked() *seg {
	var idle *seg
	for _, s := range d.segs {
		if !s.busy && s.left() > 0 && (idle == nil || s.left() > idle.left()) {
			idle = s
		}
	}
	if idle != nil {
		idle.busy = true
		return idle
	}
	var big *seg
	for _, s := range d.segs {
		if s.busy && (big == nil || s.left() > big.left()) {
			big = s
		}
	}
	if big == nil || big.left() < 2*d.opt.MinSplit {
		return nil
	}
	mid := big.Pos + big.left()/2
	ns := &seg{Start: mid, Pos: mid, End: big.End, busy: true}
	big.End = mid - 1
	d.insertLocked(big, []*seg{ns})
	return ns
}

// ---------------------------------------------------------------- connections

func (d *Download) worker(s *seg, resp *http.Response) {
	defer d.wg.Done()
	fails := 0
	for {
		if resp == nil {
			if d.ctx.Err() != nil || d.fatal() {
				break
			}
			d.mu.Lock()
			pos, left := s.Pos, s.left()
			d.mu.Unlock()
			if left <= 0 {
				// my piece is done: help with someone else's
				d.mu.Lock()
				s.busy = false
				next := d.takeWorkLocked()
				d.mu.Unlock()
				if next == nil {
					break
				}
				s, fails = next, 0
				continue
			}
			r, err := d.get(pos, false)
			if err == nil {
				err = d.checkRange(r, pos)
				if err != nil {
					r.Body.Close()
				}
			}
			if err != nil {
				if d.ctx.Err() != nil {
					break
				}
				if errors.Is(err, errAgain) {
					continue
				}
				var pe *PermanentError
				if errors.As(err, &pe) || errors.Is(err, ErrChanged) || errors.Is(err, ErrWebPage) {
					d.setFatal(err)
					break
				}
				fails++
				d.mu.Lock()
				d.lastErr = err
				d.mu.Unlock()
				if fails >= maxRetries {
					d.opt.Logf("a connection gave up: %v", err)
					break
				}
				if !d.sleep(backoff(fails)) {
					break
				}
				continue
			}
			resp = r
		}
		err := d.read(s, resp)
		resp.Body.Close()
		resp = nil
		if err != nil {
			if d.ctx.Err() != nil {
				break
			}
			fails++
			d.mu.Lock()
			d.lastErr = err
			d.mu.Unlock()
			if fails >= maxRetries {
				break
			}
			if !d.sleep(backoff(fails)) {
				break
			}
			continue
		}
		fails = 0
	}
	d.mu.Lock()
	s.busy = false
	d.active--
	d.mu.Unlock()
}

// read copies one response into the file. It returns nil when the piece (and any untouched
// pieces it took over on the way) is complete.
func (d *Download) read(s *seg, resp *http.Response) error {
	body := d.watchdog(resp)
	buf := make([]byte, d.buf)
	for {
		n, err := body.Read(buf)
		d.wait(n)
		data := buf[:n]
		for len(data) > 0 {
			d.mu.Lock()
			pos, left := s.Pos, s.left()
			if left <= 0 {
				// reached the end of my piece: keep going into the next one if nobody started it
				i := d.indexLocked(s)
				if i >= 0 && i+1 < len(d.segs) {
					r := d.segs[i+1]
					if !r.busy && r.Pos == r.Start && r.Start == s.End+1 {
						s.End = r.End
						d.segs = append(d.segs[:i+1], d.segs[i+2:]...)
						d.mu.Unlock()
						continue
					}
				}
				d.mu.Unlock()
				return nil
			}
			d.mu.Unlock()
			w := int64(len(data))
			if w > left {
				w = left
			}
			if _, werr := d.file.WriteAt(data[:w], pos); werr != nil {
				d.setFatal(werr)
				return werr
			}
			d.mu.Lock()
			s.Pos += w
			d.mu.Unlock()
			d.session.Add(w)
			data = data[w:]
		}
		if err == io.EOF {
			d.mu.Lock()
			left := s.left()
			d.mu.Unlock()
			if left > 0 {
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// get sends a request for the bytes from pos to the end of the file. pos < 0: no Range.
func (d *Download) get(pos int64, first bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(d.ctx, http.MethodGet, d.opt.URL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range d.opt.Header {
		req.Header[k] = v
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	}
	req.Header.Set("Accept-Encoding", "identity") // byte offsets must be the file's own
	if pos >= 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(pos, 10)+"-")
		if !first {
			d.mu.Lock()
			v := firstNonEmpty(d.etag, d.lastMod)
			d.mu.Unlock()
			if v != "" {
				req.Header.Set("If-Range", v)
			}
		}
	}
	return d.client.Do(req)
}

// checkRange makes sure a 206 answer is exactly the bytes asked for, of the same file.
func (d *Download) checkRange(r *http.Response, pos int64) error {
	if permanent[r.StatusCode] {
		return &PermanentError{r.StatusCode}
	}
	d.mu.Lock()
	total := d.total
	d.mu.Unlock()
	switch r.StatusCode {
	case http.StatusPartialContent:
		start, _, t, ok := parseContentRange(r.Header.Get("Content-Range"))
		if !ok || start != pos {
			return fmt.Errorf("the server sent the wrong part of the file")
		}
		if t != total {
			return ErrChanged
		}
		return nil
	case http.StatusOK:
		if d.isWebPage(r) {
			return ErrWebPage
		}
		// If-Range failed (the file changed) or the server stopped supporting ranges
		if r.ContentLength == total && d.otherValidator(r) {
			return errAgain
		}
		return ErrChanged
	case http.StatusRequestedRangeNotSatisfiable:
		return ErrChanged
	}
	return fmt.Errorf("HTTP %d", r.StatusCode)
}

// otherValidator is asked when the server refused our If-Range although the size is the same.
// Big sites answer from several machines that may give one file different ETags; if the date
// is the same it is the same file, and from now on only the date is compared.
func (d *Download) otherValidator(r *http.Response) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if sent := r.Request.Header.Get("If-Range"); sent != firstNonEmpty(d.etag, d.lastMod) {
		return true // another connection has switched meanwhile
	}
	if d.etag == "" || d.lastMod == "" || r.Header.Get("Last-Modified") != d.lastMod {
		return false
	}
	d.etag = ""
	return true
}

// pageExts are names a web page may really have.
var pageExts = map[string]bool{"": true, ".html": true, ".htm": true, ".xhtml": true, ".shtml": true, ".mht": true,
	".php": true, ".asp": true, ".aspx": true, ".jsp": true, ".txt": true}

// isWebPage tells whether resp (which starts at the beginning of the file) is an HTML page
// although the file is something else. The header alone is not trusted: badly configured
// servers call every unknown file text/html.
func (d *Download) isWebPage(resp *http.Response) bool {
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if pageExts[strings.ToLower(filepath.Ext(d.opt.Path))] || resp.Header.Get("Content-Disposition") != "" ||
		!(strings.HasPrefix(ct, "text/html") || strings.HasPrefix(ct, "application/xhtml")) {
		return false
	}
	raw := resp.Body
	br := bufio.NewReaderSize(raw, 512)
	resp.Body = struct {
		io.Reader
		io.Closer
	}{br, raw}
	t := time.AfterFunc(readTimeout, func() { raw.Close() })
	head, _ := br.Peek(512)
	t.Stop()
	return strings.HasPrefix(http.DetectContentType(head), "text/html")
}

var crRe = regexp.MustCompile(`^bytes (\d+)-(\d+)/(\d+|\*)$`)

func parseContentRange(v string) (start, end, total int64, ok bool) {
	m := crRe.FindStringSubmatch(strings.TrimSpace(strings.ToLower(v)))
	if m == nil {
		return 0, 0, 0, false
	}
	start, _ = strconv.ParseInt(m[1], 10, 64)
	end, _ = strconv.ParseInt(m[2], 10, 64)
	total = -1
	if m[3] != "*" {
		total, _ = strconv.ParseInt(m[3], 10, 64)
	}
	if end < start || (total >= 0 && end >= total) {
		return 0, 0, 0, false
	}
	return start, end, total, true
}

// strongETag: If-Range only works with a strong ETag.
func strongETag(v string) string {
	if strings.HasPrefix(v, "W/") {
		return ""
	}
	return v
}

func (d *Download) setFatal(err error) {
	d.mu.Lock()
	if d.failErr == nil {
		d.failErr = err
	}
	d.mu.Unlock()
	d.cancel()
}

func (d *Download) fatal() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.failErr != nil
}

// watchdog closes a response that sends nothing for readTimeout.
func (d *Download) watchdog(resp *http.Response) io.Reader {
	return &idleReader{r: resp.Body, close: func() { resp.Body.Close() }}
}

type idleReader struct {
	r     io.Reader
	close func()
}

func (i *idleReader) Read(p []byte) (int, error) {
	t := time.AfterFunc(readTimeout, i.close)
	n, err := i.r.Read(p)
	if !t.Stop() && err != nil {
		err = errIdle
	}
	return n, err
}

func (d *Download) sleep(t time.Duration) bool {
	select {
	case <-time.After(t):
		return true
	case <-d.ctx.Done():
		return false
	}
}

func backoff(n int) time.Duration {
	t := time.Duration(n) * 2 * time.Second
	if t > 10*time.Second {
		t = 10 * time.Second
	}
	return t
}

// wait is the shared speed limit (a token bucket for all connections).
func (d *Download) wait(n int) {
	for {
		lim := d.limit.Load()
		if lim <= 0 || n <= 0 {
			return
		}
		d.limMu.Lock()
		now := time.Now()
		if d.limLast.IsZero() {
			d.limLast = now
		}
		d.tokens += now.Sub(d.limLast).Seconds() * float64(lim)
		d.limLast = now
		if burst := float64(lim) / 4; d.tokens > burst {
			d.tokens = burst
		}
		if d.tokens >= 0 {
			d.tokens -= float64(n) // pay for what was read; a debt is paid by waiting next time
			d.limMu.Unlock()
			return
		}
		need := -d.tokens / float64(lim)
		d.limMu.Unlock()
		if need > 0.25 {
			need = 0.25
		}
		if !d.sleep(time.Duration(need * float64(time.Second))) {
			return
		}
	}
}

// ---------------------------------------------------------------- progress, boost, state

func (d *Download) ticker(stop, done chan struct{}) {
	defer close(done)
	tk := time.NewTicker(stateInterval)
	defer tk.Stop()
	last := d.session.Load()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			now := d.session.Load()
			d.speed.Store(now - last)
			last = now
			d.saveState()
			d.autoBoost()
		}
	}
}

// autoBoost adds connections while that keeps making the download faster (the idea is
// Ghost Downloader's: compare the speed gain with the connection gain).
func (d *Download) autoBoost() {
	d.mu.Lock()
	if d.boostDone || !d.ranges || d.opt.MaxConns <= d.opt.Conns || d.active == 0 || d.limit.Load() > 0 {
		d.mu.Unlock()
		return
	}
	d.hist = append(d.hist, d.speed.Load())
	if len(d.hist) > 5 {
		d.hist = d.hist[1:]
	}
	if len(d.hist) < 5 {
		d.mu.Unlock()
		return
	}
	var sum float64
	for _, v := range d.hist {
		sum += float64(v)
	}
	avg := sum / float64(len(d.hist))
	if avg == 0 {
		d.mu.Unlock()
		return
	}
	for _, v := range d.hist {
		if diff := (float64(v) - avg) / avg; diff > 0.15 || diff < -0.15 {
			d.mu.Unlock()
			return // not steady yet
		}
	}
	if d.boostAt.IsZero() {
		d.boostBase, d.boostSpeed, d.boostAt = d.active, avg, time.Now()
		d.mu.Unlock()
		if n := d.spawn(boostStep); n == 0 {
			d.mu.Lock()
			d.boostDone = true
			d.mu.Unlock()
		} else {
			d.opt.Logf("auto boost: %d more connections", n)
		}
		return
	}
	if time.Since(d.boostAt) <= 5*time.Second {
		d.mu.Unlock()
		return
	}
	workers := float64(d.active-d.boostBase) / float64(d.boostBase)
	gain := (avg - d.boostSpeed) / d.boostSpeed
	if workers <= 0 || gain < 0.8*workers {
		d.boostDone = true
		d.opt.Logf("auto boost stopped at %d connections (%.0f%% more connections gave %.0f%% more speed)", d.active, workers*100, gain*100)
	} else {
		d.boostAt = time.Time{}
		d.hist = nil
	}
	d.mu.Unlock()
}

func (d *Download) saveState() {
	d.mu.Lock()
	if !d.ranges || d.total < 0 {
		d.mu.Unlock()
		return
	}
	st := state{URL: d.opt.URL, Total: d.total, ETag: d.etag, LastModified: d.lastMod}
	for _, s := range d.segs {
		if s.left() > 0 {
			st.Segs = append(st.Segs, [3]int64{s.Start, s.Pos, s.End})
		}
	}
	d.mu.Unlock()
	b, _ := json.Marshal(st)
	p := StatePath(d.opt.Path)
	tmp := p + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, p)
	}
}

// loadState restores the progress of an earlier session. The pieces already finished are
// represented by one finished piece so Stats().Done stays right.
func (d *Download) loadState() bool {
	b, err := os.ReadFile(StatePath(d.opt.Path))
	if err != nil {
		return false
	}
	var st state
	if json.Unmarshal(b, &st) != nil || st.Total <= 0 {
		return false
	}
	if fi, err := d.file.Stat(); err != nil || fi.Size() != st.Total {
		return false
	}
	var segs []*seg
	var missing int64
	sort.Slice(st.Segs, func(i, j int) bool { return st.Segs[i][0] < st.Segs[j][0] })
	for _, s := range st.Segs {
		if s[0] < 0 || s[1] < s[0] || s[2] >= st.Total || s[1] > s[2]+1 {
			return false
		}
		segs = append(segs, &seg{Start: s[1], Pos: s[1], End: s[2]}) // what was before Pos counts as finished below
		missing += s[2] - s[1] + 1
	}
	if done := st.Total - missing; done > 0 {
		// everything that is not in a piece is on disk already
		segs = append([]*seg{{Start: 0, Pos: done, End: done - 1}}, segs...)
	}
	d.mu.Lock()
	d.total, d.ranges, d.segs = st.Total, true, segs
	if st.URL == d.opt.URL {
		d.etag, d.lastMod = st.ETag, st.LastModified
	} // a new link (the old one expired): only the size has to match
	d.mu.Unlock()
	return true
}

// complete moves the finished file into place.
func (d *Download) complete() error {
	dst := d.opt.Path
	if _, err := os.Stat(dst); err == nil {
		dst = freeName(dst)
	}
	// an antivirus program may hold the file for a moment
	err := os.Rename(PartPath(d.opt.Path), dst)
	for i := 0; err != nil && i < 10 && d.sleep(500*time.Millisecond); i++ {
		err = os.Rename(PartPath(d.opt.Path), dst)
	}
	if err != nil {
		return &os.PathError{Op: "rename", Path: dst, Err: err}
	}
	os.Remove(StatePath(d.opt.Path)) // only now: without it a failed rename would mean starting over
	d.mu.Lock()
	d.finalPath = dst
	d.mu.Unlock()
	return nil
}

func freeName(p string) string {
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 1; i < 10000; i++ {
		c := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
	return base + fmt.Sprintf(" (%d)", time.Now().Unix()) + ext
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}

// Discard removes the working files of a download that is not running.
func Discard(path string) {
	os.Remove(PartPath(path))
	os.Remove(StatePath(path))
	os.Remove(StatePath(path) + ".tmp")
}
