package main

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestoreRunningPausedAndExpired(t *testing.T) {
	now := time.Now()
	base := RunState{DurationSec: 600, TotalMs: 600000, Preset: 2, SavedAtUnixMs: now.Add(-20 * time.Second).UnixMilli()}

	// Running, 90 s still to go.
	rs := base
	rs.State, rs.EndAtUnixMs = StateRunning, now.Add(90*time.Second).UnixMilli()
	e := NewEngine(DefaultSettings())
	if msg := e.Restore(rs); !strings.Contains(msg, "resumed") {
		t.Fatalf("restore running: %q", msg)
	}
	s := e.Snapshot()
	if s.State != StateRunning || s.RemainingSec < 89 || s.RemainingSec > 90 || s.Duration != "00:10:00" || s.Preset != 2 {
		t.Fatalf("running restore wrong: %s %d %s %d", s.State, s.RemainingSec, s.Duration, s.Preset)
	}

	// Ran out 5 minutes ago: show zero.
	rs.EndAtUnixMs = now.Add(-5 * time.Minute).UnixMilli()
	e = NewEngine(DefaultSettings())
	e.Restore(rs)
	if s = e.Snapshot(); s.State != StateFinished || s.Phase != "zero" {
		t.Fatalf("expired restore: %s %s", s.State, s.Phase)
	}

	// Ran out 3 hours ago: ignore, start clean.
	rs.EndAtUnixMs = now.Add(-3 * time.Hour).UnixMilli()
	e = NewEngine(DefaultSettings())
	if msg := e.Restore(rs); msg != "" || e.Snapshot().State != StateStopped {
		t.Fatalf("old expired state should be ignored: %q", msg)
	}

	// Paused at 4:10.
	rs = base
	rs.State, rs.RemainingMs = StatePaused, 250000
	e = NewEngine(DefaultSettings())
	e.Restore(rs)
	if s = e.Snapshot(); s.State != StatePaused || s.Remaining != "00:04:10" {
		t.Fatalf("paused restore: %s %s", s.State, s.Remaining)
	}
	e.Start()
	if e.Snapshot().State != StateRunning {
		t.Fatal("restored paused timer must be startable")
	}

	// Saved yesterday, or damaged values: ignore.
	rs.SavedAtUnixMs = now.Add(-30 * time.Hour).UnixMilli()
	if NewEngine(DefaultSettings()).Restore(rs) != "" {
		t.Fatal("stale state should be ignored")
	}
	if NewEngine(DefaultSettings()).Restore(RunState{State: StateRunning, DurationSec: -5, SavedAtUnixMs: now.UnixMilli()}) != "" {
		t.Fatal("damaged state should be ignored")
	}
	if NewEngine(DefaultSettings()).Restore(RunState{}) != "" {
		t.Fatal("empty state should be ignored")
	}
}

func TestAdvanceByAndRev(t *testing.T) {
	e, c := newTestEngine()
	r0 := e.Rev()
	e.Exec("SET 00:05:00")
	e.Exec("START")
	if e.Rev() == r0 {
		t.Fatal("rev must change on start")
	}
	e.Exec("MSG hello")
	e.AdvanceBy(2 * time.Minute) // the laptop slept for two minutes
	s := e.Snapshot()
	if s.Remaining != "00:03:00" || s.State != StateRunning || s.MessageActive {
		t.Fatalf("after sleep: %s %s msg=%v", s.Remaining, s.State, s.MessageActive)
	}
	e.AdvanceBy(time.Hour)
	if s = e.Snapshot(); s.State != StateFinished || s.Remaining != "00:00:00" {
		t.Fatalf("slept past the end: %s %s", s.State, s.Remaining)
	}
	// Paused timers do not move during sleep.
	e.Exec("SET 00:05:00")
	e.Exec("START")
	c.add(time.Minute)
	e.Exec("PAUSE")
	e.AdvanceBy(10 * time.Minute)
	if s = e.Snapshot(); s.Remaining != "00:04:00" {
		t.Fatalf("paused must not advance: %s", s.Remaining)
	}
	// Reaching zero by itself bumps rev so the finished state gets saved.
	e.Exec("SET 2")
	e.Exec("START")
	r1 := e.Rev()
	c.add(3 * time.Second)
	if e.Rev() == r1 {
		t.Fatal("rev must change when the timer finishes")
	}
}

