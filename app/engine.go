package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	MaxSeconds   = 99*3600 + 59*60 + 59
	MinTimeSize  = 30
	MaxTimeSize  = 200
	MinMsgSize   = 20
	MaxMsgSize   = 200
	MinClockSize = 20
	MaxClockSize = 400
	MaxPos       = 50 // position offsets: ±50 % of the screen
)

const (
	StateStopped  = "STOPPED"  // reset, ready to start
	StateRunning  = "RUNNING"  // counting down
	StatePaused   = "PAUSED"   // started, then paused
	StateFinished = "FINISHED" // reached zero, holding at zero

	ModeTimer = "TIMER"
	ModeClock = "CLOCK"
	ModeBlack = "BLACK"
)

// DisplayInfo describes one connected monitor.
type DisplayInfo struct {
	ID      string `json:"id"`    // device name, e.g. \\.\DISPLAY2
	Label   string `json:"label"` // shown in the dropdown
	Primary bool   `json:"primary"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	W       int    `json:"w"`
	H       int    `json:"h"`
}

// Snapshot is the full state sent to the control window, the output display,
// the web view and remote (TCP) clients.
type Snapshot struct {
	Version       string        `json:"version"`
	State         string        `json:"state"`
	Phase         string        `json:"phase"` // normal | warning | zero
	Remaining     string        `json:"remaining"`
	RemainingSec  int           `json:"remainingSec"`
	Elapsed       string        `json:"elapsed"`
	ElapsedSec    int           `json:"elapsedSec"`
	Duration      string        `json:"duration"`
	DurationSec   int           `json:"durationSec"`
	EndsAt        string        `json:"endsAt"`
	Progress      float64       `json:"progress"` // fraction of time remaining, 0–1
	Mode          string        `json:"mode"`
	Clock         string        `json:"clock"`
	Message       string        `json:"message"`
	MessageActive bool          `json:"messageActive"`
	MessageLeft   int           `json:"messageLeft"` // seconds until auto-clear, 0 = no auto-clear
	Takeover      bool          `json:"takeover"`    // message fills the whole output
	Preset        int           `json:"preset"`      // 1–9 if the duration matches the last loaded preset, else 0
	Overrun       string        `json:"overrun"`     // how far past zero (hh:mm:ss), "00:00:00" when not over
	OverrunSec    int           `json:"overrunSec"`
	OverHeld      bool          `json:"overHeld"` // the over-time count is paused
	Negative      bool          `json:"negative"` // the time is showing as a negative count
	Settings      Settings      `json:"settings"`
	Displays      []DisplayInfo `json:"displays"`
	ActiveDisplay string        `json:"activeDisplay"` // id of the monitor showing the output ("" = windowed)
	ClientsTCP    int           `json:"clientsTcp"`
}

// Engine is the single source of truth for the timer. All methods are safe
// to call from any goroutine.
type Engine struct {
	mu sync.Mutex

	s Settings

	duration  time.Duration // what the operator set
	total     time.Duration // duration plus jogs, used for progress
	remaining time.Duration // valid when not running
	endAt     time.Time     // valid when running
	state     string
	preset    int
	curMode   string         // TIMER, CLOCK or BLACK; always starts as TIMER
	rev       uint64         // bumped whenever the run state changes (see runstate.go)
	clockZone *time.Location // time zone for the clock, as Windows itself shows it (nil = Go's own)

	// Over time (state FINISHED): how long since the countdown reached zero.
	zeroAt   time.Time     // steady-clock moment zero was reached (valid while counting)
	overHeld bool          // the over-time count is paused…
	overAcc  time.Duration // …at this value

	message    string
	msgActive  bool
	msgUntil   time.Time // zero = no auto-clear
	displays   []DisplayInfo
	activeDisp string
	tcpClients int

	now func() time.Time

	// OnSettings is called (outside the lock) whenever settings change, so
	// they can be saved. OnDisplay is called when the output display choice
	// changes.
	OnSettings func(Settings)
	OnDisplay  func(id string)
}

func NewEngine(s Settings) *Engine {
	s.Sanitize()
	e := &Engine{s: s, now: time.Now, state: StateStopped}
	d := time.Duration(s.LastDuration) * time.Second
	e.duration, e.total, e.remaining = d, d, d
	for i, p := range s.Presets {
		if p == s.LastDuration {
			e.preset = i + 1
			break
		}
	}
	return e
}

// ---- time helpers -------------------------------------------------------

// curRemaining must be called with the lock held. It also latches the
// FINISHED state when a running timer reaches zero.
func (e *Engine) curRemaining() time.Duration {
	if e.state == StateRunning {
		r := e.endAt.Sub(e.now())
		if r <= 0 {
			e.state = StateFinished
			e.remaining = 0
			e.zeroAt = e.endAt // over time counts from the exact moment of zero
			e.overHeld, e.overAcc = false, 0
			e.rev++
			return 0
		}
		return r
	}
	return e.remaining
}

// curOver returns how far past zero the timer is. Call with e.mu held,
// after curRemaining.
func (e *Engine) curOver() time.Duration {
	if e.state != StateFinished {
		return 0
	}
	if e.overHeld {
		return e.overAcc
	}
	if e.zeroAt.IsZero() {
		return 0
	}
	if o := e.now().Sub(e.zeroAt); o > 0 {
		return o
	}
	return 0
}

// setOver puts the timer into FINISHED, over by o, counting or held.
func (e *Engine) setOver(o time.Duration, held bool) {
	if o < 0 {
		o = 0
	}
	e.state = StateFinished
	e.remaining = 0
	e.overHeld = held
	if held {
		e.overAcc = o
	} else {
		e.zeroAt = e.now().Add(-o)
		e.overAcc = 0
	}
}

// ceilSec rounds up so the display reads 00:00:01 until the timer truly ends.
func ceilSec(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

func FormatHMS(sec int) string {
	if sec < 0 {
		sec = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d", sec/3600, (sec/60)%60, sec%60)
}

func formatShort(sec int) string {
	if sec >= 3600 {
		return FormatHMS(sec)
	}
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

// formatMS shows the whole time as minutes and seconds: 01:30:00 is 90:00.
func formatMS(sec int) string {
	if sec < 0 {
		sec = 0
	}
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

// formatTime formats a countdown value the way the settings ask for.
func formatTime(s *Settings, sec int) string {
	switch {
	case s.MinutesOnly:
		return formatMS(sec)
	case s.HideHours && sec < 3600:
		return formatShort(sec)
	}
	return FormatHMS(sec)
}

// ParseDuration accepts "hh:mm:ss", "mm:ss", "ss", "90s", "15m", "1h30m",
// "1:30:00" and plain seconds. It returns seconds.
func ParseDuration(v string) (int, error) {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return 0, fmt.Errorf("empty time")
	}
	if strings.ContainsAny(v, "hms") && !strings.Contains(v, ":") {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			return 0, fmt.Errorf("bad time %q", v)
		}
		return clampSec(int(d / time.Second)), nil
	}
	parts := strings.Split(v, ":")
	if len(parts) > 3 {
		return 0, fmt.Errorf("bad time %q", v)
	}
	total := 0
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			p = "0"
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("bad time %q", v)
		}
		total = total*60 + n
	}
	return clampSec(total), nil
}

func clampSec(s int) int {
	if s < 0 {
		return 0
	}
	if s > MaxSeconds {
		return MaxSeconds
	}
	return s
}

// ---- actions --------------------------------------------------------------

func (e *Engine) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.curRemaining()
	if e.state == StateFinished {
		// Resume a paused over-time count.
		if e.overHeld {
			e.setOver(e.overAcc, false)
			e.rev++
		}
		return
	}
	if e.state == StateRunning || r <= 0 {
		return
	}
	e.endAt = e.now().Add(r)
	e.state = StateRunning
	e.rev++
}

func (e *Engine) Pause() {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.curRemaining()
	if e.state == StateFinished {
		// Pause the over-time count.
		if !e.overHeld {
			e.setOver(e.curOver(), true)
			e.rev++
		}
		return
	}
	if e.state != StateRunning {
		return
	}
	e.remaining = r
	e.state = StatePaused
	e.rev++
}

func (e *Engine) Toggle() {
	e.mu.Lock()
	e.curRemaining()
	running := e.state == StateRunning || (e.state == StateFinished && !e.overHeld)
	e.mu.Unlock()
	if running {
		e.Pause()
	} else {
		e.Start()
	}
}

func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.total = e.duration
	e.remaining = e.duration
	e.state = StateStopped
	e.rev++
}

// SetDuration loads a new duration and resets the timer (it does not start).
func (e *Engine) SetDuration(sec int) {
	sec = clampSec(sec)
	e.mu.Lock()
	e.duration = time.Duration(sec) * time.Second
	e.total = e.duration
	e.remaining = e.duration
	e.state = StateStopped
	e.rev++
	e.preset = 0
	for i, p := range e.s.Presets {
		if p == sec {
			e.preset = i + 1
			break
		}
	}
	e.s.LastDuration = sec
	s := e.s
	e.mu.Unlock()
	e.saved(s)
}

func (e *Engine) LoadPreset(n int, start bool) error {
	if n < 1 || n > 9 {
		return fmt.Errorf("preset must be 1-9")
	}
	e.mu.Lock()
	sec := e.s.Presets[n-1]
	e.mu.Unlock()
	e.SetDuration(sec)
	e.mu.Lock()
	e.preset = n
	e.rev++
	e.mu.Unlock()
	if start {
		e.Start()
	}
	return nil
}

// Jog adds (or with a negative value removes) time while keeping the run state.
func (e *Engine) Jog(sec int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	d := time.Duration(sec) * time.Second
	r := e.curRemaining()
	e.rev++
	// Jogging never pushes the time below zero, and at zero "+1 min" means
	// "give the speaker one more minute" (whatever the over time was).
	raw := r + d
	nr := raw
	if nr < 0 {
		nr = 0
	}
	if nr > MaxSeconds*time.Second {
		nr = MaxSeconds * time.Second
	}
	e.total += d
	if e.total < nr {
		e.total = nr
	}
	if e.total < 0 {
		e.total = 0
	}
	switch e.state {
	case StateRunning:
		if raw <= 0 {
			e.setOver(0, false) // reached zero now; over time counts from here
		} else {
			e.endAt = e.now().Add(nr)
		}
	case StateFinished:
		switch {
		case raw > 0 && e.overHeld:
			e.remaining = nr
			e.state = StatePaused
		case raw > 0:
			// More time given while over time was counting: count down again.
			e.endAt = e.now().Add(nr)
			e.state = StateRunning
		}
	case StatePaused:
		if raw <= 0 {
			e.setOver(0, true)
		} else {
			e.remaining = nr
		}
	default:
		e.remaining = nr
	}
}

func (e *Engine) SendMessage(text string) {
	text = cleanMessage(text)
	e.mu.Lock()
	defer e.mu.Unlock()
	if text == "" {
		e.msgActive = false
		return
	}
	e.message = text
	e.msgActive = true
	if e.s.AutoClear > 0 {
		e.msgUntil = e.now().Add(time.Duration(e.s.AutoClear) * time.Second)
	} else {
		e.msgUntil = time.Time{}
	}
}

func (e *Engine) QuickMessage(n int) error {
	if n < 1 || n > 8 {
		return fmt.Errorf("quick message must be 1-8")
	}
	e.mu.Lock()
	m := e.s.QuickMessages[n-1]
	e.mu.Unlock()
	if m == "" {
		return fmt.Errorf("quick message %d is empty", n)
	}
	e.SendMessage(m)
	return nil
}

func (e *Engine) ClearMessage() {
	e.mu.Lock()
	e.msgActive = false
	e.mu.Unlock()
}

func (e *Engine) SetMode(m string) error {
	m = strings.ToUpper(strings.TrimSpace(m))
	if m != ModeTimer && m != ModeClock && m != ModeBlack {
		return fmt.Errorf("mode must be TIMER, CLOCK or BLACK")
	}
	e.mu.Lock()
	e.modeSet(m)
	e.mu.Unlock()
	return nil
}

func (e *Engine) modeSet(m string) { e.curMode = m }
func (e *Engine) mode() string {
	if e.curMode == "" {
		return ModeTimer
	}
	return e.curMode
}

// UpdateSettings applies a change function and persists the result.
func (e *Engine) UpdateSettings(f func(s *Settings)) {
	e.mu.Lock()
	f(&e.s)
	e.s.Sanitize()
	s := e.s
	e.mu.Unlock()
	e.saved(s)
}

func (e *Engine) Settings() Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.s
}

func (e *Engine) saved(s Settings) {
	if e.OnSettings != nil {
		e.OnSettings(s)
	}
}

func (e *Engine) SetDisplays(list []DisplayInfo, active string) {
	e.mu.Lock()
	e.displays = list
	e.activeDisp = active
	e.mu.Unlock()
}

func (e *Engine) SetTCPClients(n int) {
	e.mu.Lock()
	e.tcpClients = n
	e.mu.Unlock()
}

// SelectDisplay sets the output display ("" or "AUTO" = automatic).
func (e *Engine) SelectDisplay(id string) {
	if strings.EqualFold(id, "AUTO") {
		id = ""
	}
	e.UpdateSettings(func(s *Settings) { s.DisplayDevice = id })
	if e.OnDisplay != nil {
		e.OnDisplay(id)
	}
}

// Tick handles message auto-clear and the zero latch. Call it often.
func (e *Engine) Tick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.curRemaining()
	if e.msgActive && !e.msgUntil.IsZero() && !e.now().Before(e.msgUntil) {
		e.msgActive = false
	}
}

// Snapshot returns the full current state.
func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.now()
	r := e.curRemaining()
	if e.msgActive && !e.msgUntil.IsZero() && !now.Before(e.msgUntil) {
		e.msgActive = false
	}
	rs := ceilSec(r)
	ts := ceilSec(e.total)
	over := e.curOver()
	overSec := int(over / time.Second) // whole seconds over: -00:00:01 appears after one full second
	es := ts - rs + overSec
	if es < 0 {
		es = 0
	}
	sn := Snapshot{
		Version:       AppVersion,
		State:         e.state,
		RemainingSec:  rs,
		ElapsedSec:    es,
		Elapsed:       FormatHMS(es),
		DurationSec:   int(e.duration / time.Second),
		Duration:      FormatHMS(int(e.duration / time.Second)),
		Mode:          e.mode(),
		Clock:         e.wall(now).Format("15:04:05"),
		Message:       e.message,
		MessageActive: e.msgActive,
		Preset:        e.preset,
		OverrunSec:    overSec,
		Overrun:       FormatHMS(overSec),
		OverHeld:      e.state == StateFinished && e.overHeld,
		Settings:      e.s,
		Displays:      e.displays,
		ActiveDisplay: e.activeDisp,
		ClientsTCP:    e.tcpClients,
	}
	sn.Remaining = formatTime(&e.s, rs)
	if e.s.CountNegative && e.state == StateFinished && overSec > 0 {
		sn.Negative = true
		sn.Remaining = "-" + formatTime(&e.s, overSec)
	}
	if e.total > 0 {
		// Four decimals is finer than one pixel on a 4K screen and keeps
		// the snapshot from changing on every single tick.
		sn.Progress = math.Round(math.Max(0, math.Min(1, float64(r)/float64(e.total)))*10000) / 10000
	}
	switch {
	case e.state == StateFinished || (rs == 0 && e.state != StateStopped):
		sn.Phase = "zero"
	case rs == 0:
		sn.Phase = "zero"
	case rs <= e.s.Threshold:
		sn.Phase = "warning"
	default:
		sn.Phase = "normal"
	}
	switch e.state {
	case StateRunning:
		sn.EndsAt = e.wall(now.Add(r)).Format("15:04:05")
	case StatePaused, StateStopped:
		if r > 0 {
			sn.EndsAt = "" // unknown until started
		}
	}
	if e.msgActive && !e.msgUntil.IsZero() {
		sn.MessageLeft = ceilSec(e.msgUntil.Sub(now))
	}
	if e.msgActive {
		switch sn.Mode {
		case ModeBlack:
			sn.Takeover = true
		case ModeTimer:
			sn.Takeover = e.s.TakeoverAtZero && sn.Phase == "zero"
		}
	}
	return sn
}

// ---- command language (shared by the UI, TCP and HTTP) --------------------

// Exec runs one text command and returns a reply.
//
//	START | GO, PAUSE | STOP, TOGGLE, RESET
//	SET <time>            load a duration and reset (hh:mm:ss, mm:ss, 15m …)
//	PRESET <1-9>          load a preset    PRESETGO <1-9>  load and start
//	JOG <±time>           e.g. JOG +60, JOG -10, JOG +00:05:00
//	MSG <text>            show a message   QUICKMSG <1-8>  CLEAR
//	MODE TIMER|CLOCK|BLACK
//	PROGRESS ON|OFF|TOGGLE   CLOCKDISPLAY ON|OFF|TOGGLE
//	SIZE <30-200> | SIZE +5 | SIZE -5   (time zoom, %)
//	MSGSIZE <20-200> | MSGSIZE +5 | MSGSIZE -5
//	CLOCKSIZE <20-400> | CLOCKSIZE +10   time of day shown with the timer
//	TIMEPOS <x> <y> | MSGPOS <x> <y> | CLOCKPOS <x> <y>   offsets in % of the screen (−50…50), or RESET
//	NUDGE TIME|MSG|CLOCK LEFT|RIGHT|UP|DOWN [step %]
//	CLOCKCOLOR #RRGGBB    colour of the time of day
//	LAYOUT RESET          time, message and time of day back to their normal place and size
//	FORMAT HMS|AUTO|MS    hh:mm:ss, mm:ss under an hour, always mm:ss
//	TRANSPARENT ON|OFF|TOGGLE
//	THRESHOLD <time>      COLOR NORMAL|WARNING|ZERO #RRGGBB
//	AUTOCLEAR <seconds>   TAKEOVER ON|OFF
//	DISPLAY AUTO | DISPLAY <n>
//	STATE, VERSION
func (e *Engine) Exec(line string) (string, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", fmt.Errorf("empty command")
	}
	verb, arg, _ := strings.Cut(line, " ")
	verb = strings.ToUpper(verb)
	arg = strings.TrimSpace(arg)

	onOff := func(cur bool) (bool, error) {
		switch strings.ToUpper(arg) {
		case "ON", "1", "TRUE", "SHOW":
			return true, nil
		case "OFF", "0", "FALSE", "HIDE":
			return false, nil
		case "TOGGLE", "":
			return !cur, nil
		}
		return cur, fmt.Errorf("use ON, OFF or TOGGLE")
	}
	num := func() (int, error) {
		n, err := strconv.Atoi(strings.TrimPrefix(arg, "+"))
		if err != nil {
			return 0, fmt.Errorf("expected a number")
		}
		return n, nil
	}

	switch verb {
	case "START", "GO", "PLAY":
		e.Start()
	case "PAUSE", "STOP":
		e.Pause()
	case "TOGGLE":
		e.Toggle()
	case "RESET":
		if arg != "" {
			sec, err := ParseDuration(arg)
			if err != nil {
				return "", err
			}
			e.SetDuration(sec)
		} else {
			e.Reset()
		}
	case "SET":
		sec, err := ParseDuration(arg)
		if err != nil {
			return "", err
		}
		e.SetDuration(sec)
	case "PRESET", "PRESETGO":
		n, err := num()
		if err != nil {
			return "", err
		}
		if err := e.LoadPreset(n, verb == "PRESETGO"); err != nil {
			return "", err
		}
	case "SETPRESET": // SETPRESET <n> <time>
		ns, ts, _ := strings.Cut(arg, " ")
		n, err := strconv.Atoi(ns)
		if err != nil || n < 1 || n > 9 {
			return "", fmt.Errorf("preset must be 1-9")
		}
		sec, err := ParseDuration(ts)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.Presets[n-1] = sec })
	case "JOG":
		sign := 1
		a := arg
		if strings.HasPrefix(a, "-") {
			sign, a = -1, a[1:]
		} else {
			a = strings.TrimPrefix(a, "+")
		}
		sec, err := ParseDuration(a)
		if err != nil {
			return "", err
		}
		e.Jog(sign * sec)
	case "MSG", "MESSAGE":
		if arg == "" {
			return "", fmt.Errorf("message text missing")
		}
		e.SendMessage(arg)
	case "QUICKMSG":
		n, err := num()
		if err != nil {
			return "", err
		}
		if err := e.QuickMessage(n); err != nil {
			return "", err
		}
	case "SETQUICKMSG": // SETQUICKMSG <n> <text>
		ns, txt, _ := strings.Cut(arg, " ")
		n, err := strconv.Atoi(ns)
		if err != nil || n < 1 || n > 8 {
			return "", fmt.Errorf("quick message must be 1-8")
		}
		e.UpdateSettings(func(s *Settings) { s.QuickMessages[n-1] = txt })
	case "CLEAR", "CLEARMSG":
		e.ClearMessage()
	case "MODE":
		if err := e.SetMode(arg); err != nil {
			return "", err
		}
	case "PROGRESS":
		v, err := onOff(e.Settings().ShowProgress)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.ShowProgress = v })
	case "CLOCKDISPLAY", "TOD":
		v, err := onOff(e.Settings().ShowClock)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.ShowClock = v })
	case "TAKEOVER":
		v, err := onOff(e.Settings().TakeoverAtZero)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.TakeoverAtZero = v })
	case "NEGATIVE": // count into negative after zero
		v, err := onOff(e.Settings().CountNegative)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.CountNegative = v })
	case "HIDEHOURS":
		v, err := onOff(e.Settings().HideHours)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.HideHours = v })
	case "SIZE", "MSGSIZE", "CLOCKSIZE":
		n, err := num()
		if err != nil {
			return "", err
		}
		rel := strings.HasPrefix(arg, "+") || strings.HasPrefix(arg, "-")
		e.UpdateSettings(func(s *Settings) {
			p, lo, hi := &s.TimeSize, MinTimeSize, MaxTimeSize
			if verb == "MSGSIZE" {
				p, lo, hi = &s.MsgSize, MinMsgSize, MaxMsgSize
			} else if verb == "CLOCKSIZE" {
				p, lo, hi = &s.ClockSize, MinClockSize, MaxClockSize
			}
			v := n
			if rel {
				v = *p + n
			}
			*p = max(lo, min(hi, v))
		})
	case "TIMEPOS", "MSGPOS", "CLOCKPOS":
		var x, y float64
		if !strings.EqualFold(arg, "RESET") {
			f := strings.Fields(strings.ReplaceAll(arg, ",", " "))
			if len(f) != 2 {
				return "", fmt.Errorf("use %s <x> <y> (percent of the screen, -50 to 50) or %s RESET", verb, verb)
			}
			var err1, err2 error
			x, err1 = strconv.ParseFloat(f[0], 64)
			y, err2 = strconv.ParseFloat(f[1], 64)
			if err1 != nil || err2 != nil {
				return "", fmt.Errorf("position must be two numbers")
			}
		}
		e.UpdateSettings(func(s *Settings) {
			switch verb {
			case "TIMEPOS":
				s.TimeX, s.TimeY = clampPos(x), clampPos(y)
			case "MSGPOS":
				s.MsgX, s.MsgY = clampPos(x), clampPos(y)
			default:
				s.ClockX, s.ClockY = clampPos(x), clampPos(y)
			}
		})
	case "NUDGE": // NUDGE TIME|MSG LEFT|RIGHT|UP|DOWN [step]
		f := strings.Fields(strings.ToUpper(arg))
		if len(f) < 2 || len(f) > 3 {
			return "", fmt.Errorf("use NUDGE TIME|MSG|CLOCK LEFT|RIGHT|UP|DOWN [step]")
		}
		step := 1.0
		if len(f) == 3 {
			v, err := strconv.ParseFloat(f[2], 64)
			if err != nil || v <= 0 || v > 100 {
				return "", fmt.Errorf("step must be a number of percent")
			}
			step = v
		}
		dx, dy := 0.0, 0.0
		switch f[1] {
		case "LEFT":
			dx = -step
		case "RIGHT":
			dx = step
		case "UP":
			dy = -step
		case "DOWN":
			dy = step
		default:
			return "", fmt.Errorf("direction must be LEFT, RIGHT, UP or DOWN")
		}
		switch f[0] {
		case "TIME", "TIMER":
			e.UpdateSettings(func(s *Settings) { s.TimeX, s.TimeY = clampPos(s.TimeX+dx), clampPos(s.TimeY+dy) })
		case "MSG", "MESSAGE":
			e.UpdateSettings(func(s *Settings) { s.MsgX, s.MsgY = clampPos(s.MsgX+dx), clampPos(s.MsgY+dy) })
		case "CLOCK", "TOD":
			e.UpdateSettings(func(s *Settings) { s.ClockX, s.ClockY = clampPos(s.ClockX+dx), clampPos(s.ClockY+dy) })
		default:
			return "", fmt.Errorf("use NUDGE TIME, NUDGE MSG or NUDGE CLOCK")
		}
	case "LAYOUT":
		if !strings.EqualFold(arg, "RESET") {
			return "", fmt.Errorf("use LAYOUT RESET")
		}
		d := DefaultSettings()
		e.UpdateSettings(func(s *Settings) {
			s.TimeX, s.TimeY, s.MsgX, s.MsgY, s.ClockX, s.ClockY = 0, 0, 0, 0, 0, 0
			s.TimeSize, s.MsgSize, s.ClockSize = d.TimeSize, d.MsgSize, d.ClockSize
		})
	case "CLOCKCOLOR", "CLOCKCOLOUR":
		c := strings.TrimSpace(arg)
		if !strings.HasPrefix(c, "#") {
			c = "#" + c
		}
		if !hexColor.MatchString(c) {
			return "", fmt.Errorf("use CLOCKCOLOR #RRGGBB")
		}
		e.UpdateSettings(func(s *Settings) { s.ClockColor = strings.ToUpper(c) })
	case "FORMAT":
		hide, mins := false, false
		switch strings.ToUpper(strings.ReplaceAll(arg, " ", "")) {
		case "HMS", "HH:MM:SS", "FULL":
		case "AUTO", "SHORT":
			hide = true
		case "MS", "MM:SS", "MINUTES":
			mins = true
		default:
			return "", fmt.Errorf("use FORMAT HMS, AUTO or MS")
		}
		e.UpdateSettings(func(s *Settings) { s.HideHours, s.MinutesOnly = hide, mins })
	case "TRANSPARENT":
		v, err := onOff(e.Settings().Transparent)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.Transparent = v })
	case "THRESHOLD":
		sec, err := ParseDuration(arg)
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.Threshold = sec })
	case "AUTOCLEAR":
		n, err := num()
		if err != nil {
			return "", err
		}
		e.UpdateSettings(func(s *Settings) { s.AutoClear = n })
	case "COLOR", "COLOUR":
		which, c, _ := strings.Cut(arg, " ")
		c = strings.TrimSpace(c)
		if !strings.HasPrefix(c, "#") {
			c = "#" + c
		}
		if !hexColor.MatchString(c) {
			return "", fmt.Errorf("colour must be #RRGGBB")
		}
		switch strings.ToUpper(which) {
		case "NORMAL":
			e.UpdateSettings(func(s *Settings) { s.ColorNormal = c })
		case "WARNING":
			e.UpdateSettings(func(s *Settings) { s.ColorWarning = c })
		case "ZERO", "MESSAGE":
			e.UpdateSettings(func(s *Settings) { s.ColorZero = c })
		case "BACKGROUND":
			e.UpdateSettings(func(s *Settings) { s.Background = c })
		default:
			return "", fmt.Errorf("use COLOR NORMAL|WARNING|ZERO|BACKGROUND #RRGGBB")
		}
	case "SETTINGS": // full settings JSON from the control window
		var ns Settings
		if err := json.Unmarshal([]byte(arg), &ns); err != nil {
			return "", fmt.Errorf("bad settings: %v", err)
		}
		e.mu.Lock()
		ns.DisplayDevice = e.s.DisplayDevice
		ns.LastDuration = e.s.LastDuration
		ns.BgImage = e.s.BgImage // only the app changes the picture itself
		e.mu.Unlock()
		e.UpdateSettings(func(s *Settings) { *s = ns })
	case "DISPLAY":
		if strings.EqualFold(arg, "AUTO") || arg == "" {
			e.SelectDisplay("")
			break
		}
		if n, err := strconv.Atoi(arg); err == nil {
			e.mu.Lock()
			list := e.displays
			e.mu.Unlock()
			if n < 1 || n > len(list) {
				return "", fmt.Errorf("no display %d", n)
			}
			e.SelectDisplay(list[n-1].ID)
			break
		}
		e.SelectDisplay(arg)
	case "STATE", "STATUS":
		b, _ := json.Marshal(e.Snapshot())
		return "STATE " + string(b), nil
	case "VERSION":
		return "VERSION " + AppVersion, nil
	case "HELP":
		return "OK commands: START PAUSE TOGGLE RESET SET PRESET PRESETGO JOG MSG QUICKMSG CLEAR MODE PROGRESS CLOCKDISPLAY SIZE MSGSIZE TIMEPOS MSGPOS CLOCKSIZE CLOCKPOS CLOCKCOLOR NUDGE LAYOUT FORMAT TRANSPARENT NEGATIVE THRESHOLD COLOR AUTOCLEAR TAKEOVER DISPLAY STATE VERSION", nil
	default:
		return "", fmt.Errorf("unknown command %s", verb)
	}
	return "OK", nil
}

// SetClockOffset sets the clock's offset from UTC in minutes east, as
// reported by the control page (which takes it from Windows' own clock
// settings). It returns true if the offset changed.
func (e *Engine) SetClockOffset(minutesEast int) bool {
	if minutesEast < -14*60 || minutesEast > 14*60 {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.clockZone != nil {
		if _, off := time.Now().In(e.clockZone).Zone(); off == minutesEast*60 {
			return false
		}
	}
	e.clockZone = time.FixedZone("Windows", minutesEast*60)
	return true
}

// wall turns a moment into wall-clock time for display. Call with e.mu held.
func (e *Engine) wall(t time.Time) time.Time {
	if e.clockZone != nil {
		return t.In(e.clockZone)
	}
	return t.Local()
}
