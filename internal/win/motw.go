package win

import (
	"net/url"
	"strings"
)

// zoneIdentifier is the content of the ":Zone.Identifier" stream browsers attach to downloads.
// Addresses are written without credentials, query and fragment: they can hold secrets.
func zoneIdentifier(hostURL, referrer string) string {
	var b strings.Builder
	b.WriteString("[ZoneTransfer]\r\nZoneId=3\r\n")
	if u := cleanURL(referrer); u != "" {
		b.WriteString("ReferrerUrl=" + u + "\r\n")
	}
	if u := cleanURL(hostURL); u != "" {
		b.WriteString("HostUrl=" + u + "\r\n")
	}
	return b.String()
}

func cleanURL(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Host == "" {
		return ""
	}
	switch u.Scheme {
	case "http", "https", "ftp":
	default:
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String()
}
