//go:build windows

// Command setup is the PDM installer (PDM-Setup.exe).
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"

	"pdm/internal/core"
	"pdm/internal/win"
)

//go:embed payload.zip
var payload []byte

//go:embed setup.html
var page string

const iconID = 2

func init() { runtime.LockOSThread() }

type options struct {
	Dir        string `json:"dir"`
	Desktop    bool   `json:"desktop"`
	Autostart  bool   `json:"autostart"`
	Components bool   `json:"components"`
}

var (
	w        webview2.WebView
	hwnd     uintptr
	busy     sync.Mutex
	finalDir string
	lang     string // "tr" or "en"

	// update mode: started by the app itself ("Restart and update"). Installs over the
	// current installation with its current options and starts the app again.
	updateMode bool
	updateDir  string
)

// parseArgs reads --update and --dir <folder>.
func parseArgs(args []string) {
	for i := 0; i < len(args); i++ {
		switch strings.ToLower(args[i]) {
		case "--update":
			updateMode = true
		case "--dir":
			if i+1 < len(args) {
				updateDir = args[i+1]
				i++
			}
		}
	}
}

// currentOptions are the options of the existing installation (for update mode).
func currentOptions() options {
	dir := updateDir
	if strings.TrimSpace(dir) == "" {
		dir = defaultDir()
	}
	o := options{Dir: dir}
	if _, err := os.Stat(win.DesktopShortcut()); err == nil {
		o.Desktop = true
	}
	if b, err := os.ReadFile(filepath.Join(core.DefaultDataDir(), "settings.json")); err == nil {
		var s struct {
			StartWithWindows bool `json:"startWithWindows"`
		}
		if json.Unmarshal(b, &s) == nil {
			o.Autostart = s.StartWithWindows
		}
	}
	return o
}

func js(f string, args ...interface{}) {
	parts := make([]string, len(args))
	for i, a := range args {
		b, _ := json.Marshal(a)
		parts[i] = string(b)
	}
	code := f + "(" + strings.Join(parts, ",") + ")"
	w.Dispatch(func() { w.Eval(code) })
}

func defaultDir() string {
	if d := win.InstalledDir(); d != "" {
		return d
	}
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "PDM")
}

func normalizeDir(d string) string {
	d = filepath.Clean(strings.TrimSpace(d))
	if !strings.EqualFold(filepath.Base(d), "PDM") {
		d = filepath.Join(d, "PDM")
	}
	return d
}

