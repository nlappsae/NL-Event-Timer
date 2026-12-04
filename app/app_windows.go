//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const (
	controlClass = "NLTimerControl"
	displayClass = "NLTimerDisplay"

	timerPush  = 1 // 50 ms: send the state to the screens when it changed
	timerScan  = 2 // 2 s: monitor scan + info push
	timerWatch = 3 // 1 s: watchdog (screen heartbeats, sleep detection)

	logFileName   = "NL Event Timer log.txt"
	crashFileName = "NL Event Timer crash.txt"

	beatTimeout  = 10 * time.Second // a screen silent this long is reloaded
	loadTimeout  = 30 * time.Second // …but a page that is still loading gets this long
	fixInterval  = 3 * time.Second  // shortest gap between two recoveries of one screen
	fixSlowAfter = 3                // after this many failed recoveries, retry slowly…
	fixSlowGap   = 15 * time.Second // …at this pace
)

// view is one of the two screens (output display, control window): a
// window with a WebView2 inside. It can be reloaded or rebuilt at any time
// without touching the timer itself.
type view struct {
	name string
	idx  uintptr
	hwnd uintptr
	c    *edge.Chromium
	html string
	bg   [3]uint8

	lastSent string    // last state sent, to skip identical pushes
	lastBg   string    // background picture token the page has ("\x00" = unknown)
	lastBeat time.Time // last sign of life from the page
	loading  bool      // page was (re)loaded and has not answered yet
	strikes  int       // recoveries since the last sign of life
	lastFix  time.Time
	want     int // recovery waiting for its turn: 0 none, 1 reload, 2 rebuild
}

type app struct {
	e      *Engine
	store  *Store
	remote *Remote

	hControl, hDisplay uintptr
	vDisplay, vControl *view
	views              []*view
	dataPath           string
	ready              bool
	quitting           bool
	fixing             *view // the screen being recovered right now, if any
	supervised         bool
	notice             string // shown once in the control window (e.g. "countdown resumed")

	placement string // current output placement key, to avoid re-applying
	lastScan  string
	lastInfo  string

	lastWatch time.Time // watchdog: steady clock at the last tick
	lastTick  uint64    // watchdog: Windows tick count at the last tick

	stopPersist chan struct{}
	persistDone chan struct{}
	shutOnce    sync.Once
}

var theApp *app

