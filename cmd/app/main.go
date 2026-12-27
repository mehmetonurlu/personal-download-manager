//go:build windows

// Command PDM is the Windows desktop application.
package main

import (
	"context"
	"errors"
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

	"pdm"
	"pdm/internal/core"
	"pdm/internal/win"
)

const iconID = 2

// the smallest size of the window (96 dpi)
const minWidth, minHeight = 940, 580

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
	dragging   atomic.Bool // the extension's folder is being dragged
}

// lang is the language of the texts outside the web interface. It is kept here because it is
// needed in places where the manager may be locked.
var lang atomic.Pointer[string]

func setLang(l string) { lang.Store(&l) }

func tr(en string, args ...any) string {
	l := "en"
	if p := lang.Load(); p != nil {
		l = *p
	}
	return core.Tr(l, en, args...)
}

func (p *platform) PickFolder(start string) (string, error) {
	path, err := win.PickFolder(p.hwnd, tr("Select the download folder"), start)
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

// InstallExtension opens the page where the user installs the extension: the browser's
// extensions page, or for Firefox its page on Mozilla's add-on site.
func (p *platform) InstallExtension(id, dir string) (string, error) {
	if id == "firefox" {
		if core.FirefoxAddonURL == "" {
			return "", nil
		}
		return core.FirefoxAddonURL, win.OpenURL(id, core.FirefoxAddonURL)
	}
	page, _ := win.OpenExtensionsPage(id)
	return page, nil
}

var (
	_ core.ExtAutoInstaller = (*platform)(nil)
	_ core.ExtDragger       = (*platform)(nil)
)

// AutoInstallExtension loads the unpacked extension into the browser by clicking through
// its extensions page (see win.AutoInstallExtension).
func (p *platform) AutoInstallExtension(id, dir string, step func(string)) error {
	return win.AutoInstallExtension(id, dir, step)
}

// PrepareExtensionPage opens the browser's extensions page next to PDM with Developer mode on.
func (p *platform) PrepareExtensionPage(id string, step func(string)) error {
	return win.PrepareExtensionPage(p.hwnd, win.ScaleDPI(minWidth), win.ScaleDPI(minHeight), id, step)
}

// DragExtension lets the user drop the extension's folder on the browser. It is called from
// the local server while the mouse button is held down over the page; the drag itself has to
// run on the window's thread, which keeps handling messages meanwhile.
func (p *platform) DragExtension(dir string) (bool, error) {
	failed := errors.New(tr("The folder could not be dragged; please try again."))
	if p.w == nil || p.quitting.Load() || !p.dragging.CompareAndSwap(false, true) {
		return false, failed
	}
	type result struct {
		dropped bool
		err     error
	}
	done := make(chan result, 1)
	var taken atomic.Bool // by the window's thread, or by giving up below
	p.w.Dispatch(func() {
		if !taken.CompareAndSwap(false, true) {
			return
		}
		var r result
		if !p.quitting.Load() {
			r.dropped, r.err = win.DragFolder(p.hwnd, dir)
		}
		p.dragging.Store(false)
		done <- r
		if !win.IsWindow(p.hwnd) {
			p.w.Terminate() // closed during the drag, whose message loop took the quit message
			return
		}
		p.wake()
	})
	select {
	case r := <-done:
		return r.dropped, r.err
	case <-time.After(2 * time.Second):
	}
	if taken.CompareAndSwap(false, true) {
		p.dragging.Store(false) // the window's thread is busy or gone
		return false, failed
	}
	select {
	case r := <-done:
		return r.dropped, r.err
	case <-time.After(2 * time.Minute): // still held down: the drag goes on, only nobody waits for it
		return false, nil
	}
}

// wake makes the window's thread run what was dispatched while Windows ran a message loop of
// its own (a drag, the tray menu, moving the window): such loops drop the thread message that
// announces it, and it would wait for the next one.
func (p *platform) wake() { p.w.Dispatch(func() {}) }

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
	log.Print("the interface did not connect; reloading the page")
	p.w.Dispatch(func() { p.w.Navigate(p.url) })
	if wait(15 * time.Second) {
		return
	}
	// Right after start WebView2 can simply be slow (cold start on a busy PC): never restart then.
	if time.Since(p.started) < 90*time.Second {
		return
	}
	log.Print("the interface is still missing; restarting the app")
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
		return // copied inside PDM itself
	}
	u, ok := core.LooksDownloadable(text)
	if !ok || !p.srv.Clipboard(u) {
		return
	}
	p.clipMu.Lock()
	p.clipURL, p.clipAt = u, time.Now()
	p.clipMu.Unlock()
	p.tray.Balloon(tr("Download this link?"), tr("%s\nClick this notification to download it.", u))
	p.m.Broker.Publish("clipboard", map[string]string{"url": u})
}

// onBalloonClick opens the "New download" dialog for a clipboard link, or just the window.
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