func testStore(t *testing.T) *Store {
	dir := t.TempDir()
	return &Store{path: filepath.Join(dir, "s.json"), backupPath: filepath.Join(dir, "s.backup.json"), statePath: filepath.Join(dir, "state.json")}
}

func TestSettingsDebounceBackupAndRecovery(t *testing.T) {
	st := testStore(t)
	s := DefaultSettings()
	s.Threshold = 90
	st.Save(s)
	for i := 40; i <= 80; i++ { // slider drag
		s.TimeSize = i
		st.SaveSoon(s)
	}
	if got := st.Load(); got.TimeSize == 80 {
		t.Fatal("SaveSoon must not write immediately")
	}
	st.Flush()
	if got := st.Load(); got.TimeSize != 80 || got.Threshold != 90 {
		t.Fatalf("flush did not write: %+v", got.TimeSize)
	}
	// The delayed write also happens by itself.
	s.TimeSize = 55
	st.SaveSoon(s)
	time.Sleep(saveDelay + 300*time.Millisecond)
	if got := st.Load(); got.TimeSize != 55 {
		t.Fatalf("delayed write missing: %d", got.TimeSize)
	}
	// Damage the main file: the backup (previous good save) is used.
	if err := os.WriteFile(st.path, []byte(`{"threshold": 12, "presets": [1,2`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := st.Load()
	if got.Threshold != 90 || got.TimeSize != 80 {
		t.Fatalf("backup not used: threshold=%d size=%d", got.Threshold, got.TimeSize)
	}
	// Both damaged: defaults, no crash.
	os.WriteFile(st.backupPath, []byte("garbage"), 0o644)
	if got = st.Load(); got.Threshold != DefaultSettings().Threshold {
		t.Fatalf("defaults expected, got %d", got.Threshold)
	}
	// No leftover temp files.
	if m, _ := filepath.Glob(filepath.Join(filepath.Dir(st.path), "*.tmp")); len(m) != 0 {
		t.Fatalf("temp files left: %v", m)
	}
}

func TestRunStatePersistenceLoop(t *testing.T) {
	st := testStore(t)
	e := NewEngine(DefaultSettings())
	stop := make(chan struct{})
	go PersistRunState(e, st, stop)
	e.Exec("SET 00:20:00")
	e.Exec("START")
	time.Sleep(600 * time.Millisecond)
	rs, ok := st.LoadRun()
	if !ok || rs.State != StateRunning || rs.DurationSec != 1200 {
		t.Fatalf("run state not saved: %v %+v", ok, rs)
	}
	e.Exec("PAUSE")
	time.Sleep(500 * time.Millisecond)
	if rs, _ = st.LoadRun(); rs.State != StatePaused || rs.RemainingMs < 1190000 {
		t.Fatalf("pause not saved: %+v", rs)
	}
	close(stop)
	// A fresh engine (as after a crash) picks it up.
	e2 := NewEngine(DefaultSettings())
	if msg := e2.Restore(rs); msg == "" || e2.Snapshot().State != StatePaused {
		t.Fatalf("restore after crash failed: %q", msg)
	}
	st.ClearRun()
	if _, ok := st.LoadRun(); ok {
		t.Fatal("ClearRun did not remove the state")
	}
}

func TestStuckClientNeverBlocks(t *testing.T) {
	a, b := net.Pipe() // unbuffered: the far end never reads
	defer b.Close()
	cl := newTCPClient(a)
	go cl.writer()
	start := time.Now()
	dropped := false
	for i := 0; i < clientQueueLen*3; i++ {
		if !cl.send("STATE {}") {
			dropped = true
			break
		}
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("send blocked for %v", time.Since(start))
	}
	if !dropped {
		t.Fatal("a client that never reads must be disconnected")
	}
	if cl.send("x") {
		t.Fatal("send to a closed client must fail")
	}
}

func TestCommandErrorIsContainedAndClientLimit(t *testing.T) {
	e := NewEngine(DefaultSettings())
	e.OnSettings = func(Settings) { panic("simulated bug") }
	r := NewRemote(e)
	r.Start(16102, 18183, []byte("x"), nil)
	if r.TCPError != "" {
		t.Fatal(r.TCPError)
	}
	c, err := net.Dial("tcp", "127.0.0.1:16102")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	rd := bufio.NewReader(c)
	read := func() string {
		for {
			c.SetReadDeadline(time.Now().Add(3 * time.Second))
			l, err := rd.ReadString('\n')
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if !strings.HasPrefix(l, "STATE ") {
				return strings.TrimSpace(l)
			}
		}
	}
	c.Write([]byte("SIZE 50\n"))
	if got := read(); got != "ERR internal error" {
		t.Fatalf("panic not contained: %q", got)
	}
	c.Write([]byte("START\n")) // the same connection and the engine still work
	if got := read(); got != "OK" || e.Snapshot().State != StateRunning {
		t.Fatalf("after contained error: %q %s", got, e.Snapshot().State)
	}

	// Client limit: extra connections are refused, existing ones keep working.
	var conns []net.Conn
	for i := 0; i < maxTCPClients+5; i++ {
		if x, err := net.Dial("tcp", "127.0.0.1:16102"); err == nil {
			conns = append(conns, x)
		}
	}
	time.Sleep(300 * time.Millisecond)
	if n := e.Snapshot().ClientsTCP; n != maxTCPClients {
		t.Fatalf("client count %d, want %d", n, maxTCPClients)
	}
	for _, x := range conns {
		x.Close()
	}
	time.Sleep(300 * time.Millisecond)
	if n := e.Snapshot().ClientsTCP; n != 1 {
		t.Fatalf("clients not cleaned up: %d", n)
	}
	c.Write([]byte("PAUSE\n"))
	if got := read(); got != "OK" {
		t.Fatalf("after limit test: %q", got)
	}
}

func TestLogIsCappedWhileRunning(t *testing.T) {
	p := filepath.Join(t.TempDir(), "log.txt")
	c, err := openCapLog(p, 4096)
	if err != nil {
		t.Fatal(err)
	}
	line := []byte(strings.Repeat("x", 99) + "\n")
	for i := 0; i < 1000; i++ { // 100 KB into a 4 KB log
		c.Write(line)
	}
	cur, _ := os.Stat(p)
	old, err := os.Stat(p + ".old")
	if err != nil || cur.Size() > 4096 || old.Size() > 4096 {
		t.Fatalf("log not capped: cur=%d old=%v err=%v", cur.Size(), old, err)
	}
}

func TestCrashExitCodes(t *testing.T) {
	for code, want := range map[int]bool{
		0:               false, // normal quit
		1:               false, // "End task" in Task Manager
		2:               true,  // Go runtime fatal error
		exitPanic:       true,  // our own panic handler
		int(0xC0000005): true,  // access violation
		int(0xC0000409): true,  // stack buffer overrun
		int(0xC000013A): false, // closed by Windows
		int(0x40010004): false, // terminated at sign-out
	} {
		if got := isCrashExit(code); got != want {
			t.Errorf("isCrashExit(%#x) = %v, want %v", uint32(code), got, want)
		}
	}
}

func TestOldFileNamesMigrate(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "NL TIMER settings.json"), []byte(`{"threshold":77}`), 0o644)
	os.WriteFile(filepath.Join(dir, "NL TIMER state.json"), []byte(`{}`), 0o644)
	os.WriteFile(filepath.Join(dir, "NL Event Timer log.txt"), []byte("new"), 0o644)
	os.WriteFile(filepath.Join(dir, "NL TIMER log.txt"), []byte("old"), 0o644)
	migrateOldFiles(dir, "NL TIMER ", "NL Event Timer ")
	st := &Store{path: filepath.Join(dir, "NL Event Timer settings.json")}
	if st.Load().Threshold != 77 {
		t.Fatal("old settings not carried over")
	}
	if _, err := os.Stat(filepath.Join(dir, "NL Event Timer state.json")); err != nil {
		t.Fatal("old state not carried over")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "NL Event Timer log.txt")); string(b) != "new" {
		t.Fatal("an existing new-name file must not be overwritten")
	}
}

