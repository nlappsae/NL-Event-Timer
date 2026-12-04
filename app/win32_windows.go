//go:build windows

package main

import (
	"fmt"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")

	pGetStockObject = gdi32.NewProc("GetStockObject")

	pSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	pSetPriorityClass        = kernel32.NewProc("SetPriorityClass")
	pGetCurrentProcess       = kernel32.NewProc("GetCurrentProcess")
	pGetTickCount64          = kernel32.NewProc("GetTickCount64")
	pSystemParametersInfoW   = user32.NewProc("SystemParametersInfoW")

	pRegisterClassExW            = user32.NewProc("RegisterClassExW")
	pCreateWindowExW             = user32.NewProc("CreateWindowExW")
	pDefWindowProcW              = user32.NewProc("DefWindowProcW")
	pShowWindow                  = user32.NewProc("ShowWindow")
	pUpdateWindow                = user32.NewProc("UpdateWindow")
	pGetMessageW                 = user32.NewProc("GetMessageW")
	pTranslateMessage            = user32.NewProc("TranslateMessage")
	pDispatchMessageW            = user32.NewProc("DispatchMessageW")
	pPostQuitMessage             = user32.NewProc("PostQuitMessage")
	pPostMessageW                = user32.NewProc("PostMessageW")
	pSetTimer                    = user32.NewProc("SetTimer")
	pSetWindowPos                = user32.NewProc("SetWindowPos")
	pSetWindowLongPtrW           = user32.NewProc("SetWindowLongPtrW")
	pLoadImageW                  = user32.NewProc("LoadImageW")
	pEnumDisplayMonitors         = user32.NewProc("EnumDisplayMonitors")
	pGetMonitorInfoW             = user32.NewProc("GetMonitorInfoW")
	pMessageBoxW                 = user32.NewProc("MessageBoxW")
	pFindWindowW                 = user32.NewProc("FindWindowW")
	pSetForegroundWindow         = user32.NewProc("SetForegroundWindow")
	pIsIconic                    = user32.NewProc("IsIconic")
	pDestroyWindow               = user32.NewProc("DestroyWindow")
	pGetDpiForWindow             = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem             = user32.NewProc("GetDpiForSystem")
	pGetSystemMetrics            = user32.NewProc("GetSystemMetrics")
	pGetDisplayConfigBufferSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	pQueryDisplayConfig          = user32.NewProc("QueryDisplayConfig")
	pDisplayConfigGetDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")
	pShellExecuteW               = shell32.NewProc("ShellExecuteW")
	pCreateMutexW                = kernel32.NewProc("CreateMutexW")
	pGetModuleHandleW            = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy         = 0x0002
	wmSize            = 0x0005
	wmActivate        = 0x0006
	wmSetFocus        = 0x0007
	wmClose           = 0x0010
	wmGetMinMaxInfo   = 0x0024
	wmTimer           = 0x0113
	wmDisplayChange   = 0x007E
	wmDpiChanged      = 0x02E0
	wmMove            = 0x0003
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
	wmPowerBroadcast  = 0x0218
	wmApp             = 0x8000
	wmAppRecover      = wmApp + 3 // a screen's process failed: wParam = view, lParam = kind
	wmAppDisplay      = wmApp + 1 // output display choice changed
	wmAppShowControl  = wmApp + 2 // bring control window to front

	wsOverlappedWindow = 0x00CF0000
	wsPopup            = 0x80000000
	wsVisible          = 0x10000000
	wsClipChildren     = 0x02000000
	wsExToolWindow     = 0x00000080
	wsExTopmost        = 0x00000008
	wsExAppWindow      = 0x00040000

	swShow           = 5
	swShowNoActivate = 4
	swRestore        = 9
	swMaximize       = 3

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040

	gwlStyle   = -16
	gwlExStyle = -20

	cwUseDefault = 0x80000000

	mbOK          = 0x00000000
	mbYesNo       = 0x00000004
	mbIconError   = 0x00000010
	mbIconQuest   = 0x00000020
	mbIconWarning = 0x00000030
	idYes         = 6

	monitorInfoPrimary = 1
)

