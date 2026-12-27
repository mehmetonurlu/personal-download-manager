//go:build windows

// Package win holds the small amount of Win32 glue the app and the installer need.
package win

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")

	pMessageBoxW                 = user32.NewProc("MessageBoxW")
	pShowWindow                  = user32.NewProc("ShowWindow")
	pIsIconic                    = user32.NewProc("IsIconic")
	pIsWindowVisible             = user32.NewProc("IsWindowVisible")
	pSetForegroundWindow         = user32.NewProc("SetForegroundWindow")
	pSetWindowPos                = user32.NewProc("SetWindowPos")
	pKeybdEvent                  = user32.NewProc("keybd_event")
	pGetDpiForSystem             = user32.NewProc("GetDpiForSystem")
	pGetSystemMetrics            = user32.NewProc("GetSystemMetrics")
	pRegisterClassExW            = user32.NewProc("RegisterClassExW")
	pCreateWindowExW             = user32.NewProc("CreateWindowExW")
	pDefWindowProcW              = user32.NewProc("DefWindowProcW")
	pLoadImageW                  = user32.NewProc("LoadImageW")
	pCreatePopupMenu             = user32.NewProc("CreatePopupMenu")
	pAppendMenuW                 = user32.NewProc("AppendMenuW")
	pTrackPopupMenu              = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                 = user32.NewProc("DestroyMenu")
	pSetMenuDefaultItem          = user32.NewProc("SetMenuDefaultItem")
	pGetCursorPos                = user32.NewProc("GetCursorPos")
	pPostMessageW                = user32.NewProc("PostMessageW")
	pRegisterWindowMessageW      = user32.NewProc("RegisterWindowMessageW")
	pFlashWindow                 = user32.NewProc("FlashWindow")
	pShellNotifyIconW            = shell32.NewProc("Shell_NotifyIconW")
	pShellExecuteW               = shell32.NewProc("ShellExecuteW")
	pSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	pDwmSetWindowAttribute       = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetModuleHandleW            = kernel32.NewProc("GetModuleHandleW")
	pGetUserDefaultUILanguage    = kernel32.NewProc("GetUserDefaultUILanguage")
	pCoInitializeEx              = ole32.NewProc("CoInitializeEx")
	pCoUninitialize              = ole32.NewProc("CoUninitialize")
	pCoCreateInstance            = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree               = ole32.NewProc("CoTaskMemFree")
)

const (
	MB_OK           = 0x0
	MB_YESNO        = 0x4
	MB_ICONINFO     = 0x40
	MB_ICONWARNING  = 0x30
	MB_ICONERROR    = 0x10
	MB_ICONQUESTION = 0x20
	MB_TOPMOST      = 0x40000
	IDYES           = 6
)

// Tr translates the texts this package shows to the user (progress, errors, notes). The app
// sets it; the English text is the key.
var Tr = func(en string, args ...any) string {
	if len(args) == 0 {
		return en
	}
	return fmt.Sprintf(en, args...)
}

// SystemLang is the display language of Windows: "tr" or "en".
func SystemLang() string {
	if pGetUserDefaultUILanguage.Find() == nil {
		if id, _, _ := pGetUserDefaultUILanguage.Call(); id&0x3FF == 0x1F { // LANG_TURKISH
			return "tr"
		}
	}
	return "en"
}

func u(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func MessageBox(hwnd uintptr, title, text string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u(title))), flags|MB_TOPMOST)
	return int(r)
}

func ModuleHandle() uintptr {
	h, _, _ := pGetModuleHandleW.Call(0)
	return h
}

// ScaleDPI converts a 96-dpi size to the system DPI.
func ScaleDPI(v int) int {
	if pGetDpiForSystem.Find() != nil {
		return v
	}
	dpi, _, _ := pGetDpiForSystem.Call()
	if dpi == 0 {
		return v
	}
	return v * int(dpi) / 96
}

func ScreenSize() (int, int) {
	w, _, _ := pGetSystemMetrics.Call(0)
	h, _, _ := pGetSystemMetrics.Call(1)
	return int(w), int(h)
}

func Hide(hwnd uintptr) { pShowWindow.Call(hwnd, 0) }

func IsVisible(hwnd uintptr) bool {
	r, _, _ := pIsWindowVisible.Call(hwnd)
	return r != 0
}

// ShowAndFocus restores the window and brings it in front of other apps.
func ShowAndFocus(hwnd uintptr) {
	if r, _, _ := pIsIconic.Call(hwnd); r != 0 {
		pShowWindow.Call(hwnd, 9) // SW_RESTORE
	} else {
		pShowWindow.Call(hwnd, 5) // SW_SHOW
	}
	// Pressing ALT lets a background process take the foreground.
	pKeybdEvent.Call(0x12, 0, 0, 0)
	pSetForegroundWindow.Call(hwnd)
	pKeybdEvent.Call(0x12, 0, 2, 0)
	const swpNoMoveSize = 0x0001 | 0x0002
	pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, swpNoMoveSize) // HWND_TOPMOST
	pSetWindowPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, swpNoMoveSize) // HWND_NOTOPMOST
	pSetForegroundWindow.Call(hwnd)
}

// SetTitleBarTheme colours the native title bar to match the app theme (Windows 10 20H1+/11).
func SetTitleBarTheme(hwnd uintptr, dark bool) {
	if pDwmSetWindowAttribute.Find() != nil {
		return
	}
	var on int32
	caption := uint32(0x00FFFFFF)
	text := uint32(0x00312018)
	if dark {
		on = 1
		caption = 0x00211814 // #141821 in BGR
		text = 0x00F2EBE8
	}
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&on)), 4)
	pDwmSetWindowAttribute.Call(hwnd, 19, uintptr(unsafe.Pointer(&on)), 4)
	pDwmSetWindowAttribute.Call(hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
	pDwmSetWindowAttribute.Call(hwnd, 36, uintptr(unsafe.Pointer(&text)), 4)
}

// ShellOpen opens a file, folder or URL with its default program.
func ShellOpen(target string) error {
	// ShellExecute wants COM on the calling thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := pCoInitializeEx.Call(0, 0x2|0x4); int32(hr) >= 0 {
		defer pCoUninitialize.Call()
	}
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u(target))), 0, 0, 1)
	if r <= 32 {
		return syscall.Errno(r)
	}
	return nil
}

// Reveal opens Explorer with the file selected.
func Reveal(p string) error {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + p + `"`}
	return cmd.Start()
}

// PowerShell runs a script without showing a console and returns its stdout.
func PowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-STA", "-EncodedCommand", encodePS("[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+script))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// PSQuote quotes a string for a single-quoted PowerShell literal.
func PSQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func KnownFolder(id *windows.KNOWNFOLDERID) string {
	p, err := windows.KnownFolderPath(id, 0)
	if err != nil {
		return ""
	}
	return p
}

func FlashWindow(hwnd uintptr) { pFlashWindow.Call(hwnd, 1) }