func main() {
	core.SystemProxy = win.SystemProxy
	core.SystemLang = win.SystemLang
	lang = core.SavedLang(core.DefaultDataDir())
	win.Tr = tr

	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		if win.MessageBox(0, tr("PDM Setup"), tr("Setup needs Microsoft Edge WebView2 (built into Windows 11 and usually installed on Windows 10).\n\nOpen its download page? Run this setup again after installing it."), win.MB_YESNO|win.MB_ICONWARNING) == win.IDYES {
			_ = win.ShellOpen(win.WebView2DownloadURL)
		}
		return
	}
	parseArgs(os.Args[1:])
	tmp, _ := os.MkdirTemp("", "pdm-setup")
	defer os.RemoveAll(tmp)

	title := tr("PDM Setup")
	if updateMode {
		title = tr("Updating PDM")
	}
	w = webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  tmp,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: title, Width: uint(win.ScaleDPI(780)), Height: uint(win.ScaleDPI(540)), IconId: iconID, Center: true,
		},
	})
	if w == nil {
		win.MessageBox(0, tr("PDM Setup"), tr("The setup window could not be opened (WebView2 error)."), win.MB_ICONERROR)
		return
	}
	hwnd = uintptr(w.Window())
	w.SetSize(win.ScaleDPI(780), win.ScaleDPI(540), webview2.HintFixed)
	win.SetTitleBarTheme(hwnd, true)

	var installing atomic.Bool // read by the window's close handler, written by the install goroutine
	webview2.CloseHandler = func() bool {
		if installing.Load() {
			stay := win.MessageBox(hwnd, tr("PDM Setup"), tr("Setup is still running. Close it anyway?"), win.MB_YESNO|win.MB_ICONWARNING) != win.IDYES
			// the message box ran a message loop of its own, which drops the signal for what was
			// dispatched meanwhile (the end of the installation!): send it again
			w.Dispatch(func() {})
			return stay
		}
		return false
	}

	w.Bind("setupInfo", func() map[string]interface{} {
		legacy := win.LegacyInstalled()
		existing := win.InstalledDir() != "" || legacy
		info := map[string]interface{}{"version": core.AppVersion, "dir": defaultDir(), "existing": existing, "legacy": legacy}
		if updateMode {
			info["auto"] = currentOptions() // the page starts installing by itself
		}
		return info
	})
	w.Bind("pickDir", func(cur string) {
		go func() {
			p, err := win.PickFolder(hwnd, tr("Select the install folder"), filepath.Dir(cur))
			if err != nil || p == "" {
				return
			}
			js("onPicked", normalizeDir(p))
		}()
	})
	w.Bind("install", func(o options) {
		if !busy.TryLock() {
			return
		}
		installing.Store(true)
		go func() {
			defer busy.Unlock()
			warn, err := install(o)
			installing.Store(false)
			if err != nil {
				js("installFailed", err.Error())
				return
			}
			js("installDone", warn)
		}()
	})
	w.Bind("finishSetup", func(launch bool) {
		if launch && finalDir != "" {
			var args []string
			if updateMode {
				args = append(args, "--updated") // the app says "PDM was updated" once
			}
			cmd := exec.Command(filepath.Join(finalDir, "PDM.exe"), args...)
			cmd.Dir = finalDir
			_ = cmd.Start()
		}
		w.Terminate()
	})
	// the page reads its language from here, before it shows anything
	w.SetHtml(strings.Replace(page, `<html lang="en">`, `<html lang="`+lang+`">`, 1))
	w.Run()
}

// tr translates into the language chosen in an existing installation, else that of Windows.
func tr(en string, args ...any) string { return core.Tr(lang, en, args...) }

// trMessage translates a component's progress ("Downloading… 5 MB / 80 MB").
func trMessage(s string) string {
	head, rest, _ := strings.Cut(s, " ")
	return strings.TrimSpace(core.Tr(lang, head, noArgs...) + " " + rest)
}

var noArgs []any // the text is no format string

func step(id, text, state string) { js("logStep", id, text, state) }