var (
	hwndTopmost   = ^uintptr(0)     // (HWND)-1
	hwndNoTopmost = ^uintptr(0) - 1 // (HWND)-2
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type minMaxInfo struct {
	ptReserved     point
	ptMaxSize      point
	ptMaxPosition  point
	ptMinTrackSize point
	ptMaxTrackSize point
}

type monitorInfoExW struct {
	cbSize    uint32
	rcMonitor rect
	rcWork    rect
	dwFlags   uint32
	szDevice  [32]uint16
}

func u16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func moduleHandle() uintptr {
	h, _, _ := pGetModuleHandleW.Call(0)
	return h
}

func messageBox(hwnd uintptr, text, caption string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(caption))), flags)
	return int(r)
}

func openURL(url string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(url))), 0, 0, swShow)
}

func dpiForWindow(hwnd uintptr) int {
	if pGetDpiForWindow.Find() == nil && hwnd != 0 {
		if r, _, _ := pGetDpiForWindow.Call(hwnd); r != 0 {
			return int(r)
		}
	}
	if pGetDpiForSystem.Find() == nil {
		if r, _, _ := pGetDpiForSystem.Call(); r != 0 {
			return int(r)
		}
	}
	return 96
}

func setWindowLong(hwnd uintptr, index int, v uintptr) {
	pSetWindowLongPtrW.Call(hwnd, uintptr(index), v)
}

// ---- monitors ----------------------------------------------------------

type rawMonitor struct {
	device  string
	r       rect
	primary bool
}

var enumMonitorsCb = syscall.NewCallback(func(hmon, hdc, lprc, data uintptr) uintptr {
	list := (*[]rawMonitor)(unsafe.Pointer(data))
	var mi monitorInfoExW
	mi.cbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := pGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); r != 0 {
		*list = append(*list, rawMonitor{
			device:  windows.UTF16ToString(mi.szDevice[:]),
			r:       mi.rcMonitor,
			primary: mi.dwFlags&monitorInfoPrimary != 0,
		})
	}
	return 1
})

// ListDisplays returns the connected monitors, primary first, then left to
// right. Coordinates are physical pixels (the app is per-monitor DPI aware).
func ListDisplays() []DisplayInfo {
	var raw []rawMonitor
	pEnumDisplayMonitors.Call(0, 0, enumMonitorsCb, uintptr(unsafe.Pointer(&raw)))
	names := monitorFriendlyNames()
	out := make([]DisplayInfo, 0, len(raw))
	for _, m := range raw {
		num := strings.TrimPrefix(strings.ToUpper(m.device), `\\.\DISPLAY`)
		w, h := int(m.r.Right-m.r.Left), int(m.r.Bottom-m.r.Top)
		label := fmt.Sprintf("Display %s · %d×%d", num, w, h)
		if n := names[strings.ToUpper(m.device)]; n != "" {
			label += " · " + n
		}
		if m.primary {
			label += " · Main"
		}
		out = append(out, DisplayInfo{ID: m.device, Label: label, Primary: m.primary,
			X: int(m.r.Left), Y: int(m.r.Top), W: w, H: h})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		if out[i].X != out[j].X {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	return out
}

// monitorFriendlyNames maps \\.\DISPLAYn to the monitor's own name (from
// its EDID, e.g. "DELL U2720Q") using the DisplayConfig API. Any failure
// just means no friendly names.
func monitorFriendlyNames() (names map[string]string) {
	names = map[string]string{}
	defer func() { _ = recover() }()
	if pQueryDisplayConfig.Find() != nil {
		return
	}
	const qdcOnlyActivePaths = 2
	const pathSize, modeSize = 72, 64
	var nPaths, nModes uint32
	if r, _, _ := pGetDisplayConfigBufferSizes.Call(qdcOnlyActivePaths, uintptr(unsafe.Pointer(&nPaths)), uintptr(unsafe.Pointer(&nModes))); r != 0 || nPaths == 0 {
		return
	}
	// Generous buffers in case the OS ever returns larger elements.
	paths := make([]byte, int(nPaths)*pathSize*2)
	modes := make([]byte, int(nModes)*modeSize*2+modeSize)
	if r, _, _ := pQueryDisplayConfig.Call(qdcOnlyActivePaths, uintptr(unsafe.Pointer(&nPaths)), uintptr(unsafe.Pointer(&paths[0])),
		uintptr(unsafe.Pointer(&nModes)), uintptr(unsafe.Pointer(&modes[0])), 0); r != 0 {
		return
	}
	type header struct {
		typ       uint32
		size      uint32
		adapterLo uint32
		adapterHi int32
		id        uint32
	}
	type sourceName struct {
		h   header
		gdi [32]uint16
	}
	type targetName struct {
		h             header
		flags         uint32
		outputTech    uint32
		edidMfg       uint16
		edidProduct   uint16
		connectorInst uint32
		friendly      [64]uint16
		devicePath    [128]uint16
	}
	for i := 0; i < int(nPaths); i++ {
		p := paths[i*pathSize:]
		// DISPLAYCONFIG_PATH_SOURCE_INFO: LUID(8) id(4) modeIdx(4) flags(4)
		srcLo := *(*uint32)(unsafe.Pointer(&p[0]))
		srcHi := *(*int32)(unsafe.Pointer(&p[4]))
		srcID := *(*uint32)(unsafe.Pointer(&p[8]))
		// DISPLAYCONFIG_PATH_TARGET_INFO starts at offset 20: LUID(8) id(4)
		tgtLo := *(*uint32)(unsafe.Pointer(&p[20]))
		tgtHi := *(*int32)(unsafe.Pointer(&p[24]))
		tgtID := *(*uint32)(unsafe.Pointer(&p[28]))

		var sn sourceName
		sn.h = header{typ: 1, size: uint32(unsafe.Sizeof(sn)), adapterLo: srcLo, adapterHi: srcHi, id: srcID}
		if r, _, _ := pDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&sn))); r != 0 {
			continue
		}
		var tn targetName
		tn.h = header{typ: 2, size: uint32(unsafe.Sizeof(tn)), adapterLo: tgtLo, adapterHi: tgtHi, id: tgtID}
		if r, _, _ := pDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&tn))); r != 0 {
			continue
		}
		dev := strings.ToUpper(windows.UTF16ToString(sn.gdi[:]))
		if n := strings.TrimSpace(windows.UTF16ToString(tn.friendly[:])); n != "" && dev != "" {
			names[dev] = n
		}
	}
	return
}

