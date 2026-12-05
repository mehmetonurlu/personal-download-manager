//go:build windows

package win

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	powrprof                    = windows.NewLazySystemDLL("powrprof.dll")
	pSetSuspendState            = powrprof.NewProc("SetSuspendState")
	pOpenClipboard              = user32.NewProc("OpenClipboard")
	pCloseClipboard             = user32.NewProc("CloseClipboard")
	pGetClipboardData           = user32.NewProc("GetClipboardData")
	pGetClipboardSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")
	pIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	pGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	pGlobalLock                 = kernel32.NewProc("GlobalLock")
	pGlobalUnlock               = kernel32.NewProc("GlobalUnlock")
	pLstrlenW                   = kernel32.NewProc("lstrlenW")
	pRtlMoveMemory              = kernel32.NewProc("RtlMoveMemory")
)

// Power puts the computer to sleep or shuts it down.
func Power(action string) error {
	switch action {
	case "shutdown":
		cmd := exec.Command("shutdown.exe", "/s", "/t", "0")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		return cmd.Run()
	case "sleep":
		if err := pSetSuspendState.Find(); err != nil {
			return err
		}
		r, _, err := pSetSuspendState.Call(0, 0, 0) // sleep (not hibernate)
		if r == 0 {
			return err
		}
		return nil
	}
	return errors.New("bilinmeyen işlem")
}

// IsForeground reports whether hwnd is the active window.
func IsForeground(hwnd uintptr) bool {
	r, _, _ := pGetForegroundWindow.Call()
	return r == hwnd
}

// WatchClipboard calls fn with the clipboard text every time new text is copied.
// It polls the clipboard's change counter, which costs next to nothing.
func WatchClipboard(fn func(text string)) {
	go func() {
		runtime.LockOSThread()
		last, _, _ := pGetClipboardSequenceNumber.Call()
		for range time.Tick(700 * time.Millisecond) {
			seq, _, _ := pGetClipboardSequenceNumber.Call()
			if seq == last {
				continue
			}
			last = seq
			if t := clipboardText(); t != "" {
				fn(t)
			}
		}
	}()
}

func clipboardText() string {
	const cfUnicodeText = 13
	if r, _, _ := pIsClipboardFormatAvailable.Call(cfUnicodeText); r == 0 {
		return ""
	}
	opened := false
	for i := 0; i < 5; i++ { // another program may hold it for a moment
		if r, _, _ := pOpenClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if !opened {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)
	// links are short; a huge text is not a link
	n, _, _ := pLstrlenW.Call(p)
	if n == 0 || n > 4096 {
		return ""
	}
	buf := make([]uint16, n)
	pRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), p, n*2)
	return strings.TrimSpace(windows.UTF16ToString(buf))
}
