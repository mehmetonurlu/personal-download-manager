//go:build windows

// Command HizliIndir is the Windows desktop application.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"

	"hizliindir"
	"hizliindir/internal/core"
	"hizliindir/internal/win"
)

const iconID = 2

func init() { runtime.LockOSThread() }

type platform struct {
	w          webview2.WebView
	hwnd       uintptr
	tray       *win.Tray
	exe        string
	url        string
	m          *core.Manager
	quitting   atomic.Bool
	checking   atomic.Bool
	srv        *core.Server
	clipMu     sync.Mutex
	clipURL    string    // link of the last clipboard notification
	clipAt     time.Time // when it was shown
	started    time.Time
	relaunched bool        // this copy was started by relaunch()
	crashes    []time.Time // renderer crashes, for the restart decision
}

func (p *platform) PickFolder(start string) (string, error) {
	path, err := win.PickFolder(p.hwnd, "İndirme klasörünü seç", start)
	if err == win.ErrCancelled {
		return "", nil
	}
	return path, err
}

func (p *platform) OpenPath(path string) error { return win.ShellOpen(path) }

func (p *platform) RevealPath(path string) error {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		return win.ShellOpen(path)
	}
	return win.Reveal(path)
}

func (p *platform) Browsers() []core.BrowserInfo { return win.Browsers() }

func (p *platform) InstallExtension(id, dir string) (string, error) {
	page, _ := win.OpenExtensionsPage(id)
	return page, nil
}

var _ core.ExtAutoInstaller = (*platform)(nil)

// AutoInstallExtension loads the unpacked extension into the browser by clicking through
// its extensions page (see win.AutoInstallExtension).
func (p *platform) AutoInstallExtension(id, dir string, step func(string)) error {
	return win.AutoInstallExtension(id, dir, step)
}

func (p *platform) ShowWindow() {
	if p.w == nil {
		return
	}
	p.w.Dispatch(p.show)
}

// show brings the window up. Must run on the UI thread.
func (p *platform) show() {
	p.w.SetVisible(true)
	win.ShowAndFocus(p.hwnd)
	p.w.SetVisible(true) // again after the window really is visible: resizes and repaints
	go p.checkAlive()
}

// hide sends the window to the tray. Must run on the UI thread.
func (p *platform) hide() {
	win.Hide(p.hwnd)
	p.w.SetVisible(false) // stop rendering while hidden
}

// checkAlive makes sure the interface really loaded after the window was shown.
// If the page never connects (white window), it reloads it and, as a last resort,
// restarts the program.
func (p *platform) checkAlive() {
	if !p.checking.CompareAndSwap(false, true) {
		return
	}
	defer p.checking.Store(false)
	wait := func(d time.Duration) bool {
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
			if p.m.UIConnected() {
				return true
			}
		}
		return p.m.UIConnected()
	}
	if wait(6 * time.Second) {
		return
	}
	log.Print("arayüz bağlanmadı, sayfa yeniden yükleniyor")
	p.w.Dispatch(func() { p.w.Navigate(p.url) })
	if wait(15 * time.Second) {
		return
	}
	// Right after start WebView2 can simply be slow (cold start on a busy PC): never restart then.
	if time.Since(p.started) < 90*time.Second {
		return
	}
	log.Print("arayüz hâlâ yok, program yeniden başlatılıyor")
	p.relaunch()
}

// onProcessFailed reacts to WebView2 crashes (runs on the UI thread).
func (p *platform) onProcessFailed(kind int) {
	switch kind {
	case edge.ProcessFailedBrowserExited:
		go p.relaunch()
	case edge.ProcessFailedRenderExited, edge.ProcessFailedRenderUnresponsive, edge.ProcessFailedFrameRenderExited:
		now := time.Now()
		recent := p.crashes[:0]
		for _, t := range p.crashes {
			if now.Sub(t) < time.Minute {
				recent = append(recent, t)
			}
		}
		p.crashes = append(recent, now)
		if len(p.crashes) >= 3 {
			go p.relaunch()
			return
		}
		p.w.Navigate(p.url)
	}
}

// relaunch starts a fresh copy of the program and exits this one.
// Running downloads are stopped and resume in the new copy.
func (p *platform) relaunch() {
	if p.relaunched && time.Since(p.started) < 60*time.Second {
		return // this copy was itself just restarted: don't loop
	}
	if !p.quitting.CompareAndSwap(false, true) {
		return
	}
	args := []string{"--relaunch"}
	if p.w == nil || !win.IsVisible(p.hwnd) {
		args = append(args, "--tray")
	}
	p.m.StopAll()
	if p.tray != nil {
		p.tray.Remove()
	}
	if srvShutdown != nil {
		srvShutdown()
	}
	cmd := exec.Command(p.exe, args...)
	_ = cmd.Start()
	os.Exit(0)
}

var srvShutdown func()

func (p *platform) Notify(title, msg string) {
	p.clipMu.Lock()
	p.clipURL = "" // a click on this notification just opens the window
	p.clipMu.Unlock()
	p.tray.Balloon(title, msg)
}

func (p *platform) Power(action string) error { return win.Power(action) }