func main() {
	// The window, its messages and WebView2 all belong to this one thread.
	runtime.LockOSThread()

	if supervise() {
		return
	}
	supervised := hasArg(appFlag)

	logFile := startLog()
	defer func() {
		if r := recover(); r != nil {
			log.Printf("CRASH: %v\n%s", r, debug.Stack())
			if supervised {
				os.Exit(exitPanic) // the supervisor restarts the app at once
			}
			messageBox(0, fmt.Sprintf("NL Event Timer stopped because of an error:\n\n%v\n\nDetails were saved to:\n%s", r, logFile), "NL Event Timer", mbOK|mbIconError)
			os.Exit(1)
		}
	}()
	log.Printf("NL Event Timer %s starting (supervised=%v)", AppVersion, supervised)

	// Only one copy may run: a second launch brings the first to the front.
	if _, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(u16("Local\\NLTimer.SingleInstance")))); err == windows.ERROR_ALREADY_EXISTS {
		if h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(u16(controlClass))), 0); h != 0 {
			if r, _, _ := pIsIconic.Call(h); r != 0 {
				pShowWindow.Call(h, swRestore)
			}
			pSetForegroundWindow.Call(h)
		}
		return
	}

	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	log.Printf("WebView2 runtime: %q err=%v", v, err)
	if err != nil || v == "" {
		if messageBox(0, "NL Event Timer needs the Microsoft Edge WebView2 Runtime, which is not installed on this computer.\n\n"+
			"It is free from Microsoft and already included in Windows 11 and most Windows 10 PCs.\n\nOpen the download page now?",
			"NL Event Timer", mbYesNo|mbIconWarning) == idYes {
			openURL("https://developer.microsoft.com/microsoft-edge/webview2/#download-section")
		}
		return
	}

	keepAwake()
	raisePriority()

	store := NewStore()
	s := store.Load()
	a := &app{e: NewEngine(s), store: store, supervised: supervised}
	theApp = a
	a.e.OnSettings = store.SaveSoon
	a.e.OnDisplay = func(string) { pPostMessageW.Call(a.hControl, wmAppDisplay, 0, 0) }

	// Pick up a countdown that was interrupted by a crash, a forced restart
	// or a power cut.
	if rs, ok := store.LoadRun(); ok {
		if msg := a.e.Restore(rs); msg != "" {
			a.notice = "Picked up where NL Event Timer left off: " + msg + "."
			log.Printf("run state: %s", msg)
		}
	}
	a.stopPersist, a.persistDone = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(a.persistDone)
		PersistRunState(a.e, store, a.stopPersist)
	}()

	displayHTML, controlHTML := BuildPages()

	a.remote = NewRemote(a.e)
	a.remote.Info = a.info
	a.remote.Store = store
	a.remote.Start(s.TCPPort, s.HTTPPort, []byte(displayHTML), []byte(controlHTML))

	log.Printf("settings: %s  tcp=%d (%s)  http=%d (%s)", store.Path(), s.TCPPort, a.remote.TCPError, s.HTTPPort, a.remote.HTTPError)
	if err := a.createWindows(displayHTML, controlHTML); err != nil {
		log.Printf("startup failed: %v", err)
		messageBox(0, "NL Event Timer could not start: "+err.Error()+"\n\nDetails: "+logFile, "NL Event Timer", mbOK|mbIconError)
		a.shutdown(false)
		return
	}
	log.Printf("windows ready")
	a.ready = true
	for _, v := range a.views {
		a.load(v)
	}
	a.scanDisplays(true)
	a.lastWatch, a.lastTick = time.Now(), tickCount()
	pSetTimer.Call(a.hControl, timerPush, 50, 0)
	pSetTimer.Call(a.hControl, timerScan, 2000, 0)
	pSetTimer.Call(a.hControl, timerWatch, 1000, 0)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	// Closed on purpose: the next start is a clean one.
	a.shutdown(true)
	log.Printf("NL Event Timer closed normally")
	os.Exit(0)
}

// shutdown writes everything to disk. clearRun is true when the operator
// closed NL Event Timer on purpose; when Windows is shutting down or restarting
// it is false, so the countdown is picked up again at the next start.
func (a *app) shutdown(clearRun bool) {
	a.shutOnce.Do(func() {
		a.store.Flush()
		a.store.Save(a.e.Settings())
		close(a.stopPersist)
		select {
		case <-a.persistDone:
		case <-time.After(time.Second):
		}
		if clearRun {
			a.store.ClearRun()
		} else {
			a.store.SaveRun(a.e.RunState())
		}
	})
}

// startLog sends the log to a size-capped file next to the settings file,
// and Go's own crash report (for errors nothing can catch) to a second file.
func startLog() string {
	dir := filepath.Dir(NewStore().Path())
	p := filepath.Join(dir, logFileName)
	c, err := openCapLog(p, logMaxSize)
	if err != nil {
		return "(no log file)"
	}
	log.SetOutput(c)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	cp := filepath.Join(dir, crashFileName)
	if fi, err := os.Stat(cp); err == nil && fi.Size() > 256*1024 {
		_ = os.Remove(cp)
	}
	if f, err := os.OpenFile(cp, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	}
	return p
}

func (a *app) info() any {
	return map[string]any{
		"addresses": LocalAddresses(), "tcpPort": a.e.Settings().TCPPort, "httpPort": a.e.Settings().HTTPPort,
		"tcpError": a.remote.TCPError, "httpError": a.remote.HTTPError,
		"settingsPath": a.store.Path(), "version": AppVersion, "notice": a.notice,
	}
}

