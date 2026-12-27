package win

import (
	_ "embed"
	"encoding/base64"
	"strings"
	"unicode/utf16"
)

//go:embed extauto.ps1
var extAutoScript string

// encodePS turns a script into PowerShell's -EncodedCommand form (UTF-16LE, base64).
func encodePS(script string) string {
	enc := utf16.Encode([]rune(script))
	b := make([]byte, len(enc)*2)
	for i, v := range enc {
		b[i*2] = byte(v)
		b[i*2+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// compactPS removes comment lines, indentation and empty lines: a command line can hold
// 32767 characters, and encoding makes the script 2.7 times longer.
func compactPS(script string) string {
	var out []string
	for _, l := range strings.Split(script, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") && !strings.HasPrefix(l, "//") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
