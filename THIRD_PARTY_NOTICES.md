# Third-party notices

NL Event Timer is MIT licensed (see [LICENSE](LICENSE)). It includes the following open-source
components, vendored in `app/third_party/`. Each folder keeps its original licence file.

| Component | Used for | Licence | Copyright |
| --- | --- | --- | --- |
| [wailsapp/go-webview2](https://github.com/wailsapp/go-webview2) (modified) | Hosting the WebView2 windows | MIT | © 2020 John Chadwick, portions © 2017 Serge Zaitsev |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | Windows system calls | BSD-3-Clause | © 2009 The Go Authors |
| [tc-hib/winres](https://github.com/tc-hib/winres) | Embedding the icon, version info and manifest (build tool only) | 0BSD | © 2021 Thomas Combeléran |
| [nfnt/resize](https://github.com/nfnt/resize) | Used by winres (build tool only) | ISC | © 2012 Jan Schlicht |

The copy of go-webview2 is changed for stability: a time limit while embedding the browser, a way
to dispose of and health-check a window, and errors reported to the app instead of ending it.

The Companion module depends on
[@companion-module/base](https://github.com/bitfocus/companion-module-base) (MIT, © Bitfocus AS),
which is bundled into the `.tgz` packages.

The app runs on the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/),
which is part of Windows and is not distributed with this project.

The seven-segment digits are drawn by the app's own code (`app/web/seg.js`); no font is bundled.