func (a *app) createWindows(displayHTML, controlHTML string) error {
	hinst := moduleHandle()
	icon, _, _ := pLoadImageW.Call(hinst, 1, 1 /*IMAGE_ICON*/, 0, 0, 0x40 /*LR_DEFAULTSIZE*/ |0x8000 /*LR_SHARED*/)
	cursor, _, _ := pLoadImageW.Call(0, 32512 /*IDC_ARROW*/, 2 /*IMAGE_CURSOR*/, 0, 0, 0x40|0x8000)
	black, _, _ := pGetStockObject.Call(4 /*BLACK_BRUSH*/)
	for _, cls := range []string{controlClass, displayClass} {
		wc := wndClassExW{
			lpfnWndProc:   wndProcCb,
			hInstance:     hinst,
			hIcon:         icon,
			hIconSm:       icon,
			hCursor:       cursor,
			hbrBackground: black,
			lpszClassName: u16(cls),
		}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			return fmt.Errorf("register window class: %v", err)
		}
	}

	// Output window first (without taking focus), then the control window.
	a.hDisplay, _, _ = pCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(u16(displayClass))),
		uintptr(unsafe.Pointer(u16("NL Event Timer Output"))), wsPopup|wsClipChildren, 0, 0, 960, 540, 0, 0, hinst, 0)
	if a.hDisplay == 0 {
		return fmt.Errorf("could not create the output window")
	}
	a.placeOutput(true)

	// Open at the design size if it fits the main screen, otherwise as large
	// as the screen allows (the interface scales itself to whatever size
	// the window ends up). On small screens it opens maximised.
	scale := float64(dpiForWindow(0)) / 96
	w, h := int(1280*scale), int(860*scale)
	wx, wy, ww, wh := 0, 0, 0, 0
	if r, ok := workArea(); ok {
		wx, wy, ww, wh = int(r.Left), int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top)
	} else {
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		ww, wh = int(sw), int(sh)
	}
	maximise := w > ww || h > wh
	if w > ww*96/100 {
		w = ww * 96 / 100
	}
	if h > wh*96/100 {
		h = wh * 96 / 100
	}
	x, y := wx+(ww-w)/2, wy+(wh-h)/2
	a.hControl, _, _ = pCreateWindowExW.Call(wsExAppWindow, uintptr(unsafe.Pointer(u16(controlClass))),
		uintptr(unsafe.Pointer(u16("NL Event Timer "+AppVersion))), wsOverlappedWindow|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hinst, 0)
	if a.hControl == 0 {
		return fmt.Errorf("could not create the control window")
	}
	log.Printf("control window %dx%d (work area %dx%d, scale %.2f, maximised %v)", w, h, ww, wh, scale, maximise)
	if maximise {
		pShowWindow.Call(a.hControl, swMaximize)
	} else {
		pShowWindow.Call(a.hControl, swShow)
	}
	pUpdateWindow.Call(a.hControl)

	a.dataPath = filepath.Join(os.Getenv("LOCALAPPDATA"), "NL Event Timer", "WebView2")
	if os.Getenv("LOCALAPPDATA") == "" {
		a.dataPath = filepath.Join(os.TempDir(), "NL Event Timer WebView2")
	}

	a.vDisplay = &view{name: "output", idx: 0, hwnd: a.hDisplay, html: displayHTML, bg: [3]uint8{0, 0, 0}}
	a.vControl = &view{name: "control", idx: 1, hwnd: a.hControl, html: controlHTML, bg: [3]uint8{0x12, 0x14, 0x19}}
	a.views = []*view{a.vDisplay, a.vControl}
	for _, v := range a.views {
		c, err := a.newChromium(v)
		if err != nil {
			return err
		}
		v.c = c
	}
	a.vControl.c.Focus()
	return nil
}

