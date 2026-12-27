package core

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Everything PDM fetches itself goes through ProxyFor; yt-dlp and aria2 get the same proxy on
// their command line. Torrents always connect directly.

type proxyChoice struct {
	mode string // system | none | manual
	url  *url.URL
}

var proxyNow atomic.Pointer[proxyChoice]

// ParseProxy checks a proxy address typed by the user ("host:port" means http).
func ParseProxy(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if s != "" && !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("Enter the proxy as http://address:port or socks5://address:port.")
	}
	switch u.Scheme = strings.ToLower(u.Scheme); u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("Enter the proxy as http://address:port or socks5://address:port.")
	}
	return &url.URL{Scheme: u.Scheme, User: u.User, Host: u.Host}, nil
}

func applyProxy(s Settings) {
	c := &proxyChoice{mode: s.ProxyMode}
	if s.ProxyMode == "manual" {
		c.url, _ = ParseProxy(s.ProxyURL)
	}
	proxyNow.Store(c)
	// idle connections still go through the old proxy
	plainTransport.CloseIdleConnections()
}

// ProxyFor is the http.Transport.Proxy of all of PDM's own requests.
func ProxyFor(r *http.Request) (*url.URL, error) { return proxyForURL(r.URL) }

func proxyForURL(u *url.URL) (*url.URL, error) {
	h := u.Hostname()
	if ip := net.ParseIP(h); h == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil, nil
	}
	c := proxyNow.Load()
	switch {
	case c == nil || c.mode == "system" || c.mode == "":
		return SystemProxy(u)
	case c.mode == "none":
		return nil, nil
	case c.url == nil:
		return nil, errors.New("the proxy address in Preferences is not valid")
	}
	return c.url, nil
}

// childProxy is the proxy for yt-dlp / aria2 fetching rawURL. set=false: let the program decide.
func childProxy(rawURL string) (proxy string, set bool) {
	c := proxyNow.Load()
	if c != nil && c.mode == "none" {
		return "", true
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}
	if p, err := proxyForURL(u); err == nil && p != nil {
		return p.String(), true
	}
	return "", false
}

func isSocks(proxy string) bool { return strings.HasPrefix(proxy, "socks") }

var plainTransport = &http.Transport{
	Proxy:                 ProxyFor,
	DialContext:           (&net.Dialer{Timeout: 20 * time.Second}).DialContext,
	ForceAttemptHTTP2:     true,
	ResponseHeaderTimeout: 30 * time.Second,
	TLSHandshakeTimeout:   20 * time.Second,
	IdleConnTimeout:       60 * time.Second,
}

// plainClient is for short questions (what is behind this link?, a .torrent file…).
var plainClient = &http.Client{Transport: plainTransport}