func TestBackgroundPicture(t *testing.T) {
	st := testStore(t)
	e := NewEngine(DefaultSettings())
	png := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	if err := SetBackground(e, st, png); err != nil {
		t.Fatal(err)
	}
	tok := e.Settings().BgImage
	if !strings.HasSuffix(tok, ".png") {
		t.Fatalf("token %q", tok)
	}
	if b, ct, ok := st.BackgroundFile(tok); !ok || ct != "image/png" || len(b) < 50 {
		t.Fatal("picture not stored")
	}
	if !strings.HasPrefix(st.BackgroundDataURL(tok), "data:image/png;base64,") {
		t.Fatal("data URL")
	}
	// A settings save from the control window must not drop the picture.
	ns := e.Settings()
	ns.BgImage = ""
	ns.BgDim = 70
	b, _ := json.Marshal(ns)
	if _, err := e.Exec("SETTINGS " + string(b)); err != nil {
		t.Fatal(err)
	}
	if s := e.Settings(); s.BgImage != tok || s.BgDim != 70 {
		t.Fatalf("settings save: %q %d", s.BgImage, s.BgDim)
	}
	for _, bad := range []string{"hello", "data:image/gif;base64,R0lGODlhAQABAAAAACw=", "data:image/png;base64,!!!"} {
		if SetBackground(e, st, bad) == nil {
			t.Fatalf("accepted %q", bad[:10])
		}
	}
	if e.Settings().BgImage != tok {
		t.Fatal("a rejected picture must not replace the current one")
	}
	if err := SetBackground(e, st, ""); err != nil || e.Settings().BgImage != "" {
		t.Fatal("remove failed")
	}
	if _, _, ok := st.BackgroundFile(tok); ok {
		t.Fatal("file not removed")
	}
}

