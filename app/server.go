package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// Remote serves the TCP control protocol (used by the Companion module) and
// the HTTP web view / API.
type Remote struct {
	e *Engine

	mu      sync.Mutex
	clients map[net.Conn]*tcpClient
	tcpLn   net.Listener
	httpSrv *http.Server

	TCPError  string
	HTTPError string

	// Info returns ports, addresses and errors for the control page.
	Info func() any
	// Store holds the background picture (may be nil).
	Store *Store
}

const (
	maxTCPClients  = 32               // more than any real show needs
	clientQueueLen = 64               // lines waiting to be sent to one client
	clientWriteMax = 2 * time.Second  // one write may not take longer
	tcpKeepAlive   = 15 * time.Second // finds dead connections (cable pulled)
)

// tcpClient has its own send queue and writer, so one client on a bad
// network link can never hold up the others or the timer.
type tcpClient struct {
	c    net.Conn
	out  chan string
	once sync.Once
	done chan struct{}
}

func newTCPClient(c net.Conn) *tcpClient {
	return &tcpClient{c: c, out: make(chan string, clientQueueLen), done: make(chan struct{})}
}

// send queues one line. It never blocks: a client whose queue is full is
// not reading, so it is disconnected (Companion reconnects by itself).
func (t *tcpClient) send(line string) bool {
	select {
	case <-t.done:
		return false
	default:
	}
	select {
	case t.out <- line:
		return true
	default:
		t.close()
		return false
	}
}

func (t *tcpClient) close() {
	t.once.Do(func() {
		close(t.done)
		t.c.Close()
	})
}

// writer sends queued lines until the client goes away.
func (t *tcpClient) writer() {
	defer guard("tcp writer")
	defer t.close()
	for {
		select {
		case <-t.done:
			return
		case line := <-t.out:
			_ = t.c.SetWriteDeadline(time.Now().Add(clientWriteMax))
			if _, err := io.WriteString(t.c, line+"\r\n"); err != nil {
				return
			}
		}
	}
}

// guard keeps an unexpected error in one background task from closing the
// whole app: it is logged and that task alone ends.
func guard(what string) {
	if r := recover(); r != nil {
		log.Printf("%s error (contained): %v\n%s", what, r, debug.Stack())
	}
}

func NewRemote(e *Engine) *Remote {
	return &Remote{e: e, clients: map[net.Conn]*tcpClient{}}
}

// Start opens both ports. Failures are kept in TCPError/HTTPError so the UI
// can show them; the timer itself keeps working.
func (r *Remote) Start(tcpPort, httpPort int, displayHTML, controlHTML []byte) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", tcpPort))
	if err != nil {
		r.TCPError = err.Error()
		log.Printf("tcp: %v", err)
	} else {
		r.tcpLn = ln
		go r.acceptLoop(ln)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(displayHTML)
	})
	if controlHTML != nil {
		mux.HandleFunc("/control", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(controlHTML)
		})
	}
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, req *http.Request) {
		var v any = map[string]any{}
		if r.Info != nil {
			v = r.Info()
		}
		writeJSON(w, http.StatusOK, v)
	})
	// Background picture: GET serves it, POST (body = data URL, empty to
	// remove) replaces it. Used by the browser pages.
	mux.HandleFunc("/api/background", func(w http.ResponseWriter, req *http.Request) {
		if r.Store == nil {
			http.NotFound(w, req)
			return
		}
		switch req.Method {
		case http.MethodGet:
			b, ct, ok := r.Store.BackgroundFile(r.e.Settings().BgImage)
			if !ok {
				http.NotFound(w, req)
				return
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Cache-Control", "max-age=86400")
			_, _ = w.Write(b)
		case http.MethodPost:
			body, err := io.ReadAll(io.LimitReader(req.Body, bgMaxBytes*2))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			if err := SetBackground(r.e, r.Store, strings.TrimSpace(string(body))); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, r.e.Snapshot())
	})
	// /api/cmd?c=JOG%20+60  or POST body "JOG +60"
	mux.HandleFunc("/api/cmd", func(w http.ResponseWriter, req *http.Request) {
		cmd := req.URL.Query().Get("c")
		if cmd == "" && req.Method == http.MethodPost {
			b, _ := io.ReadAll(io.LimitReader(req.Body, 64*1024))
			cmd = string(b)
		}
		r.httpExec(w, cmd)
	})
	// /api/<verb>[/<arg>]  e.g. /api/start, /api/preset/3, /api/jog/+60,
	// /api/msg?text=PLEASE%20WRAP%20UP
	mux.HandleFunc("/api/", func(w http.ResponseWriter, req *http.Request) {
		rest := strings.TrimPrefix(req.URL.EscapedPath(), "/api/")
		verb, arg, _ := strings.Cut(rest, "/")
		arg, _ = url.PathUnescape(arg)
		if t := req.URL.Query().Get("text"); t != "" {
			arg = t
		}
		r.httpExec(w, strings.TrimSpace(verb+" "+arg))
	})
	r.httpSrv = &http.Server{
		Addr:              fmt.Sprintf(":%d", httpPort),
		Handler:           cors(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       90 * time.Second, // long enough to upload a large background picture
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 * 1024,
	}
	hl, err := net.Listen("tcp", r.httpSrv.Addr)
	if err != nil {
		r.HTTPError = err.Error()
		log.Printf("http: %v", err)
	} else {
		go func() {
			defer guard("http server")
			_ = r.httpSrv.Serve(hl)
		}()
	}

	go r.pushLoop()
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if req.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, req)
	})
}