// onClipboard asks whether a freshly copied link should be downloaded.
func (p *platform) onClipboard(text string) {
	if p.srv == nil || (p.hwnd != 0 && win.IsForeground(p.hwnd)) {
		return // copied inside Hızlı İndir itself
	}
	u, ok := core.LooksDownloadable(text)
	if !ok || !p.srv.Clipboard(u) {
		return
	}
	p.clipMu.Lock()
	p.clipURL, p.clipAt = u, time.Now()
	p.clipMu.Unlock()
	p.tray.Balloon("Bu bağlantıyı indireyim mi?", u+"\nİndirmek için bu bildirime tıkla.")
	p.m.Broker.Publish("clipboard", map[string]string{"url": u})
}

// onBalloonClick opens the "Yeni indirme" dialog for a clipboard link, or just the window.
func (p *platform) onBalloonClick() {
	p.clipMu.Lock()
	u := p.clipURL
	fresh := time.Since(p.clipAt) < 2*time.Minute
	p.clipURL = ""
	p.clipMu.Unlock()
	p.show()
	if u != "" && fresh {
		go p.srv.OpenAdd(u)
	}
}

func (p *platform) SetAutostart(on bool) error { return win.SetAutostart(p.exe, on) }

func (p *platform) OpenInPlayer(url string) error { return win.OpenInPlayer(url) }

func (p *platform) SetTorrentHandler(on bool) error { return win.SetTorrentHandler(p.exe, on) }

func (p *platform) Quit() {
	p.quitting.Store(true)
	if p.w != nil {
		p.w.Dispatch(func() { p.w.Destroy() })
	}
}

func hasArg(args []string, a string) bool {
	for _, x := range args {
		if strings.EqualFold(x, a) {
			return true
		}
	}
	return false
}

func dataDir() string { return core.DefaultDataDir() }

func main() {
	args := os.Args[1:]
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)

	if hasArg(args, "--uninstall") {
		uninstall(exe, hasArg(args, "--quiet"))
		return
	}

	// Single instance: hand our arguments to the running copy.
	if port := core.FindRunning(); port != 0 {
		_ = core.ForwardArgs(port, args)
		return
	}
	locked := win.SingleInstanceLock("Local\\HizliIndirApp")
	if !locked && hasArg(args, "--relaunch") {
		// the old copy is still shutting down: wait for it
		for i := 0; i < 60 && !locked; i++ {
			time.Sleep(250 * time.Millisecond)
			locked = win.SingleInstanceLock("Local\\HizliIndirApp")
		}
	}
	if !locked {
		// another copy is starting right now: wait for it, then forward
		for i := 0; i < 40; i++ {
			time.Sleep(250 * time.Millisecond)
			if port := core.FindRunning(); port != 0 {
				_ = core.ForwardArgs(port, args)
				return
			}
		}
		return
	}

	data := dataDir()
	downloads := win.KnownFolder(windows.FOLDERID_Downloads)
	if downloads == "" {
		home, _ := os.UserHomeDir()
		downloads = filepath.Join(home, "Downloads")
	}
	tools := core.Tools{Dir: filepath.Join(exeDir, "tools")}
	p := &platform{exe: exe, started: time.Now(), relaunched: hasArg(args, "--relaunch")}
	m := core.NewManager(data, tools, downloads, p)
	p.m = m

	l, port, err := core.Listen()
	if err != nil {
		win.MessageBox(0, "Hızlı İndir", "Program başlatılamadı: yerel bağlantı noktası açılamadı.\n\n"+err.Error(), win.MB_ICONERROR)
		return
	}
	key := core.ExtKey(data)
	srv := &core.Server{M: m, Platform: p, UI: hizliindir.UI(), Ext: hizliindir.Extension(), DataDir: data, Port: port, Key: key}
	p.srv = srv
	go srv.Serve(l)
	srvShutdown = srv.Shutdown
	p.url = fmt.Sprintf("http://127.0.0.1:%d/", port)
	go refreshExtensions(data, key)
	// magnet links / .torrent files open here (can be switched off in Tercihler)
	go func() { _ = win.SetTorrentHandler(exe, m.Settings().TorrentHandler) }()

	// window
	sw, sh := win.ScreenSize()
	ww, wh := win.ScaleDPI(1220), win.ScaleDPI(790)
	if ww > sw*92/100 {
		ww = sw * 92 / 100
	}
	if wh > sh*88/100 {
		wh = sh * 88 / 100
	}
	startHidden := hasArg(args, "--tray")
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(data, "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: "Hızlı İndir", Width: uint(ww), Height: uint(wh), IconId: iconID, Center: true, Hidden: startHidden,
		},
	})
	if w == nil {
		if win.MessageBox(0, "Hızlı İndir", "Arayüz açılamadı. Microsoft Edge WebView2 eksik ya da bozuk olabilir.\n\nİndirme sayfası açılsın mı?", win.MB_YESNO|win.MB_ICONWARNING) == win.IDYES {
			_ = win.ShellOpen(win.WebView2DownloadURL)
		}
		m.Save(true)
		return
	}
	p.w = w
	p.hwnd = uintptr(w.Window())
	w.SetSize(win.ScaleDPI(940), win.ScaleDPI(580), webview2.HintMin)
	win.SetTitleBarTheme(p.hwnd, m.Settings().Theme != "light")
	m.OnSettings = func(s core.Settings) {
		w.Dispatch(func() { win.SetTitleBarTheme(p.hwnd, s.Theme != "light") })
	}

	// tray icon
	p.tray = win.NewTray(iconID, "Hızlı İndir")
	p.tray.OnOpen = p.show
	p.tray.OnBalloonClick = p.onBalloonClick
	p.tray.Menu = []win.MenuItem{
		{Text: "Hızlı İndir'i aç", Default: true, OnClick: p.show},
		{Text: "Yeni indirme…", OnClick: func() { p.show(); m.Broker.Publish("openAdd", nil) }},
		{},
		{Text: "Tümünü duraklat", OnClick: func() { go m.PauseAll() }},
		{Text: "Tümünü devam ettir", OnClick: func() { go m.ResumeAll() }},
		{},
		{Text: "Çıkış", OnClick: func() { p.Quit() }},
	}

	webview2.CloseHandler = func() bool {
		if p.quitting.Load() {
			return false
		}
		s := m.Settings()
		if s.CloseToTray {
			p.hide()
			if !s.TrayHintShown {
				p.tray.Balloon("Hızlı İndir arka planda çalışıyor", "İndirmeler devam ediyor. Açmak için saat yanındaki simgeye tıkla.")
				m.SetTrayHintShown()
			}
			return true
		}
		return false
	}

	webview2.ProcessFailedHandler = p.onProcessFailed
	webview2.ExtraWndProc = func(hwnd, msg, wp, lp uintptr) (uintptr, bool) {
		const wmSize, sizeMinimized = 0x0005, 1
		if hwnd == p.hwnd && msg == wmSize {
			p.w.SetVisible(wp != sizeMinimized) // minimised: stop rendering
		}
		return 0, false
	}

	m.Start()
	w.Navigate(p.url)
	srv.HandleArgs(args)

	go background(m, p)
	win.WatchClipboard(func(t string) { p.w.Dispatch(func() { p.onClipboard(t) }) })

	w.Run()

	// shutting down
	p.tray.Remove()
	m.StopAll()
	srv.Shutdown()
	os.Exit(0)
}

