//go:build !windows

// On non-Windows systems NL Event Timer runs headless: the timer, TCP control and
// the browser pages (web view on /, control on /control). This is used for
// development and testing; the real app is the Windows build.
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	tcp := flag.Int("tcp", 6100, "TCP port")
	httpPort := flag.Int("http", 8181, "HTTP port")
	flag.Parse()
	st := NewStore()
	s := st.Load()
	s.TCPPort, s.HTTPPort = *tcp, *httpPort
	e := NewEngine(s)
	e.OnSettings = st.SaveSoon
	notice := ""
	if rs, ok := st.LoadRun(); ok {
		if msg := e.Restore(rs); msg != "" {
			notice = "Picked up where NL Event Timer left off: " + msg + "."
			log.Printf("run state: %s", msg)
		}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		PersistRunState(e, st, stop)
	}()
	e.SetDisplays([]DisplayInfo{
		{ID: `\\.\DISPLAY1`, Label: "Display 1 · 1920×1080 · Primary", Primary: true, W: 1920, H: 1080},
		{ID: `\\.\DISPLAY2`, Label: "Display 2 · 1920×1080", X: 1920, W: 1920, H: 1080},
	}, `\\.\DISPLAY2`)
	display, control := BuildPages()
	r := NewRemote(e)
	r.Store = st
	r.Info = func() any {
		return map[string]any{"addresses": LocalAddresses(), "tcpPort": *tcp, "httpPort": *httpPort,
			"tcpError": r.TCPError, "httpError": r.HTTPError, "settingsPath": st.Path(), "version": AppVersion, "notice": notice}
	}
	r.Start(*tcp, *httpPort, []byte(display), []byte(control))
	log.Printf("NL Event Timer %s headless: http://localhost:%d/control  web view http://localhost:%d/", AppVersion, *httpPort, *httpPort)

	// A normal stop (Ctrl+C) clears the run state, like closing the app.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	st.Flush()
	close(stop)
	<-done
	st.ClearRun()
}
