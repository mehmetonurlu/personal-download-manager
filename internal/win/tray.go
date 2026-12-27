//go:build windows

package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type point struct{ X, Y int32 }

const (
	wmTray          = 0x8000 + 21 // WM_APP + 21
	nimAdd          = 0
	nimModify       = 1
	nimDelete       = 2
	nifMessage      = 0x1
	nifIcon         = 0x2
	nifTip          = 0x4
	nifInfo         = 0x10
	nifShowTip      = 0x80
	niifUser        = 0x4
	niifLargeIcon   = 0x20
	wmLButtonUp     = 0x202
	wmLButtonDbl    = 0x203
	wmRButtonUp     = 0x205
	ninBalloonClick = 0x405
)

// MenuItem is an entry of the tray menu. An empty Text inserts a separator.
type MenuItem struct {
	Text    string
	Default bool
	OnClick func()
}

type Tray struct {
	hwnd         uintptr
	icon, bigIcn uintptr
	tip          string
	OnOpen       func()
	// OnBalloonClick runs when the user clicks a notification (defaults to OnOpen).
	OnBalloonClick func()
	Menu           []MenuItem
	// OnMenuClosed runs after the menu closed, whether something was chosen or not.
	OnMenuClosed func()
	taskbarMsg   uintptr
	added        bool
}

var theTray *Tray

func loadIcon(id, size int) uintptr {
	h, _, _ := pLoadImageW.Call(ModuleHandle(), uintptr(id), 1, uintptr(size), uintptr(size), 0)
	return h
}

// NewTray creates a hidden window that owns the notification-area icon.
// Must be called on the UI thread (the one running the message loop).
func NewTray(iconID int, tip string) *Tray {
	t := &Tray{tip: tip}
	sm, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	lg, _, _ := pGetSystemMetrics.Call(11) // SM_CXICON
	t.icon = loadIcon(iconID, int(sm))
	t.bigIcn = loadIcon(iconID, int(lg))
	cls := u("PDMTray")
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   windows.NewCallback(trayProc),
		HInstance:     ModuleHandle(),
		LpszClassName: cls,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	t.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u("PDM Tray"))), 0, 0, 0, 0, 0, 0, 0, ModuleHandle(), 0)
	t.taskbarMsg, _, _ = pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(u("TaskbarCreated"))))
	theTray = t
	t.add()
	return t
}

func (t *Tray) data() *notifyIconData {
	d := &notifyIconData{UID: 1, HWnd: t.hwnd, UCallbackMessage: wmTray, HIcon: t.icon}
	d.CbSize = uint32(unsafe.Sizeof(*d))
	copy(d.SzTip[:127], windows.StringToUTF16(t.tip))
	return d
}

func (t *Tray) add() {
	d := t.data()
	d.UFlags = nifMessage | nifIcon | nifTip | nifShowTip
	r, _, _ := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(d)))
	t.added = r != 0
}

// SetTip updates the hover text (e.g. "2 downloading · 5 MB/s").
func (t *Tray) SetTip(tip string) {
	if t == nil || tip == t.tip {
		return
	}
	t.tip = tip
	d := t.data()
	d.UFlags = nifTip | nifShowTip
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(d)))
}

// Balloon shows a notification next to the tray icon (a toast on Windows 10/11).
func (t *Tray) Balloon(title, msg string) {
	if t == nil {
		return
	}
	d := t.data()
	d.UFlags = nifInfo
	copy(d.SzInfoTitle[:63], windows.StringToUTF16(truncate(title, 60)))
	copy(d.SzInfo[:255], windows.StringToUTF16(truncate(msg, 250)))
	d.DwInfoFlags = niifUser | niifLargeIcon
	d.HBalloonIcon = t.bigIcn
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(d)))
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func (t *Tray) Remove() {
	if t == nil || !t.added {
		return
	}
	d := t.data()
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(d)))
	t.added = false
}

func (t *Tray) showMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer pDestroyMenu.Call(m)
	if t.OnMenuClosed != nil {
		defer t.OnMenuClosed()
	}
	menu := t.Menu // it can be replaced (another language) while it is open
	for i, it := range menu {
		if it.Text == "" {
			pAppendMenuW.Call(m, 0x800, 0, 0) // MF_SEPARATOR
			continue
		}
		pAppendMenuW.Call(m, 0, uintptr(i+1), uintptr(unsafe.Pointer(u(it.Text))))
		if it.Default {
			pSetMenuDefaultItem.Call(m, uintptr(i+1), 0)
		}
	}
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(t.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, 0x0100|0x0002|0x0020, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	pPostMessageW.Call(t.hwnd, 0, 0, 0)
	if cmd > 0 && int(cmd) <= len(menu) {
		if f := menu[cmd-1].OnClick; f != nil {
			f()
		}
	}
}

func trayProc(hwnd, msg, wp, lp uintptr) uintptr {
	t := theTray
	if t != nil && hwnd == t.hwnd {
		switch {
		case msg == wmTray:
			switch lp & 0xFFFF {
			case ninBalloonClick:
				if t.OnBalloonClick != nil {
					t.OnBalloonClick()
				} else if t.OnOpen != nil {
					t.OnOpen()
				}
			case wmLButtonUp, wmLButtonDbl:
				if t.OnOpen != nil {
					t.OnOpen()
				}
			case wmRButtonUp:
				t.showMenu()
			}
			return 0
		case t.taskbarMsg != 0 && msg == t.taskbarMsg:
			t.add() // Explorer restarted
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}
