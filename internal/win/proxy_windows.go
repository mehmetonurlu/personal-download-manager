//go:build windows

package win

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winhttp                                = windows.NewLazySystemDLL("winhttp.dll")
	pWinHttpOpen                           = winhttp.NewProc("WinHttpOpen")
	pWinHttpSetTimeouts                    = winhttp.NewProc("WinHttpSetTimeouts")
	pWinHttpGetProxyForUrl                 = winhttp.NewProc("WinHttpGetProxyForUrl")
	pWinHttpGetIEProxyConfigForCurrentUser = winhttp.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	pGlobalFree                            = kernel32.NewProc("GlobalFree")
)

// WINHTTP_CURRENT_USER_IE_PROXY_CONFIG
type ieProxyConfig struct {
	autoDetect            int32
	pacURL, proxy, bypass *uint16
}

// WINHTTP_AUTOPROXY_OPTIONS
type autoProxyOptions struct {
	flags, detectFlags uint32
	pacURL             *uint16
	reserved           uintptr
	reserved2          uint32
	autoLogon          int32
}

// WINHTTP_PROXY_INFO
type winhttpProxyInfo struct {
	accessType    uint32
	proxy, bypass *uint16
}

// takeString copies a string WinHTTP allocated and frees it.
func takeString(p *uint16) string {
	if p == nil {
		return ""
	}
	defer pGlobalFree.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p)
}

type systemProxy struct {
	autoDetect bool
	pacURL     string
	manual     proxyConfig
}

// pacWait is how long a request waits for the proxy script (or its detection) at most.
const pacWait = 3 * time.Second

var sysProxy struct {
	sync.Mutex
	cfg     systemProxy
	readAt  time.Time
	session uintptr
	auto    map[string]*autoResult // by settings, scheme and host
	noWait  time.Time              // the last lookup was slow: until then others don't wait
}

type autoResult struct {
	done  chan struct{}
	until time.Time // zero while the lookup runs
	proxy *url.URL
	ok    bool // false: no script; the manual setting applies
}

// SystemProxy returns the proxy Windows is set up to use for u (nil = none): the proxy
// environment variables if there are any, else the proxy script (PAC / "Automatically detect
// settings"), else the manual proxy.
func SystemProxy(u *url.URL) (*url.URL, error) {
	if u == nil || isLoopback(u.Hostname()) {
		return nil, nil
	}
	if envProxy() {
		return http.ProxyFromEnvironment(&http.Request{URL: u})
	}
	cfg := readSystemProxy()
	if cfg.autoDetect || cfg.pacURL != "" {
		if p, ok := autoProxy(cfg, u); ok {
			return p, nil
		}
	}
	return cfg.manual.forURL(u), nil
}

// readSystemProxy reads the settings again after a few seconds, so a change applies without
// restarting PDM.
func readSystemProxy() systemProxy {
	s := &sysProxy
	s.Lock()
	defer s.Unlock()
	if time.Since(s.readAt) < 10*time.Second {
		return s.cfg
	}
	s.readAt = time.Now()
	s.cfg = systemProxy{}
	if pWinHttpGetIEProxyConfigForCurrentUser.Find() != nil {
		return s.cfg
	}
	var c ieProxyConfig
	if r, _, _ := pWinHttpGetIEProxyConfigForCurrentUser.Call(uintptr(unsafe.Pointer(&c))); r != 0 {
		s.cfg.autoDetect = c.autoDetect != 0
		s.cfg.pacURL = takeString(c.pacURL)
		proxy, bypass := takeString(c.proxy), takeString(c.bypass)
		s.cfg.manual = parseProxyConfig(proxy, bypass)
	}
	return s.cfg
}

// autoProxy asks the proxy script. Windows downloads and runs it, which can take long when
// the network is bad (or, with automatic detection, when there is no script at all): the
// lookup runs beside the request, and its answer is kept for a few minutes.
func autoProxy(cfg systemProxy, u *url.URL) (*url.URL, bool) {
	set := cfg.pacURL
	if cfg.autoDetect {
		set += "|auto"
	}
	key := set + "|" + strings.ToLower(u.Scheme+"://"+u.Host)
	s := &sysProxy
	s.Lock()
	if s.auto == nil || len(s.auto) > 500 {
		s.auto = map[string]*autoResult{}
	}
	now := time.Now()
	if r := s.auto[set]; r != nil && now.Before(r.until) { // there is no script
		s.Unlock()
		return nil, false
	}
	r := s.auto[key]
	if r == nil || (!r.until.IsZero() && now.After(r.until)) {
		r = &autoResult{done: make(chan struct{})}
		s.auto[key] = r
		// the script sees the address without credentials, path and query, like in browsers
		go lookupAuto(cfg, set, (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/"}).String(), u, r)
	}
	wait := pacWait
	if now.Before(s.noWait) {
		wait = 0
	}
	s.Unlock()
	select {
	case <-r.done:
		return r.proxy, r.ok
	case <-time.After(wait):
	}
	s.Lock()
	if wait > 0 {
		s.noWait = time.Now().Add(time.Minute)
	}
	s.Unlock()
	return nil, false
}

func lookupAuto(cfg systemProxy, set, addr string, u *url.URL, r *autoResult) {
	const (
		autoDetect, configURL       = 1, 2
		detectDHCP, detectDNS       = 1, 2
		namedProxy                  = 3
		errLoginFailure             = 12015
		errAutodetectFailed         = 12180
		errUnableToDownloadPAC      = 12167
		errAutoProxyServiceDisabled = 12178
	)
	s := &sysProxy
	s.Lock()
	if s.session == 0 {
		// kept for the life of the process: Windows remembers the script per session
		s.session, _, _ = pWinHttpOpen.Call(uintptr(unsafe.Pointer(u16ptr("PDM"))), 1 /*NO_PROXY*/, 0, 0, 0)
		if s.session != 0 {
			pWinHttpSetTimeouts.Call(s.session, 5000, 5000, 5000, 5000)
		}
	}
	session := s.session
	s.Unlock()

	var opt autoProxyOptions
	if cfg.autoDetect {
		opt.flags |= autoDetect
		opt.detectFlags = detectDHCP | detectDNS
	}
	if cfg.pacURL != "" {
		opt.flags |= configURL
		opt.pacURL = u16ptr(cfg.pacURL)
	}
	var info winhttpProxyInfo
	var code syscall.Errno
	ok := false
	for opt.autoLogon = 0; session != 0 && opt.autoLogon < 2; opt.autoLogon++ {
		ret, _, err := pWinHttpGetProxyForUrl.Call(session, uintptr(unsafe.Pointer(u16ptr(addr))), uintptr(unsafe.Pointer(&opt)), uintptr(unsafe.Pointer(&info)))
		if ok = ret != 0; ok {
			break
		}
		if code, _ = err.(syscall.Errno); code != errLoginFailure {
			break
		}
	}
	var proxy *url.URL
	if ok {
		list, bypass := takeString(info.proxy), takeString(info.bypass)
		if info.accessType == namedProxy {
			proxy = parseProxyConfig(list, bypass).forURL(u)
		}
	}
	s.Lock()
	r.proxy, r.ok = proxy, ok
	r.until = time.Now().Add(5 * time.Minute)
	if !ok && (code == errAutodetectFailed || code == errUnableToDownloadPAC || code == errAutoProxyServiceDisabled) {
		// the same for every address (the usual case at home, where detection is on by default)
		s.auto[set] = &autoResult{until: time.Now().Add(10 * time.Minute)}
	}
	s.Unlock()
	close(r.done)
}

func u16ptr(s string) *uint16 { return u(s) } // for functions where u is a URL