// keepAwake tells Windows not to sleep or blank the screens while NL Event Timer
// is open. It applies to the calling (UI) thread for as long as it lives.
func keepAwake() {
	const esContinuous, esSystemRequired, esDisplayRequired = 0x80000000, 0x1, 0x2
	if pSetThreadExecutionState.Find() == nil {
		pSetThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired)
	}
}

// raisePriority runs NL Event Timer a little above normal apps, so slides or
// video playing on the same computer cannot make the countdown stutter.
func raisePriority() {
	const aboveNormalPriorityClass = 0x00008000
	if pSetPriorityClass.Find() == nil && pGetCurrentProcess.Find() == nil {
		h, _, _ := pGetCurrentProcess.Call()
		pSetPriorityClass.Call(h, aboveNormalPriorityClass)
	}
}

// tickCount is Windows' millisecond clock that keeps counting while the
// computer sleeps. Compared with Go's steady clock it reveals time lost to
// sleep. It returns 0 if unavailable.
func tickCount() uint64 {
	if pGetTickCount64.Find() != nil {
		return 0
	}
	r, _, _ := pGetTickCount64.Call()
	return uint64(r)
}

// workArea is the main screen minus the taskbar, in physical pixels.
func workArea() (rect, bool) {
	const spiGetWorkArea = 0x0030
	var r rect
	if pSystemParametersInfoW.Find() != nil {
		return r, false
	}
	ok, _, _ := pSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	return r, ok != 0 && r.Right > r.Left && r.Bottom > r.Top
}

var (
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pSetClipboardData = user32.NewProc("SetClipboardData")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalFree       = kernel32.NewProc("GlobalFree")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
)

// setClipboardText puts text on the Windows clipboard. Another program can
// hold the clipboard for a moment, so opening it is retried briefly.
func setClipboardText(owner uintptr, text string) error {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	opened := false
	for i := 0; i < 10; i++ {
		if r, _, _ := pOpenClipboard.Call(owner); r != 0 {
			opened = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !opened {
		return fmt.Errorf("the clipboard is in use by another program")
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	const gmemMoveable, cfUnicodeText = 0x0002, 13
	size := uintptr(len(u) * 2)
	h, _, _ := pGlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return fmt.Errorf("out of memory")
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return fmt.Errorf("could not lock clipboard memory")
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(cfUnicodeText, h); r == 0 {
		pGlobalFree.Call(h) // still ours when SetClipboardData fails
		return fmt.Errorf("could not set the clipboard")
	}
	return nil
}
