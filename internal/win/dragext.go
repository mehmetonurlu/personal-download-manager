//go:build windows

package win

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pOleInitialize    = ole32.NewProc("OleInitialize")
	pOleUninitialize  = ole32.NewProc("OleUninitialize")
	pSHDoDragDrop     = shell32.NewProc("SHDoDragDrop")
	pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	pGetAncestor      = user32.NewProc("GetAncestor")
	pWindowFromPoint  = user32.NewProc("WindowFromPoint")

	bhidDataObject = windows.GUID{Data1: 0xB8C0BD9F, Data2: 0xED24, Data3: 0x455C, Data4: [8]byte{0x83, 0xE6, 0xD5, 0x39, 0x0C, 0x4F, 0xE8, 0xC4}}
	iidIDataObject = windows.GUID{Data1: 0x0000010E, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

func hresult(hr uintptr) string { return fmt.Sprintf("0x%08X", uint32(hr)) }

// mouseDown reports whether the main mouse button is held down.
func mouseDown() bool {
	vk := uintptr(1) // VK_LBUTTON: the physical left button
	if r, _, _ := pGetSystemMetrics.Call(23 /*SM_SWAPBUTTON*/); r != 0 {
		vk = 2
	}
	r, _, _ := pGetAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}

// fileDataObject returns the shell's data object for a file or folder: the same one Explorer
// drags, with the path as CF_HDROP. COM must be initialised on the calling thread.
func fileDataObject(path string) (*comObj, error) {
	var item, data *comObj
	hr, _, _ := pSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(u(path))), 0, uintptr(unsafe.Pointer(&iidIShellItem)), uintptr(unsafe.Pointer(&item)))
	if int32(hr) < 0 || item == nil {
		return nil, errors.New("SHCreateItemFromParsingName: " + hresult(hr))
	}
	defer item.release()
	hr = item.call(3, 0, uintptr(unsafe.Pointer(&bhidDataObject)), uintptr(unsafe.Pointer(&iidIDataObject)), uintptr(unsafe.Pointer(&data))) // BindToHandler
	if int32(hr) < 0 || data == nil {
		return nil, errors.New("IDataObject: " + hresult(hr))
	}
	return data, nil
}

// dropSource is the IDropSource of the drag: it tells OLE when the drag is over. It looks at the
// mouse itself: the shell's own drop source only knows the buttons this thread has heard of, but
// the button was pressed in WebView2, which runs in another process.
type dropSource struct{ vtbl *dropSourceVtbl }

type dropSourceVtbl struct{ queryInterface, addRef, release, queryContinueDrag, giveFeedback uintptr }

const dragDrop, dragCancel, dragDefaultCursors = 0x00040100, 0x00040101, 0x00040102 // DRAGDROP_S_…

// one object for the whole program (never freed), so counting references is not needed
var theDropSource = sync.OnceValue(func() *dropSource {
	iidIUnknown := windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIDropSource := windows.GUID{Data1: 0x00000121, Data4: iidIUnknown.Data4}
	one := func(this uintptr) uintptr { return 1 }
	return &dropSource{&dropSourceVtbl{
		queryInterface: windows.NewCallback(func(this uintptr, iid *windows.GUID, out *uintptr) uintptr {
			if *iid == iidIUnknown || *iid == iidIDropSource {
				*out = this
				return 0
			}
			*out = 0
			return 0x80004002 // E_NOINTERFACE
		}),
		addRef:  windows.NewCallback(one),
		release: windows.NewCallback(one),
		queryContinueDrag: windows.NewCallback(func(this, escape, keys uintptr) uintptr {
			switch {
			case uint32(escape) != 0:
				return dragCancel
			case !mouseDown():
				return dragDrop
			}
			return 0
		}),
		giveFeedback: windows.NewCallback(func(this, effect uintptr) uintptr { return dragDefaultCursors }),
	}}
})

// DragFolder lets the user drop a folder on another program. The mouse button must be held
// down; it returns when the button is released. dropped means that another window took it.
// Must run on the thread of hwnd: OLE takes the mouse over from there.
func DragFolder(hwnd uintptr, path string) (dropped bool, err error) {
	if !mouseDown() {
		return false, errors.New(Tr("The mouse button was released too early. Hold it down while you drag."))
	}
	// the thread already runs COM for WebView2; OLE's drag and drop needs its own start
	hr, _, _ := pOleInitialize.Call(0)
	if int32(hr) < 0 {
		return false, errors.New("OleInitialize: " + hresult(hr))
	}
	defer pOleUninitialize.Call()
	data, err := fileDataObject(path)
	if err != nil {
		return false, err
	}
	defer data.release()
	const copyEffect, linkEffect = 1, 4
	var effect uint32
	hr, _, _ = pSHDoDragDrop.Call(hwnd, uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(theDropSource())), copyEffect|linkEffect, uintptr(unsafe.Pointer(&effect)))
	switch uint32(hr) {
	case dragDrop:
		// the effect says little: Chrome reports none for a folder it did load
		return !overWindow(hwnd), nil
	case dragCancel:
		return false, nil
	}
	return false, errors.New("SHDoDragDrop: " + hresult(hr))
}

// overWindow reports whether the pointer is over hwnd (or something inside it).
func overWindow(hwnd uintptr) bool {
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	h, _, _ := pWindowFromPoint.Call(uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32) // POINT by value
	root, _, _ := pGetAncestor.Call(h, 2 /*GA_ROOT*/)
	return root == hwnd
}