func (r *Remote) httpExec(w http.ResponseWriter, cmd string) {
	reply, err := r.exec(cmd)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "reply": reply})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (r *Remote) acceptLoop(ln net.Listener) {
	defer guard("tcp accept")
	backoff := 5 * time.Millisecond
	for {
		c, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			// Temporary trouble (for example the system is out of sockets):
			// wait a little and keep listening rather than giving up.
			log.Printf("tcp accept: %v", err)
			time.Sleep(backoff)
			if backoff < time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = 5 * time.Millisecond
		if tc, ok := c.(*net.TCPConn); ok {
			_ = tc.SetKeepAlive(true)
			_ = tc.SetKeepAlivePeriod(tcpKeepAlive)
			_ = tc.SetNoDelay(true)
		}
		cl := newTCPClient(c)
		r.mu.Lock()
		if len(r.clients) >= maxTCPClients {
			r.mu.Unlock()
			log.Printf("tcp: too many clients, refusing %s", c.RemoteAddr())
			c.Close()
			continue
		}
		r.clients[c] = cl
		n := len(r.clients)
		r.mu.Unlock()
		r.e.SetTCPClients(n)
		go cl.writer()
		go r.serve(cl)
	}
}

func (r *Remote) serve(cl *tcpClient) {
	defer func() {
		cl.close()
		r.mu.Lock()
		delete(r.clients, cl.c)
		n := len(r.clients)
		r.mu.Unlock()
		r.e.SetTCPClients(n)
	}()
	defer guard("tcp client")
	// Every new client gets the full state straight away.
	cl.send(stateLine(r.e.Snapshot()))
	sc := bufio.NewScanner(cl.c)
	sc.Buffer(make([]byte, 4096), 64*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		reply, err := r.exec(line)
		if err != nil {
			reply = "ERR " + err.Error()
		}
		if !cl.send(reply) {
			return
		}
	}
}

// exec runs one command; an unexpected error inside it becomes an error
// reply instead of taking anything down.
func (r *Remote) exec(line string) (reply string, err error) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("command %q error (contained): %v\n%s", line, p, debug.Stack())
			reply, err = "", fmt.Errorf("internal error")
		}
	}()
	return r.e.Exec(line)
}

