module hizliindir

go 1.23.0

toolchain go1.24.7

require (
	github.com/akavel/rsrc v0.0.0
	github.com/jchv/go-webview2 v0.0.0
	github.com/jchv/go-winloader v0.0.0
	golang.org/x/sys v0.33.0
)

replace (
	github.com/akavel/rsrc => ./third_party/rsrc
	github.com/jchv/go-webview2 => ./third_party/go-webview2
	github.com/jchv/go-winloader => ./third_party/go-winloader
	golang.org/x/sys => ./third_party/sys
)