func TestOldGreenUpgraded(t *testing.T) {
	st := testStore(t)
	os.WriteFile(st.path, []byte(`{"settingsVersion":2,"colorNormal":"#3DDC84","colorWarning":"#FF9F1C"}`), 0o644)
	if c := st.Load().ColorNormal; c != "#25D366" {
		t.Fatalf("old default green not upgraded: %s", c)
	}
	os.WriteFile(st.path, []byte(`{"settingsVersion":2,"colorNormal":"#00FF00"}`), 0o644)
	if c := st.Load().ColorNormal; c != "#00FF00" {
		t.Fatalf("a chosen colour must be kept: %s", c)
	}
	os.WriteFile(st.path, []byte(`{"settingsVersion":3,"colorNormal":"#3DDC84"}`), 0o644)
	if c := st.Load().ColorNormal; c != "#3DDC84" {
		t.Fatalf("after the upgrade, picking the old green again must stick: %s", c)
	}
}

func TestClockFollowsReportedZone(t *testing.T) {
	e, c := newTestEngine()
	c.t = time.Date(2026, 11, 28, 6, 28, 5, 0, time.UTC) // 10:28:05 in Dubai
	if !e.SetClockOffset(4 * 60) {
		t.Fatal("offset not accepted")
	}
	e.Exec("SET 00:10:00")
	e.Exec("START")
	s := e.Snapshot()
	if s.Clock != "10:28:05" || s.EndsAt != "10:38:05" {
		t.Fatalf("clock %s ends %s", s.Clock, s.EndsAt)
	}
	if e.SetClockOffset(4*60) || e.SetClockOffset(99*60) {
		t.Fatal("same or impossible offset must be ignored")
	}
}

