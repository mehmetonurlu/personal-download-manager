package win

import (
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// The parts of reading the Windows proxy settings that need no Windows (see proxy_windows.go).

// proxyConfig is a manual proxy setting: the addresses by scheme ("" = every scheme) and the
// hosts that are reached directly.
type proxyConfig struct {
	servers map[string]*url.URL
	bypass  []string
}

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == ' ' || r == '\t' || r == '\r' || r == '\n' })
}

// parseProxyConfig reads Windows' ProxyServer ("host:port" or "http=a:80;https=b:81;socks=c:1080")
// and ProxyOverride ("*.corp.local;10.*;<local>") values.
func parseProxyConfig(server, bypass string) proxyConfig {
	c := proxyConfig{servers: map[string]*url.URL{}}
	for _, e := range splitList(server) {
		key, addr := "", e
		if k, a, ok := strings.Cut(e, "="); ok {
			key, addr = strings.ToLower(k), a
		}
		// "https=host:port" is the proxy FOR https addresses; the proxy itself speaks plain
		// http unless its address says something else.
		scheme, port := "http", "80"
		if key == "socks" {
			scheme, port = "socks5", "1080"
		}
		if s, a, ok := strings.Cut(addr, "://"); ok {
			addr = a
			switch s = strings.ToLower(s); s {
			case "https":
				scheme, port = "https", "443"
			case "socks", "socks4", "socks4a", "socks5", "socks5h":
				scheme, port = "socks5", "1080"
			}
		}
		u, err := url.Parse(scheme + "://" + strings.TrimRight(addr, "/"))
		if err != nil || u.Hostname() == "" {
			continue
		}
		if u.Port() == "" {
			u.Host = net.JoinHostPort(u.Hostname(), port)
		}
		if c.servers[key] == nil { // a list of alternatives: the first one
			c.servers[key] = &url.URL{Scheme: u.Scheme, User: u.User, Host: u.Host}
		}
	}
	c.bypass = splitList(strings.ToLower(bypass))
	return c
}

// forURL returns the proxy for u (nil = connect directly).
func (c proxyConfig) forURL(u *url.URL) *url.URL {
	if isLoopback(u.Hostname()) || c.bypassed(u) {
		return nil
	}
	for _, k := range []string{strings.ToLower(u.Scheme), "", "socks"} {
		if p := c.servers[k]; p != nil {
			return p
		}
	}
	return nil
}

func (c proxyConfig) bypassed(u *url.URL) bool {
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443", "ftp": "21"}[strings.ToLower(u.Scheme)]
	}
	for _, e := range c.bypass {
		if e == "<local>" {
			if !strings.ContainsAny(host, ".:") {
				return true
			}
			continue
		}
		if s, rest, ok := strings.Cut(e, "://"); ok {
			if s != strings.ToLower(u.Scheme) {
				continue
			}
			e = rest
		}
		e = strings.TrimRight(e, "/")
		if h, p, err := net.SplitHostPort(e); err == nil {
			if p != port {
				continue
			}
			e = h
		}
		e = strings.Trim(e, "[]")
		if strings.HasPrefix(e, ".") {
			e = "*" + e
		}
		if e != "" && wildcard(e, host) {
			return true
		}
	}
	return false
}

func wildcard(pattern, s string) bool {
	ok, err := regexp.MatchString("^"+strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")+"$", s)
	return err == nil && ok
}

func isLoopback(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// envProxy reports whether the user set the usual environment variables; they win.
func envProxy() bool {
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "http_proxy", "https_proxy"} {
		if os.Getenv(k) != "" {
			return true
		}
	}
	return false
}
