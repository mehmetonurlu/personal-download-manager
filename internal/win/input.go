//go:build windows

package win

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Finding, placing and typing into another program's window.

var (
	pEnumWindows              = user32.NewProc("EnumWindows")
	pGetWindow                = user32.NewProc("GetWindow")
	pGetClassNameW            = user32.NewProc("GetClassNameW")
	pGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	pGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	pIsWindow                 = user32.NewProc("IsWindow")
	pIsZoomed                 = user32.NewProc("IsZoomed")
	pShowWindowAsync          = user32.NewProc("ShowWindowAsync")
	pSendInput                = user32.NewProc("SendInput")
	pGetWindowRect            = user32.NewProc("GetWindowRect")
)

// IsWindow reports whether the window still exists.
func IsWindow(hwnd uintptr) bool {
	r, _, _ := pIsWindow.Call(hwnd)
	return r != 0
}

func processPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func className(hwnd uintptr) string {
	var buf [128]uint16
	pGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:])
}

var enumMu sync.Mutex
var enumOut []uintptr
var enumProc = sync.OnceValue(func() uintptr {
	return windows.NewCallback(func(hwnd, _ uintptr) uintptr {
		enumOut = append(enumOut, hwnd)
		return 1
	})
})

// topWindows lists all top-level windows, front to back.
func topWindows() []uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = nil
	pEnumWindows.Call(enumProc(), 0)
	return enumOut
}

