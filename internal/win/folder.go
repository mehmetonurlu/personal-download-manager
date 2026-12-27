//go:build windows

package win

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	clsidFileOpenDialog = windows.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidIFileOpenDialog  = windows.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	iidIShellItem       = windows.GUID{Data1: 0x43826D1E, Data2: 0xE718, Data3: 0x42EE, Data4: [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

// ErrCancelled is returned when the user closes the folder dialog.
var ErrCancelled = errors.New("")

type comObj struct{ vtbl *[32]uintptr }

// call runs method i of the object. The directive keeps variables whose address is passed
// (converted to uintptr) on the heap, where they don't move during the call.
//
//go:uintptrescapes
func (o *comObj) call(i int, args ...uintptr) uintptr {
	a := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[i], a...)
	return r
}

func (o *comObj) release() { o.call(2) }

// PickFolder shows the modern Windows folder picker.
func PickFolder(owner uintptr, title, start string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitializeEx.Call(0, 0x2|0x4) // APARTMENTTHREADED | DISABLE_OLE1DDE
	if int32(hr) >= 0 {
		defer pCoUninitialize.Call()
	}
	var dlg *comObj
	hr, _, _ = pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, 1 /*CLSCTX_INPROC_SERVER*/, uintptr(unsafe.Pointer(&iidIFileOpenDialog)), uintptr(unsafe.Pointer(&dlg)))
	if int32(hr) < 0 || dlg == nil {
		return pickFolderPS(title, start)
	}
	defer dlg.release()
	var opts uint32
	dlg.call(10, uintptr(unsafe.Pointer(&opts))) // GetOptions
	dlg.call(9, uintptr(opts|0x20|0x40|0x800))   // SetOptions: PICKFOLDERS | FORCEFILESYSTEM | PATHMUSTEXIST
	dlg.call(17, uintptr(unsafe.Pointer(u(title))))
	dlg.call(18, uintptr(unsafe.Pointer(u(Tr("Select folder")))))
	if start != "" {
		var item *comObj
		hr, _, _ := pSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(u(start))), 0, uintptr(unsafe.Pointer(&iidIShellItem)), uintptr(unsafe.Pointer(&item)))
		if int32(hr) >= 0 && item != nil {
			dlg.call(12, uintptr(unsafe.Pointer(item))) // SetFolder
			item.release()
		}
	}
	if hr := dlg.call(3, owner); int32(hr) < 0 { // Show
		if uint32(hr) == 0x800704C7 {
			return "", ErrCancelled
		}
		return "", syscall.Errno(hr)
	}
	var res *comObj
	if hr := dlg.call(20, uintptr(unsafe.Pointer(&res))); int32(hr) < 0 || res == nil { // GetResult
		return "", ErrCancelled
	}
	defer res.release()
	var p *uint16
	if hr := res.call(5, 0x80058000, uintptr(unsafe.Pointer(&p))); int32(hr) < 0 || p == nil { // GetDisplayName(SIGDN_FILESYSPATH)
		return "", errors.New(Tr("could not get the folder path"))
	}
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p), nil
}

func pickFolderPS(title, start string) (string, error) {
	out, err := PowerShell(`Add-Type -AssemblyName System.Windows.Forms; $f=New-Object System.Windows.Forms.Form -Property @{TopMost=$true}; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description=` + PSQuote(title) + `; $d.SelectedPath=` + PSQuote(start) + `; if($d.ShowDialog($f) -eq 'OK'){ $d.SelectedPath }`)
	if err != nil {
		return "", err
	}
	if out == "" {
		return "", ErrCancelled
	}
	return out, nil
}