// newChromium starts a WebView2 inside v's window. It is used at startup
// and again whenever a screen has to be rebuilt.
func (a *app) newChromium(v *view) (*edge.Chromium, error) {
	c := edge.NewChromium()
	c.DataPath = a.dataPath
	c.EmbedTimeout = 30 * time.Second
	c.SetErrorCallback(func(err error) {
		logEvery("wv:"+v.name+":"+err.Error(), 30*time.Second, "webview2 (%s): %v", v.name, err)
	})
	c.MessageCallback = func(m string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		if v.c == c { // ignore anything from a screen that was replaced
			a.onMessage(v, m)
		}
	}
	c.ProcessFailedCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2ProcessFailedEventArgs) {
		if v.c != c {
			return
		}
		kind := uintptr(99)
		if args != nil {
			if k, err := args.GetProcessFailedKind(); err == nil {
				kind = uintptr(k)
			}
		}
		// Recover from the message loop, not from inside WebView2's own callback.
		pPostMessageW.Call(a.hControl, wmAppRecover, v.idx, kind)
	}
	if !c.Embed(v.hwnd) {
		if c.EmbedQuit {
			pPostQuitMessage.Call(0) // pass the quit request on to the main loop
		}
		if c.EmbedError != nil {
			return nil, fmt.Errorf("WebView2 could not start: %v", c.EmbedError)
		}
		return nil, fmt.Errorf("WebView2 could not start")
	}
	c.SetBackgroundColour(v.bg[0], v.bg[1], v.bg[2], 255)
	if st, err := c.GetSettings(); err == nil {
		_ = st.PutAreDevToolsEnabled(false)
		_ = st.PutAreDefaultContextMenusEnabled(false)
		_ = st.PutIsZoomControlEnabled(false)
		_ = st.PutIsStatusBarEnabled(false)
		_ = st.PutAreBrowserAcceleratorKeysEnabled(false)
		_ = st.PutIsPinchZoomEnabled(false)
		_ = st.PutIsSwipeNavigationEnabled(false)
	}
	c.Resize()
	return c, nil
}

// load (re)loads v's page. The page announces itself when it is up and is
// then sent the full state.
func (a *app) load(v *view) {
	if !v.c.Alive() {
		return
	}
	v.c.NavigateToString(v.html)
	v.lastSent = ""
	v.lastBg = "\x00"
	v.lastBeat = time.Now()
	v.loading = true
}

// fix brings a failed screen back: a reload if the page is merely stuck, a
// complete rebuild if its WebView2 is gone. The timer keeps running
// throughout, so the screen comes back showing the right time.
func (a *app) fix(v *view, rebuild bool, why string) {
	if a.quitting || !a.ready {
		return
	}
	gap := fixInterval
	if v.strikes >= fixSlowAfter {
		gap = fixSlowGap
	}
	if a.fixing == v {
		return // already being recovered
	}
	if a.fixing != nil || time.Since(v.lastFix) < gap {
		// Not now: remember it for the watchdog's next round.
		if rebuild {
			v.want = 2
		} else if v.want == 0 {
			v.want = 1
		}
		return
	}
	a.fixing = v
	defer func() { a.fixing = nil }()
	if v.want == 2 {
		rebuild = true
	}
	v.want = 0
	v.lastFix = time.Now()
	v.strikes++
	if rebuild || !v.c.Alive() {
		log.Printf("%s screen %s: rebuilding it (attempt %d)", v.name, why, v.strikes)
		old := v.c
		v.c = nil
		old.Dispose()
		c, err := a.newChromium(v)
		if err != nil {
			log.Printf("%s screen could not be rebuilt: %v", v.name, err)
			v.lastBeat = time.Now()
			return
		}
		v.c = c
	} else {
		log.Printf("%s screen %s: reloading it (attempt %d)", v.name, why, v.strikes)
	}
	a.load(v)
	if v == a.vControl {
		a.lastInfo = ""
	}
}