var _ core.AppInstaller = (*platform)(nil)

// InstallAppUpdate starts the downloaded installer in update mode and closes the app.
// The installer waits until this copy has exited (and saved the list), installs the new
// version over it and starts it again; downloads continue where they stopped.
func (p *platform) InstallAppUpdate(setup string) error {
	dir := filepath.Dir(p.exe)
	if inst := win.InstalledDir(); inst == "" || !strings.EqualFold(filepath.Clean(inst), filepath.Clean(dir)) {
		return errors.New(tr("This copy of PDM was not installed with PDM Setup (a development build?), so it cannot update itself. Run the new PDM-Setup.exe instead."))
	}
	cmd := exec.Command(setup, "--update", "--dir", dir)
	cmd.Dir = filepath.Dir(setup)
	if err := cmd.Start(); err != nil {
		return errors.New(tr("the installer could not be started: %v", err))
	}
	_ = cmd.Process.Release()
	go func() {
		time.Sleep(500 * time.Millisecond) // let the answer reach the interface
		p.Quit()
	}()
	return nil
}

// checkUpdateFromTray runs "Check for updates" from the tray menu and answers with a notification.
func (p *platform) checkUpdateFromTray() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := p.m.AppUpdater().Check(ctx, true)
	switch {
	case err != nil:
		p.Notify(tr("Could not check for updates"), err.Error())
	case !info.Available:
		p.Notify(tr("PDM is up to date"), tr("You have the latest version (%s).", core.AppVersion))
	case info.State == "ready":
		p.Notify(tr("PDM %s is ready", info.Latest), tr("Open PDM and click “Restart and update”."))
	case info.HasAsset:
		p.Notify(tr("PDM %s is available", info.Latest), tr("It is being downloaded in the background. You will be told when it is ready."))
	default:
		p.Notify(tr("PDM %s is available", info.Latest), tr("Open PDM → Preferences → About to see it."))
	}
}

