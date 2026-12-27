//go:build windows

package win

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// extPage is a browser window that shows the browser's extensions page.
type extPage struct {
	def  browserDef
	hwnd uintptr
}

// openExtPage opens the extensions page of a browser in a new window. Chromium ignores
// chrome:// addresses on the command line (it opens an empty tab instead), so the address is
// typed into the address bar of the new window. placed, if not nil, runs before that, when
// the window is there.
func openExtPage(id string, step func(string), placed func(hwnd uintptr)) (*extPage, error) {
	def, exe, err := browserPath(id)
	if err != nil {
		return nil, err
	}
	if def.store {
		return nil, errors.New(Tr("the extension cannot be installed automatically in this browser"))
	}
	step(Tr("Opening %s…", def.name))
	const chromeClass = "Chrome_WidgetWin_"
	before := map[uintptr]bool{}
	for _, h := range programWindows(exe, chromeClass) {
		before[h] = true
	}
	cmd := exec.Command(exe, "--new-window", def.page)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return nil, errors.New(Tr("%s could not be opened: %s", def.name, err.Error()))
	}
	go cmd.Wait() // a running browser hands the request over and exits at once

	pg := &extPage{def: def}
	newTab := false
	started := time.Now()
	for pg.hwnd == 0 {
		time.Sleep(200 * time.Millisecond)
		list := programWindows(exe, chromeClass)
		for _, h := range list {
			if !before[h] {
				pg.hwnd = h
				break
			}
		}
		switch waited := time.Since(started); {
		case pg.hwnd != 0:
		case waited > 8*time.Second && len(before) > 0 && len(list) > 0:
			pg.hwnd, newTab = list[0], true // it did not open a new window: use the front one
		case waited > 25*time.Second:
			return nil, errors.New(Tr("The browser window did not open"))
		}
	}
	time.Sleep(400 * time.Millisecond) // a splash window may be replaced by the real one
	if !IsWindow(pg.hwnd) {
		list := programWindows(exe, chromeClass)
		if len(list) == 0 {
			return nil, errors.New(Tr("The browser window did not open"))
		}
		pg.hwnd = list[0]
	}
	if placed != nil {
		placed(pg.hwnd)
	}
	time.Sleep(600 * time.Millisecond) // the address bar takes keys a moment after the window shows
	browseTo(pg.hwnd, pg.def.page, newTab)
	return pg, nil
}

// wideFor: in a narrow window Edge hides the switch for Developer mode in a menu, so there the
// window gets the whole width first.
func wideFor(id string) func(hwnd uintptr) {
	if id == "edge" {
		return fillScreen
	}
	return nil
}

// OpenExtensionsPage opens the browser on its extensions page for the guide with the manual
// steps. It returns the page's address; the window opens in the background.
func OpenExtensionsPage(id string) (string, error) {
	def, _, err := browserPath(id)
	if err != nil {
		return def.page, err
	}
	go openExtPage(id, func(string) {}, wideFor(id))
	return def.page, nil
}

// AutoInstallExtension opens the browser's extensions page in a new window and loads the
// unpacked extension from dir there, the way the user would (developer mode → "Load unpacked"
// → pick the folder), using UI Automation. step reports progress for the interface.
func AutoInstallExtension(id, dir string, step func(string)) error {
	if st, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil || st.IsDir() {
		return errors.New(Tr("the extension files are not ready"))
	}
	pg, err := openExtPage(id, step, wideFor(id))
	if err != nil {
		return err
	}
	return pg.automate("", dir, step)
}

// PrepareExtensionPage opens the browser's extensions page next to PDM's window (hwnd, which
// keeps at least w × h) and switches on Developer mode there, so that the extension's folder
// can be dropped on it.
func PrepareExtensionPage(hwnd uintptr, w, h int, id string, step func(string)) error {
	beside := func(other uintptr) { PlaceBeside(hwnd, other, w, h) }
	placed := beside
	if wide := wideFor(id); wide != nil {
		placed = wide // it only shares the screen with PDM once Developer mode is on
	}
	pg, err := openExtPage(id, step, placed)
	if err != nil {
		return err
	}
	if id == "edge" {
		defer beside(pg.hwnd)
	}
	defer Raise(hwnd) // the browser came to the front for typing: show PDM over it again
	return pg.automate("devmode", "", step)
}

// automate runs extauto.ps1 on the page.
func (pg *extPage) automate(mode, dir string, step func(string)) error {
	const timeout = 45
	ctx, cancel := context.WithTimeout(context.Background(), (timeout+15)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-STA",
		"-EncodedCommand", encodePS("[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+compactPS(extAutoScript)))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = append(os.Environ(),
		"HZ_HWND="+strconv.FormatUint(uint64(pg.hwnd), 10),
		"HZ_MODE="+mode,
		"HZ_EXT_DIR="+dir,
		"HZ_PROC="+strings.TrimSuffix(strings.ToLower(pg.def.exe), ".exe"),
		"HZ_TIMEOUT="+strconv.Itoa(timeout),
	)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var errBuf strings.Builder
	cmd.Stderr = &limitedWriter{b: &errBuf, n: 4096}
	if err := cmd.Start(); err != nil {
		return errors.New(Tr("PowerShell could not be started: %s", err.Error()))
	}
	result := ""
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		switch {
		case strings.HasPrefix(line, "STEP:"):
			step(Tr(strings.TrimPrefix(line, "STEP:"), noArgs...))
		case line == "NAV":
			browseTo(pg.hwnd, pg.def.page, false)
		case line == "OK" || strings.HasPrefix(line, "ERR:"):
			result = line
		}
	}
	werr := cmd.Wait()
	switch {
	case result == "OK":
		return nil
	case strings.HasPrefix(result, "ERR:"):
		return errors.New(Tr(strings.TrimPrefix(result, "ERR:"), noArgs...))
	case ctx.Err() != nil:
		return errors.New(Tr("timed out"))
	case werr != nil:
		msg := strings.TrimSpace(errBuf.String())
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		if msg == "" {
			msg = werr.Error()
		}
		return errors.New(Tr("the automation did not work: %s", msg))
	}
	return errors.New(Tr("the automation stopped halfway"))
}

// noArgs keeps go vet from reading the script's lines as format strings.
var noArgs []any

type limitedWriter struct {
	b *strings.Builder
	n int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if left := w.n - w.b.Len(); left > 0 {
		if len(p) > left {
			w.b.Write(p[:left])
		} else {
			w.b.Write(p)
		}
	}
	return len(p), nil
}