// watch runs once a second. It notices time lost to sleep, asks both
// screens for a sign of life, and recovers a screen that stays silent.
func (a *app) watch() {
	now, tc := time.Now(), tickCount()
	if a.lastTick != 0 && tc > a.lastTick {
		real := time.Duration(tc-a.lastTick) * time.Millisecond // counts through sleep
		steady := now.Sub(a.lastWatch)                          // may stand still in sleep
		if missing := real - steady; missing > 2*time.Second && missing < 30*24*time.Hour {
			a.e.AdvanceBy(missing)
			log.Printf("the computer was asleep for %s; the countdown was moved on to match", missing.Round(time.Second))
		}
		if real > 5*time.Second {
			// Just woke up (or the whole system stalled): give the screens
			// a fresh chance before judging them, and re-check the monitors.
			for _, v := range a.views {
				v.lastBeat = now
				v.lastSent = ""
			}
			a.scanDisplays(true)
		}
	}
	a.lastWatch, a.lastTick = now, tc

	for _, v := range a.views {
		switch {
		case !v.c.Alive():
			a.fix(v, true, "is not running")
			continue
		case v.want != 0:
			a.fix(v, v.want == 2, "needs recovery")
			continue
		}
		v.c.Eval("window.nlPing&&window.nlPing()")
		if r, _, _ := pIsIconic.Call(v.hwnd); r != 0 {
			v.lastBeat = now // a minimised window is not judged
			continue
		}
		limit := beatTimeout
		if v.loading {
			limit = loadTimeout // a slow computer may need a while to start a page
		}
		if now.Sub(v.lastBeat) > limit {
			a.fix(v, v.strikes >= 1, "stopped responding")
		}
	}
}

// onMessage handles everything a page sends. Any message is a sign of life.
func (a *app) onMessage(v *view, raw string) {
	v.lastBeat = time.Now()
	v.strikes = 0
	v.loading = false
	var m struct {
		T string `json:"t"`
		C string `json:"c"`
		M string `json:"m"`
		D string `json:"d"`
	}
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	switch m.T {
	case "hb":
	case "ready":
		v.lastSent = ""
		v.lastBg = "\x00"
		a.push()
		if v == a.vControl {
			a.pushInfo(true)
		}
	case "cmd":
		if v == a.vControl {
			_, _ = a.remote.exec(m.C)
			a.push()
		}
	case "bg": // new background picture (data URL), or "" to remove it
		if v == a.vControl {
			res := map[string]any{"ok": true}
			if err := SetBackground(a.e, a.store, m.D); err != nil {
				res = map[string]any{"ok": false, "error": err.Error()}
				log.Printf("background picture: %v", err)
			} else if m.D == "" {
				log.Printf("background picture removed")
			} else {
				log.Printf("background picture set (%s)", a.e.Settings().BgImage)
			}
			b, _ := json.Marshal(res)
			v.c.Eval("window.nlBgResult&&window.nlBgResult(" + string(b) + ")")
			a.push()
		}
	case "focusControl":
		pPostMessageW.Call(a.hControl, wmAppShowControl, 0, 0)
	case "tz": // the page's UTC offset, from Windows' own clock settings
		var t struct {
			O int `json:"o"`
		}
		if json.Unmarshal([]byte(raw), &t) == nil && v == a.vControl && a.e.SetClockOffset(t.O) {
			_, goOff := time.Now().Zone()
			log.Printf("clock: Windows reports UTC%+.2g h; Go's own setting was UTC%+.2g h", float64(t.O)/60, float64(goOff)/3600)
			a.push()
		}
	case "copy": // copy text (the web view address) to the clipboard
		if v == a.vControl && len(m.D) <= 2000 {
			ok := true
			if err := setClipboardText(a.hControl, m.D); err != nil {
				ok = false
				log.Printf("copy to clipboard: %v", err)
			}
			v.c.Eval(fmt.Sprintf("window.nlCopied&&window.nlCopied(%t)", ok))
		}
	case "noticeSeen":
		a.notice = ""
	case "err":
		if len(m.M) > 300 {
			m.M = m.M[:300]
		}
		logEvery("page:"+v.name+":"+m.M, time.Minute, "%s page error: %s", v.name, m.M)
	}
}

