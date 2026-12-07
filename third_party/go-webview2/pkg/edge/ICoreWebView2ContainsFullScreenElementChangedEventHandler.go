package edge

// PDM addition: ContainsFullScreenElementChanged lets the host make its window fill the
// screen when the page asks for full screen (a video player's full-screen button).
// Without a handler WebView2 only makes the element fill the WebView's own bounds.

type _ICoreWebView2ContainsFullScreenElementChangedEventHandlerVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

type ICoreWebView2ContainsFullScreenElementChangedEventHandler struct {
	vtbl *_ICoreWebView2ContainsFullScreenElementChangedEventHandlerVtbl
	impl _ICoreWebView2ContainsFullScreenElementChangedEventHandlerImpl
}

func _ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownQueryInterface(this *ICoreWebView2ContainsFullScreenElementChangedEventHandler, refiid, object uintptr) uintptr {
	return this.impl.QueryInterface(refiid, object)
}

func _ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownAddRef(this *ICoreWebView2ContainsFullScreenElementChangedEventHandler) uintptr {
	return this.impl.AddRef()
}

func _ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownRelease(this *ICoreWebView2ContainsFullScreenElementChangedEventHandler) uintptr {
	return this.impl.Release()
}

func _ICoreWebView2ContainsFullScreenElementChangedEventHandlerInvoke(this *ICoreWebView2ContainsFullScreenElementChangedEventHandler, sender *ICoreWebView2, args uintptr) uintptr {
	return this.impl.ContainsFullScreenElementChanged(sender, args)
}

type _ICoreWebView2ContainsFullScreenElementChangedEventHandlerImpl interface {
	_IUnknownImpl
	ContainsFullScreenElementChanged(sender *ICoreWebView2, args uintptr) uintptr
}

var _ICoreWebView2ContainsFullScreenElementChangedEventHandlerFn = _ICoreWebView2ContainsFullScreenElementChangedEventHandlerVtbl{
	_IUnknownVtbl{
		NewComProc(_ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownQueryInterface),
		NewComProc(_ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownAddRef),
		NewComProc(_ICoreWebView2ContainsFullScreenElementChangedEventHandlerIUnknownRelease),
	},
	NewComProc(_ICoreWebView2ContainsFullScreenElementChangedEventHandlerInvoke),
}

func newICoreWebView2ContainsFullScreenElementChangedEventHandler(impl _ICoreWebView2ContainsFullScreenElementChangedEventHandlerImpl) *ICoreWebView2ContainsFullScreenElementChangedEventHandler {
	return &ICoreWebView2ContainsFullScreenElementChangedEventHandler{
		vtbl: &_ICoreWebView2ContainsFullScreenElementChangedEventHandlerFn,
		impl: impl,
	}
}
