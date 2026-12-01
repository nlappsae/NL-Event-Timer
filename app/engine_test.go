package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time      { return c.t }
func (c *fakeClock) add(d time.Duration) { c.t = c.t.Add(d) }
func newTestEngine() (*Engine, *fakeClock) {
	c := &fakeClock{t: time.Date(2026, 10, 10, 9, 0, 0, 0, time.Local)}
	e := NewEngine(DefaultSettings())
	e.now = c.now
	return e, c
}

func TestCountdownColoursAndZero(t *testing.T) {
	e, c := newTestEngine()
	must := func(cmd string) {
		if _, err := e.Exec(cmd); err != nil {
			t.Fatalf("%s: %v", cmd, err)
		}
	}
	must("SET 00:01:05")
	s := e.Snapshot()
	if s.Remaining != "00:01:05" || s.State != StateStopped || s.Phase != "normal" {
		t.Fatalf("after set: %+v", s.Remaining+" "+s.State+" "+s.Phase)
	}
	must("START")
	c.add(4900 * time.Millisecond)
	if s = e.Snapshot(); s.Remaining != "00:01:01" || s.Phase != "normal" {
		t.Fatalf("t+4.9: %s %s", s.Remaining, s.Phase)
	}
	c.add(100 * time.Millisecond) // exactly 60 s left
	if s = e.Snapshot(); s.Remaining != "00:01:00" || s.Phase != "warning" {
		t.Fatalf("at 1 min: %s %s", s.Remaining, s.Phase)
	}
	if s.EndsAt != "09:01:05" {
		t.Fatalf("ends at %s", s.EndsAt)
	}
	c.add(59500 * time.Millisecond)
	if s = e.Snapshot(); s.Remaining != "00:00:01" {
		t.Fatalf("last half second must still read 1: %s", s.Remaining)
	}
	c.add(10 * time.Second)
	s = e.Snapshot()
	if s.Remaining != "00:00:00" || s.State != StateFinished || s.Phase != "zero" {
		t.Fatalf("zero: %s %s %s", s.Remaining, s.State, s.Phase)
	}
	if s.Elapsed != "00:01:14" { // 1:05 counted down + 9 s over time

		t.Fatalf("elapsed %s", s.Elapsed)
	}
	must("RESET")
	if s = e.Snapshot(); s.Remaining != "00:01:05" || s.State != StateStopped {
		t.Fatalf("reset: %s %s", s.Remaining, s.State)
	}
}

func TestPauseJogAndPresets(t *testing.T) {
	e, c := newTestEngine()
	e.Exec("PRESET 1") // 5:00
	e.Exec("TOGGLE")
	c.add(30 * time.Second)
	e.Exec("TOGGLE") // pause at 4:30
	c.add(time.Hour)
	s := e.Snapshot()
	if s.Remaining != "00:04:30" || s.State != StatePaused || s.Preset != 1 {
		t.Fatalf("paused: %s %s %d", s.Remaining, s.State, s.Preset)
	}
	e.Exec("JOG +60")
	e.Exec("JOG -00:00:10")
	if s = e.Snapshot(); s.Remaining != "00:05:20" {
		t.Fatalf("jog: %s", s.Remaining)
	}
	e.Exec("JOG -1h")
	if s = e.Snapshot(); s.Remaining != "00:00:00" || s.State != StateFinished {
		t.Fatalf("jog to zero: %s %s", s.Remaining, s.State)
	}
	e.Exec("JOG +30")
	if s = e.Snapshot(); s.Remaining != "00:00:30" || s.State != StatePaused {
		t.Fatalf("jog back from zero: %s %s", s.Remaining, s.State)
	}
	e.Exec("PRESETGO 3")
	c.add(time.Second)
	if s = e.Snapshot(); s.Remaining != "00:14:59" || s.State != StateRunning {
		t.Fatalf("presetgo: %s %s", s.Remaining, s.State)
	}
	if _, err := e.Exec("PRESET 10"); err == nil {
		t.Fatal("preset 10 should fail")
	}
}