// push sends the current state to each screen, but only when it differs
// from what that screen already has.
func (a *app) push() {
	if !a.ready {
		return
	}
	a.e.Tick()
	b, err := json.Marshal(a.e.Snapshot())
	if err != nil {
		return
	}
	state := string(b)
	bgTok := a.e.Settings().BgImage
	for _, v := range a.views {
		if !v.c.Alive() {
			continue
		}
		if v.lastBg != bgTok {
			// The picture goes to the page once, only when it changes.
			url, _ := json.Marshal(a.store.BackgroundDataURL(bgTok))
			v.c.Eval("window.nlBg&&window.nlBg(" + string(url) + ")")
			v.lastBg = bgTok
		}
		if v.lastSent != state {
			v.c.Eval("window.nlUpdate&&window.nlUpdate(" + state + ")")
			v.lastSent = state
		}
	}
}

func (a *app) pushInfo(force bool) {
	if !a.vControl.c.Alive() {
		return
	}
	b, _ := json.Marshal(a.info())
	if !force && string(b) == a.lastInfo {
		return
	}
	a.lastInfo = string(b)
	a.vControl.c.Eval("window.nlInfo&&window.nlInfo(" + string(b) + ")")
}

// scanDisplays refreshes the monitor list and moves the output if needed.
func (a *app) scanDisplays(force bool) {
	list := ListDisplays()
	key, _ := json.Marshal(list)
	if !force && string(key) == a.lastScan {
		return
	}
	a.lastScan = string(key)
	a.placeOutput(false)
}

// chooseDisplay applies the rule: the operator's saved choice if it is
// connected; otherwise, the extended (non-main) display when there is one;
// otherwise none (the output opens as a normal window).
func chooseDisplay(list []DisplayInfo, saved string) (DisplayInfo, bool) {
	if saved != "" {
		for _, d := range list {
			if strings.EqualFold(d.ID, saved) {
				return d, true
			}
		}
	}
	for _, d := range list {
		if !d.Primary {
			return d, true
		}
	}
	return DisplayInfo{}, false
}

func (a *app) placeOutput(force bool) {
	list := ListDisplays()
	target, ok := chooseDisplay(list, a.e.Settings().DisplayDevice)
	active := ""
	var key string
	if ok {
		active = target.ID
		key = fmt.Sprintf("full|%s|%d|%d|%d|%d|%v", target.ID, target.X, target.Y, target.W, target.H, target.Primary)
	} else {
		key = "window"
	}
	a.e.SetDisplays(list, active)
	if !force && key == a.placement {
		return
	}
	a.placement = key
	log.Printf("output: %s (displays: %d)", key, len(list))
	h := a.hDisplay
	if ok {
		// Borderless full screen on the chosen monitor. Topmost unless it is
		// the main screen, so it can never cover the controls by accident.
		ex := uintptr(wsExToolWindow)
		after := hwndTopmost
		if target.Primary {
			after = hwndNoTopmost
		}
		setWindowLong(h, gwlStyle, wsPopup|wsVisible|wsClipChildren)
		setWindowLong(h, gwlExStyle, ex)
		pSetWindowPos.Call(h, after, uintptr(target.X), uintptr(target.Y), uintptr(target.W), uintptr(target.H),
			swpFrameChanged|swpNoActivate|swpShowWindow)
	} else {
		// No extended display: show the output in an ordinary window.
		scale := float64(dpiForWindow(0)) / 96
		setWindowLong(h, gwlStyle, wsOverlappedWindow|wsVisible|wsClipChildren)
		setWindowLong(h, gwlExStyle, wsExAppWindow)
		pSetWindowPos.Call(h, hwndNoTopmost, uintptr(int(60*scale)), uintptr(int(60*scale)), uintptr(int(960*scale)), uintptr(int(580*scale)),
			swpFrameChanged|swpNoActivate|swpShowWindow)
	}
	if a.vDisplay != nil && a.vDisplay.c.Alive() {
		a.vDisplay.c.Resize()
	}
	if a.hControl != 0 && a.ready {
		pSetForegroundWindow.Call(a.hControl)
	}
}

