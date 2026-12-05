// Package hizliindir embeds the user interface and the browser extension.
package hizliindir

import (
	"embed"
	"io/fs"
)

//go:embed ui
var uiFS embed.FS

//go:embed all:extension
var extFS embed.FS

func UI() fs.FS        { f, _ := fs.Sub(uiFS, "ui"); return f }
func Extension() fs.FS { f, _ := fs.Sub(extFS, "extension"); return f }