func TestMessagesAutoClearAndTakeover(t *testing.T) {
	e, c := newTestEngine()
	e.Exec("SET 5")
	e.Exec("START")
	e.Exec("MSG please wrap up")
	s := e.Snapshot()
	if !s.MessageActive || s.Takeover || s.MessageLeft != 10 {
		t.Fatalf("msg running: %+v %v %d", s.MessageActive, s.Takeover, s.MessageLeft)
	}
	c.add(6 * time.Second) // timer now at zero, message still up for 4 s
	s = e.Snapshot()
	if !s.MessageActive || !s.Takeover || s.Phase != "zero" {
		t.Fatalf("takeover at zero: %v %v %s", s.MessageActive, s.Takeover, s.Phase)
	}
	c.add(4 * time.Second)
	e.Tick()
	if s = e.Snapshot(); s.MessageActive || s.Takeover {
		t.Fatalf("auto clear after 10 s failed")
	}
	e.Exec("QUICKMSG 2")
	e.Exec("CLEAR")
	if e.Snapshot().MessageActive {
		t.Fatal("manual clear failed")
	}
	e.Exec("TAKEOVER OFF")
	e.Exec("MSG hi")
	if e.Snapshot().Takeover {
		t.Fatal("takeover should be off")
	}
	e.Exec("MODE BLACK")
	if !e.Snapshot().Takeover {
		t.Fatal("black mode messages fill the screen")
	}
}

func TestSettingsCommands(t *testing.T) {
	e, _ := newTestEngine()
	saved := 0
	e.OnSettings = func(Settings) { saved++ }
	for _, c := range []string{"THRESHOLD 00:02:00", "COLOR WARNING #112233", "SIZE 50", "SIZE +5", "SIZE -100", "AUTOCLEAR 0", "PROGRESS TOGGLE", "SETPRESET 9 3:00:00", "SETQUICKMSG 8 STAND BY"} {
		if r, err := e.Exec(c); err != nil || r != "OK" {
			t.Fatalf("%s -> %s %v", c, r, err)
		}
	}
	s := e.Settings()
	if s.Threshold != 120 || s.ColorWarning != "#112233" || s.TimeSize != MinTimeSize || s.AutoClear != 0 || s.ShowProgress || s.Presets[8] != 10800 || s.QuickMessages[7] != "STAND BY" {
		t.Fatalf("settings: %+v", s)
	}
	if saved != 9 {
		t.Fatalf("saved %d times", saved)
	}
	r, _ := e.Exec("state")
	if !strings.HasPrefix(r, "STATE {") {
		t.Fatalf("state reply %q", r)
	}
	if _, err := e.Exec("COLOR NORMAL red"); err == nil {
		t.Fatal("bad colour accepted")
	}
	if n, _ := ParseDuration("1:30:00"); n != 5400 {
		t.Fatal("parse 1:30:00")
	}
	if n, _ := ParseDuration("90"); n != 90 {
		t.Fatal("parse 90")
	}
	if n, _ := ParseDuration("15m"); n != 900 {
		t.Fatal("parse 15m")
	}
}

func TestOldSettingsGetNewQuickMessages(t *testing.T) {
	dir := t.TempDir()
	st := &Store{path: dir + "/s.json"}
	os.WriteFile(st.path, []byte(`{"quickMessages":["A","B","C","D","E","F"],"threshold":90}`), 0o644)
	s := st.Load()
	if s.QuickMessages != DefaultQuickMessages || s.Threshold != 90 || s.SettingsVer != settingsVersion {
		t.Fatalf("migration: %+v", s.QuickMessages)
	}
	s.QuickMessages[3] = "CUSTOM"
	st.Save(s)
	if st.Load().QuickMessages[3] != "CUSTOM" {
		t.Fatal("custom quick message lost after save")
	}
	e := NewEngine(DefaultSettings())
	if err := e.QuickMessage(8); err != nil || e.Snapshot().Message != "PLEASE ANNOUNCE THE NEXT SESSION" {
		t.Fatal("F8")
	}
}
