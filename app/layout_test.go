package main

import (
	"strings"
	"testing"
)

func TestTimeFormats(t *testing.T) {
	e := NewEngine(DefaultSettings())
	e.SetDuration(90 * 60) // 1:30:00
	want := map[string][2]string{ // format: {at 1:30:00, at 0:45:07}
		"HMS":  {"01:30:00", "00:45:07"},
		"AUTO": {"01:30:00", "45:07"},
		"MS":   {"90:00", "45:07"},
	}
	for f, w := range want {
		if _, err := e.Exec("FORMAT " + f); err != nil {
			t.Fatal(err)
		}
		e.SetDuration(90 * 60)
		if got := e.Snapshot().Remaining; got != w[0] {
			t.Errorf("%s at 1:30:00: %s, want %s", f, got, w[0])
		}
		e.SetDuration(45*60 + 7)
		if got := e.Snapshot().Remaining; got != w[1] {
			t.Errorf("%s at 0:45:07: %s, want %s", f, got, w[1])
		}
		if got := e.Settings().FormatName(); got != f {
			t.Errorf("format name %s, want %s", got, f)
		}
	}
	if formatMS(MaxSeconds) != "5999:59" {
		t.Errorf("longest MM:SS: %s", formatMS(MaxSeconds))
	}
	if _, err := e.Exec("FORMAT XYZ"); err == nil {
		t.Error("bad format accepted")
	}
}

func TestLayoutCommands(t *testing.T) {
	e := NewEngine(DefaultSettings())
	run := func(c string) {
		t.Helper()
		if _, err := e.Exec(c); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	run("TIMEPOS 10 -12.34")
	run("MSGPOS -5,7")
	s := e.Settings()
	if s.TimeX != 10 || s.TimeY != -12.3 || s.MsgX != -5 || s.MsgY != 7 {
		t.Fatalf("positions: %+v", s)
	}
	run("NUDGE TIME LEFT")
	run("NUDGE TIME DOWN 2.5")
	run("NUDGE MSG UP 0.5")
	s = e.Settings()
	if s.TimeX != 9 || s.TimeY != -9.8 || s.MsgY != 6.5 {
		t.Fatalf("after nudges: %v %v %v", s.TimeX, s.TimeY, s.MsgY)
	}
	run("TIMEPOS 500 -500") // clamped to the screen
	if s = e.Settings(); s.TimeX != MaxPos || s.TimeY != -MaxPos {
		t.Fatalf("clamp: %v %v", s.TimeX, s.TimeY)
	}
	run("SIZE 180")
	run("MSGSIZE 150")
	run("MSGSIZE +100")
	if s = e.Settings(); s.TimeSize != 180 || s.MsgSize != MaxMsgSize {
		t.Fatalf("sizes: %d %d", s.TimeSize, s.MsgSize)
	}
	run("MSGSIZE 1")
	if s = e.Settings(); s.MsgSize != MinMsgSize {
		t.Fatalf("min message size: %d", s.MsgSize)
	}
	run("CLOCKPOS 40 -45")
	run("NUDGE CLOCK DOWN 5")
	run("CLOCKSIZE 250")
	run("CLOCKCOLOR ffcc00")
	if s = e.Settings(); s.ClockX != 40 || s.ClockY != -40 || s.ClockSize != 250 || s.ClockColor != "#FFCC00" {
		t.Fatalf("clock: %v %v %d %s", s.ClockX, s.ClockY, s.ClockSize, s.ClockColor)
	}
	run("CLOCKSIZE +500")
	if e.Settings().ClockSize != MaxClockSize {
		t.Fatal("clock size not clamped")
	}
	run("LAYOUT RESET")
	s = e.Settings()
	if s.ClockX != 0 || s.ClockY != 0 || s.ClockSize != 100 || s.ClockColor != "#FFCC00" {
		t.Fatalf("layout reset should move and size the clock back but keep its colour: %+v", s)
	}
	d := DefaultSettings()
	if s.TimeX != 0 || s.TimeY != 0 || s.MsgX != 0 || s.MsgY != 0 || s.TimeSize != d.TimeSize || s.MsgSize != d.MsgSize {
		t.Fatalf("layout reset: %+v", s)
	}
	run("TRANSPARENT ON")
	if !e.Settings().Transparent {
		t.Fatal("transparent not on")
	}
	run("TRANSPARENT TOGGLE")
	if e.Settings().Transparent {
		t.Fatal("transparent not toggled off")
	}
	for _, bad := range []string{"TIMEPOS 1", "TIMEPOS a b", "NUDGE TIME SIDEWAYS", "NUDGE SCREEN LEFT", "CLOCKCOLOR red", "CLOCKSIZE big", "NUDGE TIME LEFT -1", "LAYOUT", "MSGSIZE big"} {
		if _, err := e.Exec(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if !strings.Contains(stateLine(e.Snapshot()), `"msgSize":100`) {
		t.Error("state line lacks layout values")
	}
}

func TestLayoutSanitized(t *testing.T) {
	s := DefaultSettings()
	s.TimeSize, s.MsgSize, s.MsgX = 999, 0, -77
	s.Sanitize()
	if s.TimeSize != 90 || s.MsgSize != 100 || s.MsgX != -MaxPos {
		t.Fatalf("sanitize: %d %d %v", s.TimeSize, s.MsgSize, s.MsgX)
	}
	// Settings files from older versions have no message size: it defaults.
	old := DefaultSettings()
	old.MsgSize = 0
	old.Sanitize()
	if old.MsgSize != 100 {
		t.Fatalf("old file message size: %d", old.MsgSize)
	}
}