// background installs missing components, checks for yt-dlp updates and keeps the tray tip fresh.
func background(m *core.Manager, p *platform) {
	comps := m.Components()
	comps.Refresh()
	for _, id := range comps.Missing() {
		_ = comps.Install(id)
	}
	if m.UpdateCheckDue() {
		go func() {
			latest, err := core.LatestYtdlpVersion()
			if err != nil {
				return
			}
			for _, c := range comps.List() {
				if c.ID == "ytdlp" && c.Installed && c.Version != "" && c.Version != latest {
					// running downloads keep their copy; new ones get the new yt-dlp
					if m.ReplaceComponent("ytdlp") == nil {
						m.Broker.Publish("toast", map[string]string{"kind": "success", "msg": "yt-dlp güncellendi: " + latest})
					}
				}
			}
		}()
	}
	for range time.Tick(2 * time.Second) {
		n, sp := m.Stats()
		tip := "Hızlı İndir"
		if n > 0 {
			tip = fmt.Sprintf("Hızlı İndir — %d indirme · %s/s", n, core.HumanBytes(int64(sp)))
		}
		p.tray.SetTip(tip)
	}
}

// refreshExtensions updates already installed (unpacked) extension folders after an app update.
func refreshExtensions(data, key string) {
	root := filepath.Join(data, "eklenti")
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			_ = core.WriteExtension(hizliindir.Extension(), filepath.Join(root, e.Name()), e.Name(), key)
		}
	}
}

func uninstall(exe string, quiet bool) {
	if !quiet && win.MessageBox(0, "Hızlı İndir'i kaldır", "Hızlı İndir bilgisayarından kaldırılsın mı?\n\nİndirdiğin dosyalar silinmez.", win.MB_YESNO|win.MB_ICONQUESTION) != win.IDYES {
		return
	}
	if port := core.FindRunning(); port != 0 {
		_ = core.PostLocal(port, "/api/quit", map[string]string{})
		time.Sleep(1500 * time.Millisecond)
	}
	win.KillRunning("HizliIndir.exe")
	time.Sleep(time.Second) // let WebView2 helper processes exit before deleting their folder
	os.Remove(win.StartMenuShortcut())
	os.Remove(win.DesktopShortcut())
	win.RemoveRegistration()
	os.RemoveAll(dataDir())
	dir := filepath.Dir(exe)
	if strings.EqualFold(filepath.Base(dir), "HizliIndir") {
		win.DeleteLater(dir)
	}
	if !quiet {
		win.MessageBox(0, "Hızlı İndir", "Hızlı İndir kaldırıldı.\n\nTarayıcına eklediğin eklentiyi de eklentiler sayfasından kaldırabilirsin.", win.MB_ICONINFO)
	}
}
