//go:build windows

package win

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// These run on Windows or in Wine:
//
//	GOOS=windows go test -c -o win.test.exe ./internal/win && wine win.test.exe -test.v
//
// The ones that move the mouse, type or change settings only run with PDM_TEST_DESKTOP=1.
func desktop(t *testing.T) {
	if os.Getenv("PDM_TEST_DESKTOP") == "" {
		t.Skip("set PDM_TEST_DESKTOP=1 to run it (it uses the mouse, the keyboard and the registry)")
	}
}

func TestFileDataObjectHoldsTheFolder(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := pOleInitialize.Call(0); int32(hr) < 0 {
		t.Fatal("OleInitialize", hresult(hr))
	}
	defer pOleUninitialize.Call()
	tmp, err := filepath.EvalSymlinks(t.TempDir()) // the shell answers with the long form of RUNNER~1
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(tmp, "eklenti ğüşİ", "chrome")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := fileDataObject(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer data.release()
	type formatEtc struct {
		format  uint16
		target  uintptr
		aspect  uint32
		index   int32
		mediums uint32
	}
	type stgMedium struct {
		medium uint32
		handle uintptr
		free   uintptr
	}
	const cfHDrop = 15
	fe := formatEtc{format: cfHDrop, aspect: 1, index: -1, mediums: 1}
	if hr := data.call(5, uintptr(unsafe.Pointer(&fe))); hr != 0 { // QueryGetData
		t.Fatal("QueryGetData(CF_HDROP)", hresult(hr))
	}
	var m stgMedium
	if hr := data.call(3, uintptr(unsafe.Pointer(&fe)), uintptr(unsafe.Pointer(&m))); int32(hr) < 0 { // GetData
		t.Fatal("GetData", hresult(hr))
	}
	defer ole32.NewProc("ReleaseStgMedium").Call(uintptr(unsafe.Pointer(&m)))
	query := shell32.NewProc("DragQueryFileW")
	if n, _, _ := query.Call(m.handle, 0xFFFFFFFF, 0, 0); n != 1 {
		t.Fatalf("%d files", n)
	}
	var buf [1024]uint16
	query.Call(m.handle, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if got := windows.UTF16ToString(buf[:]); got != dir {
		t.Fatalf("got %q, want %q", got, dir)
	}
	if _, err := fileDataObject(dir + `\missing`); err == nil {
		t.Error("a missing folder must be an error")
	}
}

func TestMarkFromInternet(t *testing.T) {
	p := filepath.Join(t.TempDir(), "kurulum ğ.exe")
	if err := os.WriteFile(p, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	os.Chtimes(p, old, old)
	if err := MarkFromInternet(p, "https://a:b@example.com/x.exe?t=1", ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p + ":Zone.Identifier"); string(b) != "[ZoneTransfer]\r\nZoneId=3\r\nHostUrl=https://example.com/x.exe\r\n" {
		t.Errorf("stream: %q", b)
	}
	if b, _ := os.ReadFile(p); string(b) != "MZ" {
		t.Errorf("the file itself changed: %q", b)
	}
	if st, _ := os.Stat(p); !st.ModTime().Equal(old) {
		t.Errorf("the date changed: %v", st.ModTime())
	}
	if MarkFromInternet(p+"x", "", "") == nil {
		t.Error("a missing file must be an error")
	}
}

func TestSystemLang(t *testing.T) {
	want := os.Getenv("PDM_TEST_LANG")
	if got := SystemLang(); (want != "" && got != want) || (got != "en" && got != "tr") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSystemProxyFromRegistry(t *testing.T) {
	desktop(t)
	// where Windows' own settings pages store it
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings\Connections`, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	const name = "DefaultConnectionSettings"
	if old, _, err := k.GetBinaryValue(name); err == nil {
		defer k.SetBinaryValue(name, old)
	} else {
		defer k.DeleteValue(name)
	}
	set := func(on uint32, server, bypass, pac string) {
		flags := 1 | on*2
		if pac != "" {
			flags |= 4
		}
		b := binary.LittleEndian.AppendUint32(nil, 0x46)
		b = binary.LittleEndian.AppendUint32(b, 1)
		b = binary.LittleEndian.AppendUint32(b, flags)
		for _, v := range []string{server, bypass, pac} {
			b = append(binary.LittleEndian.AppendUint32(b, uint32(len(v))), v...)
		}
		k.SetBinaryValue(name, append(b, make([]byte, 32)...))
		sysProxy.Lock()
		sysProxy.readAt, sysProxy.auto = time.Time{}, nil
		sysProxy.Unlock()
	}
	check := func(addr, want string) {
		t.Helper()
		u, _ := url.Parse(addr)
		start := time.Now()
		p, err := SystemProxy(u)
		got := ""
		if p != nil {
			got = p.String()
		}
		if err != nil || got != want {
			t.Errorf("%s → %q (%v), want %q", addr, got, err, want)
		}
		if d := time.Since(start); d > pacWait+500*time.Millisecond {
			t.Errorf("%s took %v", addr, d)
		}
	}
	set(1, "proxy.corp:8080", "*.corp.local;<local>", "")
	check("https://example.com/", "http://proxy.corp:8080")
	check("https://x.corp.local/", "")
	check("http://nas/", "")
	check("http://127.0.0.1:41730/", "")
	set(1, "http=a:1;https=b:2", "", "")
	check("https://example.com/", "http://b:2")
	set(0, "proxy.corp:8080", "", "")
	check("https://example.com/", "")
	// a proxy script
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
		io.WriteString(w, `function FindProxyForURL(url, host) { return host == "direct.com" ? "DIRECT" : "PROXY script:3128; DIRECT"; }`)
	}))
	set(1, "proxy.corp:8080", "", "http://"+l.Addr().String()+"/proxy.pac")
	check("https://example.com/", "http://script:3128")
	check("https://direct.com/", "")
	// a script that cannot be loaded: the manual proxy applies, without a long wait
	set(1, "proxy.corp:8080", "", "http://127.0.0.1:9/proxy.pac")
	check("https://example.com/", "http://proxy.corp:8080")
}

// pump runs f on a thread with a message loop until it returns.
func pump(t *testing.T, f func()) {
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	var msg [6]uintptr
	peek, dispatch, translate := user32.NewProc("PeekMessageW"), user32.NewProc("DispatchMessageW"), user32.NewProc("TranslateMessage")
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		for {
			r, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
			if r == 0 {
				break
			}
			translate.Call(uintptr(unsafe.Pointer(&msg)))
			dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
		select {
		case <-done:
			return
		default:
		}
	}
	t.Error("timed out")
}

func editWindow(title string, x, y, w, h int) uintptr {
	const visibleOverlapped = 0x10CF0000
	r, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u("EDIT"))), uintptr(unsafe.Pointer(u(title))), visibleOverlapped, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, 0, 0)
	return r
}

func TestTypingAndPlacing(t *testing.T) {
	desktop(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a, b := editWindow("a", 10, 10, 300, 200), editWindow("", 50, 50, 300, 200)
	defer user32.NewProc("DestroyWindow").Call(a)
	defer user32.NewProc("DestroyWindow").Call(b)
	exe, _ := os.Executable()
	if list := programWindows(exe, "Edit"); len(list) != 1 || list[0] != a {
		t.Errorf("own windows with a title: %v, want [%v]", list, a)
	}
	pump(t, func() {
		if !browseTo(b, "chrome://extensions", false) {
			t.Error("the keys were not sent")
		}
		time.Sleep(300 * time.Millisecond)
	})
	var buf [100]uint16
	user32.NewProc("GetWindowTextW").Call(b, uintptr(unsafe.Pointer(&buf[0])), 100)
	if got := windows.UTF16ToString(buf[:]); got != "chrome://extensions" {
		t.Errorf("typed %q", got)
	}
	pShowWindow.Call(b, 3) // maximised, like a browser often is
	pump(t, func() { PlaceBeside(a, b, 400, 300); time.Sleep(300 * time.Millisecond) })
	var ra, rb rect
	pGetWindowRect.Call(a, uintptr(unsafe.Pointer(&ra)))
	pGetWindowRect.Call(b, uintptr(unsafe.Pointer(&rb)))
	sw, sh := ScreenSize()
	if ra.Right-ra.Left != 400 || rb.Left != ra.Right || int(rb.Right) != sw || int(rb.Bottom) > sh || int(rb.Bottom) < sh*3/4 /* the taskbar */ || isZoomed(b) {
		t.Errorf("screen %d×%d: %v %v", sw, sh, ra, rb)
	}
}

func TestDragFolder(t *testing.T) {
	desktop(t)
	if windows.NewLazySystemDLL("ntdll.dll").NewProc("wine_get_version").Find() == nil {
		t.Skip("Wine's SHDoDragDrop needs a drop source; Windows brings its own")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h := editWindow("source", 10, 10, 200, 200)
	defer user32.NewProc("DestroyWindow").Call(h)
	if _, err := DragFolder(h, t.TempDir()); err == nil {
		t.Error("no button is pressed: it must refuse")
	}
	mouse := user32.NewProc("mouse_event")
	setPos := user32.NewProc("SetCursorPos")
	setPos.Call(100, 100)
	mouse.Call(2, 0, 0, 0, 0)
	if !mouseDown() {
		t.Fatal("mouseDown is false while the button is held")
	}
	go func() {
		for i := 0; i < 10; i++ {
			time.Sleep(80 * time.Millisecond)
			setPos.Call(uintptr(100+i*60), 150)
		}
		mouse.Call(4, 0, 0, 0, 0)
		time.Sleep(80 * time.Millisecond)
		setPos.Call(701, 150)
	}()
	start := time.Now()
	dropped, err := DragFolder(h, t.TempDir())
	t.Logf("dropped=%v err=%v after %v", dropped, err, time.Since(start))
	if err != nil {
		t.Error(err)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("it did not wait for the button")
	}
}