func install(o options) (string, error) {
	dir := normalizeDir(o.Dir)
	if dir == "" || dir == "." {
		dir = defaultDir()
	}
	finalDir = dir
	js("setProgress", 2, tr("Preparing…"))

	// 1. stop a running copy
	step("stop", tr("Closing the running app"), "run")
	if updateMode {
		// the app closes itself after starting us: give it time to stop the downloads and
		// save the list before anything is forced
		js("setProgress", 2, tr("Waiting for PDM to close…"))
		for i := 0; i < 60 && core.FindRunningOf(core.AppID) != 0; i++ {
			time.Sleep(500 * time.Millisecond)
		}
		time.Sleep(1500 * time.Millisecond) // the last steps after the server stops
	}
	if port := core.FindRunningOf(core.AppID, core.LegacyAppID); port != 0 {
		// ask nicely first so the download list is saved; the key is needed since 1.0.4,
		// a plain request is for older versions
		if core.PostLocal(port, "/api/quit", map[string]string{}) != nil {
			cl := &http.Client{Timeout: 2 * time.Second}
			if resp, err := cl.Post(fmt.Sprintf("http://127.0.0.1:%d/api/quit", port), "application/json", strings.NewReader("{}")); err == nil {
				resp.Body.Close()
			}
		}
		time.Sleep(1500 * time.Millisecond)
	}
	win.KillRunning("PDM.exe")
	win.RemoveLegacy() // the same program under its old name (Hızlı İndir)
	step("stop", tr("App closed"), "ok")

	// 2. copy files
	step("files", tr("Copying files"), "run")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errors.New(tr("could not create the folder: %v", err))
	}
	zr, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return "", err
	}
	var total, done int64
	for _, f := range zr.File {
		total += int64(f.UncompressedSize64)
	}
	for _, f := range zr.File {
		target := filepath.Join(dir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(target, dir+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0o755)
			continue
		}
		if f.Name == "tools/yt-dlp.exe" {
			if _, err := os.Stat(target); err == nil {
				// keep the copy the app keeps up to date itself
				done += int64(f.UncompressedSize64)
				continue
			}
		}
		os.MkdirAll(filepath.Dir(target), 0o755)
		if err := extract(f, target); err != nil {
			return "", errors.New(tr("could not write %s: %v", f.Name, err))
		}
		done += int64(f.UncompressedSize64)
		js("setProgress", 5+float64(done)*45/float64(total), tr("Copying: %s", filepath.Base(f.Name)))
	}
	step("files", tr("Files copied"), "ok")
	exe := filepath.Join(dir, "PDM.exe")

	// 3. shortcuts & registration
	step("reg", tr("Creating shortcuts and registry entries"), "run")
	js("setProgress", 52, tr("Creating shortcuts…"))
	_ = win.CreateShortcut(win.StartMenuShortcut(), exe, "", dir, tr("Download videos and files fast"))
	if o.Desktop {
		_ = win.CreateShortcut(win.DesktopShortcut(), exe, "", dir, tr("Download videos and files fast"))
	}
	_ = win.RegisterProtocol(exe)
	_ = win.SetAutostart(exe, o.Autostart)
	setAutostartSetting(o.Autostart)
	_ = win.WriteUninstallEntry(win.UninstallInfo{InstallDir: dir, Exe: exe, Version: core.AppVersion, SizeKB: dirSizeKB(dir)})
	step("reg", tr("Shortcuts and registry entries ready"), "ok")
	js("setProgress", 58, "")

	// 4. extra components
	warn := ""
	if o.Components {
		comps := core.NewComponents(core.Tools{Dir: filepath.Join(dir, "tools")}, nil)
		missing := comps.Missing()
		for i, id := range missing {
			name := map[string]string{"ffmpeg": "FFmpeg", "deno": "Deno", "ytdlp": "yt-dlp", "aria2": "aria2"}[id]
			step("c_"+id, tr("%s downloading", name), "run")
			base := 58 + float64(i)*40/float64(len(missing))
			span := 40 / float64(len(missing))
			stop := make(chan struct{})
			go func() {
				for {
					select {
					case <-stop:
						return
					case <-time.After(400 * time.Millisecond):
						for _, c := range comps.List() {
							if c.ID == id && c.Busy {
								js("setProgress", base+c.Progress*span/100, name+": "+trMessage(c.Message))
							}
						}
					}
				}
			}()
			err := comps.Install(id)
			close(stop)
			if err != nil {
				step("c_"+id, tr("%s could not be downloaded (the app will try again later)", name), "warn")
				warn = tr("Some components could not be downloaded. PDM will try again automatically.")
			} else {
				step("c_"+id, tr("%s installed", name), "ok")
			}
		}
		_ = win.WriteUninstallEntry(win.UninstallInfo{InstallDir: dir, Exe: exe, Version: core.AppVersion, SizeKB: dirSizeKB(dir)})
	}
	js("setProgress", 100, tr("Done"))
	return warn, nil
}

func extract(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	tmp := target + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	if _, err := os.Stat(target); err == nil {
		old := target + ".old"
		os.Remove(old)
		if err := os.Rename(target, old); err != nil {
			os.Remove(tmp)
			return err
		}
		defer os.Remove(old)
	}
	return os.Rename(tmp, target)
}

func dirSizeKB(dir string) uint32 {
	var n int64
	filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			n += info.Size()
		}
		return nil
	})
	return uint32(n / 1024)
}

// setAutostartSetting keeps the app's own "start with Windows" switch in sync.
func setAutostartSetting(on bool) {
	dir := core.DefaultDataDir()
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "settings.json")
	m := map[string]interface{}{}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	m["startWithWindows"] = on
	b, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}
