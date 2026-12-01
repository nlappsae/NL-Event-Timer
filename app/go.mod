module nltimer

go 1.24

require (
	github.com/tc-hib/winres v0.3.1
	github.com/wailsapp/go-webview2 v0.0.0
	golang.org/x/sys v0.27.0
)

require github.com/nfnt/resize v0.0.0 // indirect

replace (
	github.com/nfnt/resize => ./third_party/resize
	github.com/tc-hib/winres => ./third_party/winres
	github.com/wailsapp/go-webview2 => ./third_party/wails-webview2
	golang.org/x/sys => ./third_party/sys
)
