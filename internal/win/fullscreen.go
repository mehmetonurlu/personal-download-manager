//go:build windows

package win

import (
	"sync"
	"unsafe"
)

var (
	pGetWindowLongPtrW  = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
	pGetWindowPlacement = user32.NewProc("GetWindowPlacement")
	pSetWindowPlacement = user32.NewProc("SetWindowPlacement")
	pMonitorFromWindow  = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW    = user32.NewProc("GetMonitorInfoW")
)

type rect struct{ Left, Top, Right, Bottom int32 }

type windowPlacement struct {
	Length         uint32
	Flags          uint32
	ShowCmd        uint32
	MinPosition    [2]int32
	MaxPosition    [2]int32
	NormalPosition rect
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

const (
	gwlStyle           = ^uintptr(15) // GWL_STYLE (-16)
	wsOverlappedWindow = 0x00CF0000
	monitorNearest     = 2
	swpNoZOrder        = 0x0004
	swpNoOwnerZOrder   = 0x0200
	swpFrameChanged    = 0x0020
	swpNoMove          = 0x0002
	swpNoSize          = 0x0001
)

var fs struct {
	sync.Mutex
	on        bool
	style     uintptr
	placement windowPlacement
}

// SetFullscreen makes the window cover its whole monitor without a frame (on) or puts
// it back the way it was (off). Must run on the window's thread.
func SetFullscreen(hwnd uintptr, on bool) {
	fs.Lock()
	defer fs.Unlock()
	if on == fs.on {
		return
	}
	if on {
		style, _, _ := pGetWindowLongPtrW.Call(hwnd, gwlStyle)
		wp := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
		if r, _, _ := pGetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp))); r == 0 {
			return
		}
		mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		mon, _, _ := pMonitorFromWindow.Call(hwnd, monitorNearest)
		if r, _, _ := pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); r == 0 {
			return
		}
		fs.style, fs.placement, fs.on = style, wp, true
		pSetWindowLongPtrW.Call(hwnd, gwlStyle, style&^wsOverlappedWindow)
		m := mi.Monitor
		pSetWindowPos.Call(hwnd, 0, uintptr(m.Left), uintptr(m.Top), uintptr(m.Right-m.Left), uintptr(m.Bottom-m.Top),
			swpNoOwnerZOrder|swpFrameChanged)
		return
	}
	fs.on = false
	pSetWindowLongPtrW.Call(hwnd, gwlStyle, fs.style)
	pSetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&fs.placement)))
	pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoOwnerZOrder|swpFrameChanged)
}

// IsFullscreen reports whether SetFullscreen(…, true) is in effect.
func IsFullscreen() bool {
	fs.Lock()
	defer fs.Unlock()
	return fs.on
}
