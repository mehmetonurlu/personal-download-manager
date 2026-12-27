// Command devserver runs the download engine and the UI without the Windows
// window, so the interface can be developed in any browser:
//
//	go run ./cmd/devserver     →  open http://127.0.0.1:41730
//
// Files in ui/ are read from disk, so a page refresh shows your changes.
// yt-dlp / aria2 are taken from HZ_TOOLS (default: dev/tools).
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"pdm/internal/core"
)

type stub struct{ downloads string }

func (s stub) PickFolder(start string) (string, error) { return s.downloads, nil }
func (stub) OpenPath(p string) error                   { log.Println("open:", p); return nil }
func (stub) RevealPath(p string) error                 { log.Println("show in folder:", p); return nil }
func (stub) Browsers() []core.BrowserInfo {
	return []core.BrowserInfo{
		{ID: "chrome", Name: "Google Chrome", Installed: true, Supported: true},
		{ID: "edge", Name: "Microsoft Edge", Installed: true, Supported: true},
		{ID: "brave", Name: "Brave", Installed: true, Supported: true},
		{ID: "opera", Name: "Opera", Supported: true},
		{ID: "firefox", Name: "Mozilla Firefox", Installed: true, Supported: true, Store: true, Note: "The Firefox extension is not on Mozilla's add-on site yet"},
	}
}
func (stub) InstallExtension(id, dir string) (string, error) { return id + "://extensions", nil }
func (stub) ShowWindow()                                     { log.Println("show window") }
func (stub) Notify(t, m string)                              { log.Println("notification:", t, m) }
func (stub) SetAutostart(on bool) error                      { return nil }
func (stub) OpenInPlayer(u string) error                     { log.Println("player:", u); return nil }
func (stub) SetTorrentHandler(on bool) error                 { return nil }
func (stub) Power(a string) error                            { log.Println("power:", a); return nil }
func (stub) Quit()                                           { os.Exit(0) }

func main() {
	root, _ := os.Getwd()
	tmp := os.TempDir()
	data := envOr("HZ_DATA", filepath.Join(tmp, "pdm-dev-data"))
	downloads := envOr("HZ_DOWNLOADS", filepath.Join(tmp, "pdm-downloads"))
	tools := core.Tools{Dir: envOr("HZ_TOOLS", filepath.Join(root, "dev", "tools"))}
	p := stub{downloads: downloads}
	m := core.NewManager(data, tools, downloads, p)
	go m.Components().Refresh()
	m.Start()
	l, port, err := core.Listen()
	if err != nil {
		log.Fatal(err)
	}
	s := &core.Server{M: m, Platform: p, UI: os.DirFS(filepath.Join(root, "ui")), Ext: os.DirFS(filepath.Join(root, "extension")), DataDir: data, Port: port, Key: core.ExtKey(data)}
	fmt.Printf("UI: http://127.0.0.1:%d/\nTools: %s\nDownloads: %s\n", port, tools.Dir, downloads)
	log.Fatal(s.Serve(l))
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