// menu is the tray menu in the current language.
func (p *platform) menu() []win.MenuItem {
	return []win.MenuItem{
		{Text: tr("Open PDM"), Default: true, OnClick: p.show},
		{Text: tr("New download…"), OnClick: func() { p.show(); p.m.Broker.Publish("openAdd", nil) }},
		{},
		{Text: tr("Pause all"), OnClick: func() { go p.m.PauseAll() }},
		{Text: tr("Resume all"), OnClick: func() { go p.m.ResumeAll() }},
		{},
		{Text: tr("Check for updates"), OnClick: func() { go p.checkUpdateFromTray() }},
		{Text: tr("Exit"), OnClick: func() { p.Quit() }},
	}
}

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
	core.SystemProxy = win.SystemProxy
	core.MarkFromInternet = win.MarkFromInternet
	core.SystemLang = win.SystemLang
	win.Tr = tr
	setLang(core.SavedLang(dataDir()))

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
	locked := win.SingleInstanceLock("Local\\PDMApp")
	if !locked && hasArg(args, "--relaunch") {
		// the old copy is still shutting down: wait for it
		for i := 0; i < 60 && !locked; i++ {
			time.Sleep(250 * time.Millisecond)
			locked = win.SingleInstanceLock("Local\\PDMApp")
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
		win.MessageBox(0, "PDM", tr("The app could not start: no local port could be opened.\n\n%s", err.Error()), win.MB_ICONERROR)
		return
	}
	key := core.ExtKey(data)
	srv := &core.Server{M: m, Platform: p, UI: pdm.UI(), Ext: pdm.Extension(), DataDir: data, Port: port, Key: key}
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
			Title: "Personal Download Manager", Width: uint(ww), Height: uint(wh), IconId: iconID, Center: true, Hidden: startHidden,
		},
	})
	if w == nil {
		if win.MessageBox(0, "PDM", tr("The interface could not be opened. Microsoft Edge WebView2 may be missing or damaged.\n\nOpen the download page?"), win.MB_YESNO|win.MB_ICONWARNING) == win.IDYES {
			_ = win.ShellOpen(win.WebView2DownloadURL)
		}
		m.Save(true)
		return
	}
	p.w = w
	p.hwnd = uintptr(w.Window())
	w.SetSize(win.ScaleDPI(minWidth), win.ScaleDPI(minHeight), webview2.HintMin)
	win.SetTitleBarTheme(p.hwnd, m.Settings().Theme != "light")
	m.OnSettings = func(s core.Settings) {
		setLang(core.Lang(s))
		w.Dispatch(func() {
			win.SetTitleBarTheme(p.hwnd, s.Theme != "light")
			if p.tray != nil {
				p.tray.Menu = p.menu()
			}
		})
	}

	// tray icon
	p.tray = win.NewTray(iconID, "PDM")
	p.tray.OnOpen = p.show
	p.tray.OnBalloonClick = p.onBalloonClick
	p.tray.Menu = p.menu()
	p.tray.OnMenuClosed = p.wake

	webview2.CloseHandler = func() bool {
		if p.quitting.Load() {
			return false
		}
		s := m.Settings()
		if s.CloseToTray {
			p.hide()
			if !s.TrayHintShown {
				p.tray.Balloon(tr("PDM is running in the background"), tr("Your downloads continue. Click the icon next to the clock to open it."))
				m.SetTrayHintShown()
			}
			return true
		}
		return false
	}

	webview2.ProcessFailedHandler = p.onProcessFailed
	// the player's full-screen button: the window covers the whole monitor
	webview2.FullScreenHandler = func(on bool) { win.SetFullscreen(p.hwnd, on) }
	webview2.ExtraWndProc = func(hwnd, msg, wp, lp uintptr) (uintptr, bool) {
		const wmSize, sizeMinimized, wmExitMenuLoop, wmExitSizeMove = 0x0005, 1, 0x0212, 0x0232
		const wmSysCommand, scKeyMenu = 0x0112, 0xF100
		if hwnd == p.hwnd {
			switch msg {
			case wmSysCommand:
				// Alt on its own opens a window's menu. This one has none, but Windows would wait for
				// a choice all the same, and the page would never load. win.ShowAndFocus presses Alt
				// to bring the window to the front. (Alt+Space, with a key in lp, still works.)
				if wp&0xFFF0 == scKeyMenu && lp == 0 {
					return 0, true
				}
			case wmSize:
				p.w.SetVisible(wp != sizeMinimized) // minimised: stop rendering
			case wmExitSizeMove, wmExitMenuLoop:
				p.wake()
			}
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
	go m.AppUpdateLoop() // new PDM versions: right after the start, then every 15 minutes
	comps := m.Components()
	comps.Refresh()
	go installMissing(comps)
	go ytdlpUpdates(m)
	for range time.Tick(2 * time.Second) {
		n, sp := m.Stats()
		tip := "PDM"
		if n > 0 {
			tip = tr("PDM — %d downloading · %s/s", n, core.HumanBytes(int64(sp)))
		}
		p.tray.SetTip(tip)
	}
}

// installMissing downloads the components that are not there yet. Without a connection it keeps
// trying, less and less often: PDM can sit in the tray for weeks.
func installMissing(comps *core.Components) {
	for wait := time.Minute; ; wait = min(2*wait, time.Hour) {
		for _, id := range comps.Missing() {
			_ = comps.Install(id)
		}
		if len(comps.Missing()) == 0 {
			return
		}
		time.Sleep(wait)
	}
}

// ytdlpUpdates keeps yt-dlp up to date: once a day (UpdateCheckDue), however long PDM runs.
func ytdlpUpdates(m *core.Manager) {
	for ; ; time.Sleep(30 * time.Minute) {
		if m.UpdateCheckDue() && !updateYtdlp(m) {
			m.UpdateCheckFailed() // no connection: again in about an hour, not tomorrow
		}
	}
}

// updateYtdlp installs the newest yt-dlp if there is a newer one; false means it could not.
func updateYtdlp(m *core.Manager) bool {
	latest, err := core.LatestYtdlpVersion()
	if err != nil {
		return false
	}
	for _, c := range m.Components().List() {
		if c.ID == "ytdlp" && c.Installed && c.Version != "" && c.Version != latest {
			// running downloads keep their copy; new ones get the new yt-dlp
			if m.ReplaceComponent("ytdlp") != nil {
				return false
			}
			m.Broker.Publish("toast", map[string]string{"kind": "success", "msg": tr("yt-dlp updated: %s", latest)})
		}
	}
	return true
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
			_ = core.WriteExtension(pdm.Extension(), filepath.Join(root, e.Name()), e.Name(), key)
		}
	}
}

func uninstall(exe string, quiet bool) {
	if !quiet && win.MessageBox(0, tr("Uninstall PDM"), tr("Remove Personal Download Manager from this computer?\n\nYour downloaded files are not deleted."), win.MB_YESNO|win.MB_ICONQUESTION) != win.IDYES {
		return
	}
	if port := core.FindRunning(); port != 0 {
		_ = core.PostLocal(port, "/api/quit", map[string]string{})
		time.Sleep(1500 * time.Millisecond)
	}
	win.KillRunning("PDM.exe")
	time.Sleep(time.Second) // let WebView2 helper processes exit before deleting their folder
	os.Remove(win.StartMenuShortcut())
	os.Remove(win.DesktopShortcut())
	win.RemoveRegistration()
	os.RemoveAll(dataDir())
	dir := filepath.Dir(exe)
	if strings.EqualFold(filepath.Base(dir), "PDM") {
		win.DeleteLater(dir)
	}
	if !quiet {
		win.MessageBox(0, "PDM", tr("Personal Download Manager has been removed.\n\nYou can also remove the browser extension from your browser's extensions page."), win.MB_ICONINFO)
	}
}