// programWindows lists the visible main windows (with a title, not owned by another window) of
// the program exe, front to back. Copies running from a subfolder count: Opera's opera.exe
// only starts the real one in a folder named after the version.
func programWindows(exe, classPrefix string) []uintptr {
	base, dir := filepath.Base(exe), strings.ToLower(filepath.Dir(exe))+`\`
	paths := map[uint32]bool{}
	var out []uintptr
	for _, h := range topWindows() {
		if !IsVisible(h) || !strings.HasPrefix(className(h), classPrefix) {
			continue
		}
		if owner, _, _ := pGetWindow.Call(h, 4 /*GW_OWNER*/); owner != 0 {
			continue
		}
		if n, _, _ := pGetWindowTextLengthW.Call(h); n == 0 {
			continue
		}
		var pid uint32
		pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
		ours, known := paths[pid]
		if !known {
			p := processPath(pid)
			ours = strings.EqualFold(filepath.Base(p), base) && strings.HasPrefix(strings.ToLower(p), dir)
			paths[pid] = ours
		}
		if ours {
			out = append(out, h)
		}
	}
	return out
}

// focusWindow brings another program's window to the front and reports whether it got there.
func focusWindow(hwnd uintptr) bool {
	for i := 0; i < 20; i++ {
		if IsForeground(hwnd) {
			return true
		}
		if i%5 == 0 {
			if r, _, _ := pIsIconic.Call(hwnd); r != 0 {
				pShowWindowAsync.Call(hwnd, 9) // SW_RESTORE
			}
			// pressing ALT lets a background process take the foreground
			pKeybdEvent.Call(0x12, 0, 0, 0)
			pSetForegroundWindow.Call(hwnd)
			pKeybdEvent.Call(0x12, 0, 2, 0)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return IsForeground(hwnd)
}

// keyInput is INPUT with a KEYBDINPUT (64-bit layout, 40 bytes).
type keyInput struct {
	kind     uint32
	_        uint32
	vk, scan uint16
	flags    uint32
	time     uint32
	_        uint32
	extra    uintptr
	_        [8]byte
}

const (
	keyExtended = 0x1
	keyUp       = 0x2
	keyUnicode  = 0x4
	vkControl   = 0x11
	vkReturn    = 0x0D
	vkDelete    = 0x2E
)

func key(vk uint16, flags uint32) keyInput { return keyInput{kind: 1, vk: vk, flags: flags} }

// sendKeys types into hwnd, but only while it is the active window: the user may have
// switched to another program in the meantime.
func sendKeys(hwnd uintptr, keys ...keyInput) bool {
	if !IsForeground(hwnd) {
		return false
	}
	n, _, _ := pSendInput.Call(uintptr(len(keys)), uintptr(unsafe.Pointer(&keys[0])), unsafe.Sizeof(keys[0]))
	return int(n) == len(keys)
}

func textKeys(s string) []keyInput {
	var out []keyInput
	for _, c := range utf16.Encode([]rune(s)) {
		// as characters, so the keyboard layout does not matter
		out = append(out, keyInput{kind: 1, scan: c, flags: keyUnicode}, keyInput{kind: 1, scan: c, flags: keyUnicode | keyUp})
	}
	return out
}

func ctrlKey(vk uint16) []keyInput {
	return []keyInput{key(vkControl, 0), key(vk, 0), key(vk, keyUp), key(vkControl, keyUp)}
}

// browseTo opens an address in a browser window by typing it into the address bar.
func browseTo(hwnd uintptr, addr string, newTab bool) bool {
	if !focusWindow(hwnd) {
		return false
	}
	if newTab {
		if !sendKeys(hwnd, ctrlKey('T')...) {
			return false
		}
		time.Sleep(600 * time.Millisecond)
	}
	if !sendKeys(hwnd, ctrlKey('L')...) {
		return false
	}
	time.Sleep(200 * time.Millisecond)
	if !sendKeys(hwnd, textKeys(addr)...) {
		return false
	}
	time.Sleep(300 * time.Millisecond)
	// Delete removes what the browser completed by itself (chrome://extensions/shortcuts…)
	return sendKeys(hwnd, key(vkDelete, keyExtended), key(vkDelete, keyExtended|keyUp), key(vkReturn, 0), key(vkReturn, keyUp))
}

// PlaceBeside puts PDM's window (at least w × h) and another window next to each other on the
// screen PDM is on, or, when it is too small for that, PDM over a corner of the other one.
func PlaceBeside(hwnd, other uintptr, w, h int) {
	if IsFullscreen() {
		return
	}
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	mon, _, _ := pMonitorFromWindow.Call(hwnd, monitorNearest)
	if r, _, _ := pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return
	}
	var now rect
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&now)))
	onRight := now.Left+now.Right > mi.Work.Left+mi.Work.Right && !isZoomed(hwnd)
	pdm, browser := sideBySide(mi.Work, int32(w), int32(h), int32(ScaleDPI(560)), onRight)
	place(other, browser, true)
	// PDM's own window is moved before it is raised: raising while a move is still on its way
	// would put it back to where it was, half behind the browser
	place(hwnd, pdm, false)
	Raise(hwnd)
}

// fillScreen gives a window the whole work area of its monitor.
func fillScreen(hwnd uintptr) {
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	mon, _, _ := pMonitorFromWindow.Call(hwnd, monitorNearest)
	if r, _, _ := pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); r != 0 {
		place(hwnd, mi.Work, true)
	}
}

func isZoomed(hwnd uintptr) bool {
	r, _, _ := pIsZoomed.Call(hwnd)
	return r != 0
}

// place moves a window. later: do not wait for it, because a busy browser must not block PDM.
func place(hwnd uintptr, r rect, later bool) {
	iconic, _, _ := pIsIconic.Call(hwnd)
	if isZoomed(hwnd) || iconic != 0 {
		pShowWindowAsync.Call(hwnd, 9) // SW_RESTORE; a maximised window ignores its new size
		for i := 0; i < 20 && isZoomed(hwnd); i++ {
			time.Sleep(50 * time.Millisecond)
		}
	}
	const swpNoActivate, swpAsyncWindowPos = 0x0010, 0x4000
	flags := uintptr(swpNoZOrder | swpNoActivate)
	if later {
		flags |= swpAsyncWindowPos
	}
	pSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		flags)
}

// Raise puts the window in front of the others without taking the keyboard from them.
func Raise(hwnd uintptr) {
	const flags = swpNoMove | swpNoSize | 0x0010             // SWP_NOACTIVATE
	pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, flags) // HWND_TOPMOST
	pSetWindowPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, flags) // HWND_NOTOPMOST
}