func TestOverTimeAndNegative(t *testing.T) {
	e, c := newTestEngine()
	e.Exec("SET 10")
	e.Exec("START")
	c.add(9500 * time.Millisecond)
	if s := e.Snapshot(); s.OverrunSec != 0 || s.Overrun != "00:00:00" || s.Negative {
		t.Fatalf("not over yet: %+v", s.Overrun)
	}
	c.add(500 * time.Millisecond) // exactly zero
	c.add(83 * time.Second)       // 1:23 over
	s := e.Snapshot()
	if s.State != StateFinished || s.Overrun != "00:01:23" || s.Remaining != "00:00:00" || s.Phase != "zero" || s.Negative {
		t.Fatalf("hold-at-zero mode: %s %s %s %s neg=%v", s.State, s.Overrun, s.Remaining, s.Phase, s.Negative)
	}
	// Count into negative: the time itself shows the over time.
	e.Exec("NEGATIVE ON")
	if s = e.Snapshot(); s.Remaining != "-00:01:23" || !s.Negative || s.Phase != "zero" {
		t.Fatalf("negative mode: %s neg=%v %s", s.Remaining, s.Negative, s.Phase)
	}
	e.Exec("HIDEHOURS ON")
	if s = e.Snapshot(); s.Remaining != "-01:23" {
		t.Fatalf("negative short: %s", s.Remaining)
	}
	e.Exec("HIDEHOURS OFF")
	// Space at zero pauses and resumes the over-time count.
	e.Exec("TOGGLE")
	c.add(time.Minute)
	if s = e.Snapshot(); s.Overrun != "00:01:23" || !s.OverHeld {
		t.Fatalf("held over time moved: %s held=%v", s.Overrun, s.OverHeld)
	}
	e.Exec("TOGGLE")
	c.add(7 * time.Second)
	if s = e.Snapshot(); s.Overrun != "00:01:30" || s.OverHeld {
		t.Fatalf("resumed over time: %s", s.Overrun)
	}
	// Sleep catch-up moves over time on too.
	e.AdvanceBy(30 * time.Second)
	if s = e.Snapshot(); s.Overrun != "00:02:00" {
		t.Fatalf("over time after sleep: %s", s.Overrun)
	}
	// +1 min at zero gives the speaker one more minute.
	e.Exec("JOG +60")
	if s = e.Snapshot(); s.State != StateRunning || s.Remaining != "00:01:00" || s.Overrun != "00:00:00" {
		t.Fatalf("jog at zero: %s %s %s", s.State, s.Remaining, s.Overrun)
	}
	// Reset clears it.
	c.add(2 * time.Minute)
	e.Exec("RESET")
	if s = e.Snapshot(); s.Overrun != "00:00:00" || s.Negative || s.State != StateStopped {
		t.Fatalf("after reset: %s %v %s", s.Overrun, s.Negative, s.State)
	}
	// Jogging down past zero stops at zero and over time starts from there.
	e.Exec("SET 00:00:30")
	e.Exec("START")
	e.Exec("JOG -60")
	c.add(5 * time.Second)
	if s = e.Snapshot(); s.State != StateFinished || s.Overrun != "00:00:05" {
		t.Fatalf("jog past zero: %s %s", s.State, s.Overrun)
	}
}

func TestOverTimeSurvivesRestart(t *testing.T) {
	e, c := newTestEngine()
	e.now = time.Now // real clock: RunState uses wall time
	_ = c
	e.Exec("SET 1")
	e.Exec("START")
	time.Sleep(1100 * time.Millisecond)
	rs := e.RunState()
	if rs.State != StateFinished || rs.ZeroAtUnixMs == 0 {
		t.Fatalf("finished state not saved with zero time: %+v", rs)
	}
	rs.ZeroAtUnixMs -= 95000 // as if NL Event Timer had been closed for 95 s
	e2 := NewEngine(DefaultSettings())
	if msg := e2.Restore(rs); !strings.Contains(msg, "over") {
		t.Fatalf("restore message %q", msg)
	}
	if s := e2.Snapshot(); s.State != StateFinished || s.OverrunSec < 95 || s.OverrunSec > 97 {
		t.Fatalf("over time after restart: %s %d", s.State, s.OverrunSec)
	}
	// Held over time comes back held, at the same value.
	e2.Exec("PAUSE")
	held := e2.RunState()
	e3 := NewEngine(DefaultSettings())
	e3.Restore(held)
	if s := e3.Snapshot(); !s.OverHeld || s.OverrunSec < 95 || s.OverrunSec > 97 {
		t.Fatalf("held over time after restart: %v %d", s.OverHeld, s.OverrunSec)
	}
	// A countdown that ran out while closed comes back over time, not just zero.
	run := RunState{State: StateRunning, DurationSec: 600, TotalMs: 600000, SavedAtUnixMs: time.Now().Add(-5 * time.Minute).UnixMilli(), EndAtUnixMs: time.Now().Add(-2 * time.Minute).UnixMilli()}
	e4 := NewEngine(DefaultSettings())
	e4.Restore(run)
	if s := e4.Snapshot(); s.State != StateFinished || s.OverrunSec < 119 || s.OverrunSec > 121 {
		t.Fatalf("ran out while closed: %s %d", s.State, s.OverrunSec)
	}
}