var wndProcCb = syscall.NewCallback(wndProc)

func wndProc(hwnd, msg, wp, lp uintptr) (ret uintptr) {
	defer func() {
		if r := recover(); r != nil {
			logEvery(fmt.Sprintf("wndproc:%#x:%v", msg, r), 10*time.Second,
				"error in window message %#x (contained): %v\n%s", msg, r, debug.Stack())
			ret = 0
		}
	}()
	a := theApp
	if a == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	}
	isControl := hwnd == a.hControl
	var v *view
	switch {
	case isControl:
		v = a.vControl
	case hwnd == a.hDisplay:
		v = a.vDisplay
	}
	alive := v != nil && v.c.Alive()
	switch msg {
	case wmSize:
		if alive {
			v.c.Resize()
		}
		return 0
	case wmMove:
		if alive {
			_ = v.c.NotifyParentWindowPositionChanged()
		}
	case wmActivate, wmSetFocus:
		if isControl && alive && (msg == wmSetFocus || wp&0xFFFF != 0) {
			v.c.Focus()
		}
	case wmGetMinMaxInfo:
		if isControl {
			mmi := (*minMaxInfo)(unsafe.Pointer(lp))
			sc := float64(dpiForWindow(hwnd)) / 96
			mmi.ptMinTrackSize = point{X: int32(640 * sc), Y: int32(440 * sc)}
			return 0
		}
	case wmDpiChanged:
		if isControl {
			r := (*rect)(unsafe.Pointer(lp))
			pSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
			return 0
		}
	case wmTimer:
		if isControl {
			switch wp {
			case timerPush:
				a.push()
			case timerScan:
				a.scanDisplays(false)
				a.pushInfo(false)
			case timerWatch:
				a.watch()
			}
			return 0
		}
	case wmDisplayChange:
		if a.ready {
			a.scanDisplays(true)
		}
	case wmPowerBroadcast:
		// Going to sleep or waking up: let the watchdog take stock right away.
		if a.ready && isControl {
			a.watch()
		}
		return 1
	case wmQueryEndSession:
		return 1 // never hold up a Windows shutdown
	case wmEndSession:
		if wp != 0 {
			// Windows is shutting down or restarting: keep the countdown
			// on disk so it resumes at the next start.
			log.Printf("Windows session ending; saving state")
			a.shutdown(false)
		}
		return 0
	case wmAppRecover:
		if int(wp) < len(a.views) {
			fv := a.views[wp]
			switch lp {
			case 0:
				a.fix(fv, true, "lost its browser process")
			case 1:
				a.fix(fv, false, "lost its drawing process")
			case 2:
				a.fix(fv, false, "reported itself unresponsive")
			default:
				// Helper processes (graphics, utility) restart by themselves.
				logEvery(fmt.Sprintf("procfail:%d:%d", wp, lp), 10*time.Second, "%s screen: a helper process (kind %d) restarted", fv.name, lp)
			}
		}
		return 0
	case wmAppDisplay:
		a.placeOutput(true)
		a.push()
		return 0
	case wmAppShowControl:
		if r, _, _ := pIsIconic.Call(a.hControl); r != 0 {
			pShowWindow.Call(a.hControl, swRestore)
		}
		pSetForegroundWindow.Call(a.hControl)
		return 0
	case wmClose:
		if hwnd == a.hDisplay && !a.quitting {
			return 0 // the output stays up while NL Event Timer runs
		}
		if isControl {
			if a.e.Snapshot().State == StateRunning &&
				messageBox(hwnd, "The timer is running. Quit NL Event Timer?", "NL Event Timer", mbYesNo|mbIconQuest) != idYes {
				return 0
			}
			a.quitting = true
			pDestroyWindow.Call(a.hDisplay)
			pDestroyWindow.Call(hwnd)
			return 0
		}
	case wmDestroy:
		if isControl {
			pPostQuitMessage.Call(0)
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}