// stateLine is what remote clients receive: "STATE {json}". The settings,
// display list and progress precision are trimmed to keep it small.
func stateLine(s Snapshot) string {
	type lite struct {
		Version       string    `json:"version"`
		State         string    `json:"state"`
		Phase         string    `json:"phase"`
		Remaining     string    `json:"remaining"`
		RemainingSec  int       `json:"remainingSec"`
		Elapsed       string    `json:"elapsed"`
		Duration      string    `json:"duration"`
		EndsAt        string    `json:"endsAt"`
		Progress      float64   `json:"progress"`
		Mode          string    `json:"mode"`
		Clock         string    `json:"clock"`
		Message       string    `json:"message"`
		MessageActive bool      `json:"messageActive"`
		MessageLeft   int       `json:"messageLeft"`
		Preset        int       `json:"preset"`
		Overrun       string    `json:"overrun"`
		OverrunSec    int       `json:"overrunSec"`
		OverHeld      bool      `json:"overHeld"`
		Negative      bool      `json:"negative"`
		CountNegative bool      `json:"countNegative"`
		ShowProgress  bool      `json:"showProgress"`
		ShowClock     bool      `json:"showClock"`
		TimeSize      int       `json:"timeSize"`
		MsgSize       int       `json:"msgSize"`
		TimeX         float64   `json:"timeX"`
		TimeY         float64   `json:"timeY"`
		MsgX          float64   `json:"msgX"`
		MsgY          float64   `json:"msgY"`
		Format        string    `json:"format"`
		ClockSize     int       `json:"clockSize"`
		ClockX        float64   `json:"clockX"`
		ClockY        float64   `json:"clockY"`
		ClockColor    string    `json:"clockColor"`
		Transparent   bool      `json:"transparent"`
		Threshold     int       `json:"threshold"`
		ColorNormal   string    `json:"colorNormal"`
		ColorWarning  string    `json:"colorWarning"`
		ColorZero     string    `json:"colorZero"`
		Presets       [9]int    `json:"presets"`
		QuickMessages [8]string `json:"quickMessages"`
	}
	b, _ := json.Marshal(lite{
		Version: s.Version, State: s.State, Phase: s.Phase, Remaining: s.Remaining,
		RemainingSec: s.RemainingSec, Elapsed: s.Elapsed, Duration: s.Duration,
		EndsAt: s.EndsAt, Progress: math.Round(s.Progress*1000) / 1000, Mode: s.Mode,
		Clock: s.Clock, Message: s.Message, MessageActive: s.MessageActive,
		MessageLeft: s.MessageLeft, Preset: s.Preset,
		Overrun: s.Overrun, OverrunSec: s.OverrunSec, OverHeld: s.OverHeld, Negative: s.Negative,
		CountNegative: s.Settings.CountNegative,
		ShowProgress:  s.Settings.ShowProgress, ShowClock: s.Settings.ShowClock,
		TimeSize: s.Settings.TimeSize, Threshold: s.Settings.Threshold,
		MsgSize: s.Settings.MsgSize, TimeX: s.Settings.TimeX, TimeY: s.Settings.TimeY,
		MsgX: s.Settings.MsgX, MsgY: s.Settings.MsgY, Format: s.Settings.FormatName(),
		Transparent: s.Settings.Transparent, ClockSize: s.Settings.ClockSize,
		ClockX: s.Settings.ClockX, ClockY: s.Settings.ClockY, ClockColor: s.Settings.ClockColor,
		ColorNormal: s.Settings.ColorNormal, ColorWarning: s.Settings.ColorWarning,
		ColorZero: s.Settings.ColorZero, Presets: s.Settings.Presets,
		QuickMessages: s.Settings.QuickMessages,
	})
	return "STATE " + string(b)
}

// pushLoop sends the state to every TCP client whenever something visible
// changes (at most 10 times a second, at least once a second). If it ever
// hits an unexpected error it restarts itself.
func (r *Remote) pushLoop() {
	for {
		r.pushOnce()
		time.Sleep(500 * time.Millisecond)
	}
}

func (r *Remote) pushOnce() {
	defer guard("state push")
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	last := ""
	lastSent := time.Time{}
	for range t.C {
		r.e.Tick()
		line := stateLine(r.e.Snapshot())
		if line == last && time.Since(lastSent) < time.Second {
			continue
		}
		last, lastSent = line, time.Now()
		r.mu.Lock()
		list := make([]*tcpClient, 0, len(r.clients))
		for _, c := range r.clients {
			list = append(list, c)
		}
		r.mu.Unlock()
		for _, c := range list {
			c.send(line)
		}
	}
}
