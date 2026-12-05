//go:build windows

// Command setup is the Hızlı İndir installer (HizliIndir-Kurulum.exe).
package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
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

	"hizliindir/internal/core"
	"hizliindir/internal/win"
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
)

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
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "HizliIndir")
}

func normalizeDir(d string) string {
	d = filepath.Clean(strings.TrimSpace(d))
	if !strings.EqualFold(filepath.Base(d), "HizliIndir") {
		d = filepath.Join(d, "HizliIndir")
	}
	return d
}

func main() {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		if win.MessageBox(0, "Hızlı İndir Kurulumu", "Kurulum için Microsoft Edge WebView2 gerekiyor (Windows 11'de hazır gelir, Windows 10'da çoğunlukla yüklüdür).\n\nİndirme sayfası açılsın mı? Yükledikten sonra kurulumu tekrar çalıştır.", win.MB_YESNO|win.MB_ICONWARNING) == win.IDYES {
			_ = win.ShellOpen(win.WebView2DownloadURL)
		}
		return
	}
	tmp, _ := os.MkdirTemp("", "hizliindir-setup")
	defer os.RemoveAll(tmp)

	w = webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  tmp,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: "Hızlı İndir Kurulumu", Width: uint(win.ScaleDPI(780)), Height: uint(win.ScaleDPI(540)), IconId: iconID, Center: true,
		},
	})
	if w == nil {
		win.MessageBox(0, "Hızlı İndir Kurulumu", "Kurulum penceresi açılamadı (WebView2 hatası).", win.MB_ICONERROR)
		return
	}
	hwnd = uintptr(w.Window())
	w.SetSize(win.ScaleDPI(780), win.ScaleDPI(540), webview2.HintFixed)
	win.SetTitleBarTheme(hwnd, true)

	var installing atomic.Bool // read by the window's close handler, written by the install goroutine
	webview2.CloseHandler = func() bool {
		if installing.Load() {
			return win.MessageBox(hwnd, "Hızlı İndir Kurulumu", "Kurulum sürüyor. Yine de kapatılsın mı?", win.MB_YESNO|win.MB_ICONWARNING) != win.IDYES
		}
		return false
	}

	w.Bind("setupInfo", func() map[string]interface{} {
		existing := win.InstalledDir() != ""
		return map[string]interface{}{"version": core.AppVersion, "dir": defaultDir(), "existing": existing}
	})
	w.Bind("pickDir", func(cur string) {
		go func() {
			p, err := win.PickFolder(hwnd, "Kurulum klasörünü seç", filepath.Dir(cur))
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
			cmd := exec.Command(filepath.Join(finalDir, "HizliIndir.exe"))
			cmd.Dir = finalDir
			_ = cmd.Start()
		}
		w.Terminate()
	})
	w.SetHtml(page)
	w.Run()
}

func step(id, text, state string) { js("logStep", id, text, state) }

func install(o options) (string, error) {
	dir := normalizeDir(o.Dir)
	if dir == "" || dir == "." {
		dir = defaultDir()
	}
	finalDir = dir
	js("setProgress", 2, "Hazırlanıyor…")

	// 1. stop a running copy
	step("stop", "Çalışan Hızlı İndir kapatılıyor", "run")
	if port := core.FindRunning(); port != 0 {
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
	win.KillRunning("HizliIndir.exe")
	step("stop", "Program kapalı", "ok")

	// 2. copy files
	step("files", "Dosyalar kopyalanıyor", "run")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("klasör oluşturulamadı: %v", err)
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
			return "", fmt.Errorf("%s yazılamadı: %v", f.Name, err)
		}
		done += int64(f.UncompressedSize64)
		js("setProgress", 5+float64(done)*45/float64(total), "Kopyalanıyor: "+filepath.Base(f.Name))
	}
	step("files", "Dosyalar kopyalandı", "ok")
	exe := filepath.Join(dir, "HizliIndir.exe")

	// 3. shortcuts & registration
	step("reg", "Kısayollar ve kayıtlar oluşturuluyor", "run")
	js("setProgress", 52, "Kısayollar oluşturuluyor…")
	_ = win.CreateShortcut(win.StartMenuShortcut(), exe, "", dir, "Videoları ve dosyaları hızlı indir")
	if o.Desktop {
		_ = win.CreateShortcut(win.DesktopShortcut(), exe, "", dir, "Videoları ve dosyaları hızlı indir")
	}
	_ = win.RegisterProtocol(exe)
	_ = win.SetAutostart(exe, o.Autostart)
	setAutostartSetting(o.Autostart)
	_ = win.WriteUninstallEntry(win.UninstallInfo{InstallDir: dir, Exe: exe, Version: core.AppVersion, SizeKB: dirSizeKB(dir)})
	step("reg", "Kısayollar ve kayıtlar hazır", "ok")
	js("setProgress", 58, "")

	// 4. extra components
	warn := ""
	if o.Components {
		comps := core.NewComponents(core.Tools{Dir: filepath.Join(dir, "tools")}, nil)
		missing := comps.Missing()
		for i, id := range missing {
			name := map[string]string{"ffmpeg": "FFmpeg", "deno": "Deno", "ytdlp": "yt-dlp", "aria2": "aria2"}[id]
			step("c_"+id, name+" indiriliyor", "run")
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
								js("setProgress", base+c.Progress*span/100, name+": "+c.Message)
							}
						}
					}
				}
			}()
			err := comps.Install(id)
			close(stop)
			if err != nil {
				step("c_"+id, name+" indirilemedi (program sonra tekrar dener)", "warn")
				warn = "Bazı bileşenler indirilemedi. Hızlı İndir açılınca otomatik tekrar deneyecek."
			} else {
				step("c_"+id, name+" kuruldu", "ok")
			}
		}
		_ = win.WriteUninstallEntry(win.UninstallInfo{InstallDir: dir, Exe: exe, Version: core.AppVersion, SizeKB: dirSizeKB(dir)})
	}
	js("setProgress", 100, "Tamamlandı")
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
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "HizliIndir")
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
