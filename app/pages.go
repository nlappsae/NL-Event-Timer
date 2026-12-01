package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net"
	"sort"
	"strings"
)

//go:embed web/display.html
var displayTpl string

//go:embed web/control.html
var controlTpl string

//go:embed web/seg.js
var segJS string

//go:embed web/icon64.png
var icon64 []byte

// BuildPages returns the finished display and control pages with the
// seven-segment renderer, icon and defaults embedded, so nothing is loaded from
// the internet.
func BuildPages() (display, control string) {
	display = strings.ReplaceAll(displayTpl, "__SEGJS__", segJS)
	defs, _ := json.Marshal(DefaultSettings())
	control = strings.NewReplacer(
		"__SEGJS__", segJS,
		"__ICON__", base64.StdEncoding.EncodeToString(icon64),
		"__VERSION__", AppVersion,
		"__DEFAULTS__", string(defs),
		"__DISPLAY_B64__", base64.StdEncoding.EncodeToString([]byte(display)),
	).Replace(controlTpl)
	return display, control
}

// LocalAddresses lists this computer's IPv4 LAN addresses for the
// "web view" hint and Companion setup.
func LocalAddresses() []string {
	var out []string
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				if ip4 := ipn.IP.To4(); ip4 != nil && !ip4.IsLinkLocalUnicast() {
					out = append(out, ip4.String())
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { // prefer private LAN ranges
		return strings.HasPrefix(out[i], "192.168.") && !strings.HasPrefix(out[j], "192.168.")
	})
	return out
}
