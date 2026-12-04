package main

import (
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const AppVersion = "0.6.1"

// Settings are everything the operator can configure. They are saved as JSON
// next to the exe (portable), or in %APPDATA%\NL Event Timer when that folder is
// not writable.
type Settings struct {
	Presets        [9]int    `json:"presets"`        // seconds
	QuickMessages  [8]string `json:"quickMessages"`  // F1–F8
	Threshold      int       `json:"threshold"`      // seconds remaining when the warning colour starts
	ColorNormal    string    `json:"colorNormal"`    // timer colour
	ColorWarning   string    `json:"colorWarning"`   // under threshold
	ColorZero      string    `json:"colorZero"`      // zero + messages
	Background     string    `json:"background"`     // output background
	BgImage        string    `json:"bgImage"`        // background picture: "" = none, else a version token (set by the app)
	BgFit          string    `json:"bgFit"`          // "cover" (fill the screen) or "contain" (whole picture)
	BgDim          int       `json:"bgDim"`          // 0-90 % darkening over the picture, so the time stays readable
	AutoClear      int       `json:"autoClear"`      // seconds, 0 = keep until cleared
	TakeoverAtZero bool      `json:"takeoverAtZero"` // message fills the screen when timer is at zero
	HideHours      bool      `json:"hideHours"`      // show MM:SS when under an hour
	MinutesOnly    bool      `json:"minutesOnly"`    // always MM:SS; minutes go past 59 (90:00)
	Transparent    bool      `json:"transparent"`    // output page has no background (browser sources in vMix, OBS…)
	CountNegative  bool      `json:"countNegative"`  // after zero, show the time over as a negative count
	ShowProgress   bool      `json:"showProgress"`
	ShowClock      bool      `json:"showClock"`
	TimeSize       int       `json:"timeSize"` // 30–200 % of the largest size that fits
	TimeX          float64   `json:"timeX"`    // time position: offset in % of the screen width (−50…50)
	TimeY          float64   `json:"timeY"`    // …and of the screen height
	MsgSize        int       `json:"msgSize"`  // 20–200 % of the largest message size that fits
	MsgX           float64   `json:"msgX"`     // message position, as for the time
	MsgY           float64   `json:"msgY"`
	ClockColor     string    `json:"clockColor"` // time of day shown with the timer
	ClockSize      int       `json:"clockSize"`  // 20–400 % of its normal size
	ClockX         float64   `json:"clockX"`     // its position, as for the time
	ClockY         float64   `json:"clockY"`
	TCPPort        int       `json:"tcpPort"`       // Companion / raw TCP
	HTTPPort       int       `json:"httpPort"`      // web view + HTTP API
	DisplayDevice  string    `json:"displayDevice"` // "" = automatic
	LastDuration   int       `json:"lastDuration"`  // seconds
	SettingsVer    int       `json:"settingsVersion"`
}

// settingsVersion 2: eight quick messages (F1–F8) with the house list.
// settingsVersion 3: the timer green became WhatsApp green (#25D366).
const settingsVersion = 3

const oldDefaultGreen = "#3DDC84"

var DefaultQuickMessages = [8]string{
	"TIME UP",
	"PLEASE WRAP UP",
	"PLEASE SPEAK LOUDER",
	"NO Q&A",
	"PLEASE TAKE MORE Qs",
	"PLEASE END THE SESSION",
	"PLEASE ANNOUNCE THE BREAK",
	"PLEASE ANNOUNCE THE NEXT SESSION",
}

func DefaultSettings() Settings {
	return Settings{
		Presets:        [9]int{300, 600, 900, 1200, 1800, 2700, 3600, 5400, 7200},
		QuickMessages:  DefaultQuickMessages,
		SettingsVer:    settingsVersion,
		Threshold:      60,
		ColorNormal:    "#25D366",
		ColorWarning:   "#FF9F1C",
		ColorZero:      "#FF2D2D",
		Background:     "#000000",
		BgFit:          "cover",
		BgDim:          40,
		AutoClear:      10,
		TakeoverAtZero: true,
		ShowProgress:   true,
		TimeSize:       90,
		MsgSize:        100,
		ClockColor:     "#BFBFBF",
		ClockSize:      100,
		TCPPort:        6100,
		HTTPPort:       8181,
		LastDuration:   900,
	}
}

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// Sanitize clamps every field to a safe value so a hand-edited or damaged
// settings file can never break the show.
func (s *Settings) Sanitize() {
	d := DefaultSettings()
	for i := range s.Presets {
		if s.Presets[i] < 0 || s.Presets[i] > MaxSeconds {
			s.Presets[i] = d.Presets[i]
		}
	}
	for i := range s.QuickMessages {
		s.QuickMessages[i] = cleanMessage(s.QuickMessages[i])
	}
	if s.Threshold < 0 || s.Threshold > MaxSeconds {
		s.Threshold = d.Threshold
	}
	fixColor := func(c *string, def string) {
		if !hexColor.MatchString(*c) {
			*c = def
		}
		*c = strings.ToUpper(*c)
	}
	fixColor(&s.ColorNormal, d.ColorNormal)
	fixColor(&s.ColorWarning, d.ColorWarning)
	fixColor(&s.ColorZero, d.ColorZero)
	fixColor(&s.Background, d.Background)
	fixColor(&s.ClockColor, d.ClockColor)
	if s.ClockSize < MinClockSize || s.ClockSize > MaxClockSize {
		s.ClockSize = d.ClockSize
	}
	if s.BgFit != "cover" && s.BgFit != "contain" {
		s.BgFit = d.BgFit
	}
	if s.BgDim < 0 || s.BgDim > 90 {
		s.BgDim = d.BgDim
	}
	if len(s.BgImage) > 64 {
		s.BgImage = ""
	}
	if s.AutoClear < 0 || s.AutoClear > 3600 {
		s.AutoClear = d.AutoClear
	}
	if s.TimeSize < MinTimeSize || s.TimeSize > MaxTimeSize {
		s.TimeSize = d.TimeSize
	}
	if s.MsgSize < MinMsgSize || s.MsgSize > MaxMsgSize {
		s.MsgSize = d.MsgSize
	}
	for _, p := range []*float64{&s.TimeX, &s.TimeY, &s.MsgX, &s.MsgY, &s.ClockX, &s.ClockY} {
		*p = clampPos(*p)
	}
	if s.TCPPort < 1 || s.TCPPort > 65535 {
		s.TCPPort = d.TCPPort
	}
	if s.HTTPPort < 1 || s.HTTPPort > 65535 {
		s.HTTPPort = d.HTTPPort
	}
	if s.LastDuration < 0 || s.LastDuration > MaxSeconds {
		s.LastDuration = d.LastDuration
	}
}

// FormatName is the time format as the FORMAT command spells it.
func (s Settings) FormatName() string {
	switch {
	case s.MinutesOnly:
		return "MS"
	case s.HideHours:
		return "AUTO"
	}
	return "HMS"
}

// clampPos keeps a position offset within ±50 % of the screen, in steps of 0.1.
func clampPos(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	v = math.Max(-MaxPos, math.Min(MaxPos, v))
	return math.Round(v*10) / 10
}

func cleanMessage(m string) string {
	m = strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == '\t' {
			return ' '
		}
		if r < 32 {
			return -1
		}
		return r
	}, m)
	m = strings.TrimSpace(m)
	if len([]rune(m)) > 200 {
		m = string([]rune(m)[:200])
	}
	return m
}

// Store loads and saves the settings file, its backup and the run state.
// All files sit next to the exe (portable), or in %APPDATA%\NL Event Timer when
// that folder is not writable.
type Store struct {
	mu         sync.Mutex
	path       string // settings
	backupPath string // previous good settings
	statePath  string // run state for crash-resume

	pending  *Settings   // waiting to be written by SaveSoon
	timer    *time.Timer // fires the delayed write
	lastSave []byte      // what is on disk now, to skip identical writes
}

// saveDelay groups bursts of changes (dragging the size slider sends dozens)
// into one disk write.
const saveDelay = 400 * time.Millisecond

func NewStore() *Store {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		if canWrite(dir) {
			migrateOldFiles(dir, "NL TIMER ", "NL Event Timer ")
			return &Store{
				path:       filepath.Join(dir, "NL Event Timer settings.json"),
				backupPath: filepath.Join(dir, "NL Event Timer settings.backup.json"),
				statePath:  filepath.Join(dir, "NL Event Timer state.json"),
			}
		}
	}
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	dir := filepath.Join(base, "NL Event Timer")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		// The app used to be called NL TIMER: carry its folder over.
		if _, err := os.Stat(filepath.Join(base, "NL TIMER")); err == nil {
			_ = os.Rename(filepath.Join(base, "NL TIMER"), dir)
		}
	}
	_ = os.MkdirAll(dir, 0o755)
	return &Store{
		path:       filepath.Join(dir, "settings.json"),
		backupPath: filepath.Join(dir, "settings.backup.json"),
		statePath:  filepath.Join(dir, "state.json"),
	}
}

// migrateOldFiles renames files left by the previous app name (NL TIMER) so
// settings, the settings backup, the running countdown and the log carry
// over. A file that already exists under the new name is never touched.
func migrateOldFiles(dir, oldPrefix, newPrefix string) {
	for _, name := range []string{"settings.json", "settings.backup.json", "state.json", "log.txt", "log.txt.old", "crash.txt"} {
		from := filepath.Join(dir, oldPrefix+name)
		to := filepath.Join(dir, newPrefix+name)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if _, err := os.Stat(to); err == nil {
			continue
		}
		_ = os.Rename(from, to)
	}
}

func canWrite(dir string) bool {
	f, err := os.CreateTemp(dir, ".nltimer-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

func (st *Store) Path() string { return st.path }

// writeFileAtomic writes to a temporary file, forces it to disk and then
// swaps it into place, so a crash or power cut can never leave a half
// written file behind.
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// readSettings parses one settings file on top of the defaults.
func readSettings(path string) (Settings, error) {
	s := DefaultSettings()
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	s.SettingsVer = 0
	if err := json.Unmarshal(b, &s); err != nil {
		return DefaultSettings(), err
	}
	return s, nil
}

// Load reads the settings. A damaged settings file falls back to the backup
// of the previous good one, and only then to the defaults.
func (st *Store) Load() Settings {
	s := DefaultSettings()
	if st == nil || st.path == "" {
		return s
	}
	loaded, err := readSettings(st.path)
	switch {
	case err == nil:
		s = loaded
	case os.IsNotExist(err):
		// first run: defaults
	default:
		log.Printf("settings file is damaged (%v); trying the backup", err)
		if b, berr := readSettings(st.backupPath); berr == nil {
			s = b
			log.Printf("settings restored from backup")
		} else {
			log.Printf("no usable backup (%v); using defaults", berr)
		}
	}
	if s.SettingsVer < 2 {
		// Older settings files had six different quick messages.
		s.QuickMessages = DefaultQuickMessages
	}
	if s.SettingsVer < 3 && strings.EqualFold(s.ColorNormal, oldDefaultGreen) {
		// The old default green is replaced; a colour the operator picked is kept.
		s.ColorNormal = DefaultSettings().ColorNormal
	}
	if s.SettingsVer < settingsVersion {
		s.SettingsVer = settingsVersion
	}
	s.Sanitize()
	return s
}

// Save writes the settings now.
func (st *Store) Save(s Settings) {
	if st == nil || st.path == "" {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	st.pending = nil
	st.writeLocked(s)
}

// SaveSoon writes the settings shortly, replacing any write still waiting.
func (st *Store) SaveSoon(s Settings) {
	if st == nil || st.path == "" {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	st.pending = &s
	if st.timer == nil {
		st.timer = time.AfterFunc(saveDelay, st.Flush)
	} else {
		st.timer.Reset(saveDelay)
	}
}

// Flush writes anything SaveSoon is still holding. Call it before exit.
func (st *Store) Flush() {
	if st == nil {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.pending != nil {
		s := *st.pending
		st.pending = nil
		st.writeLocked(s)
	}
}

func (st *Store) writeLocked(s Settings) {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	if st.lastSave != nil && string(b) == string(st.lastSave) {
		return
	}
	// Keep the file being replaced as the backup, but only if it is intact.
	if old, err := os.ReadFile(st.path); st.backupPath != "" && err == nil && json.Valid(old) && len(old) > 2 {
		if err := writeFileAtomic(st.backupPath, old); err != nil {
			log.Printf("settings backup failed: %v", err)
		}
	}
	if err := writeFileAtomic(st.path, b); err != nil {
		log.Printf("settings save failed: %v", err)
		return
	}
	st.lastSave = b
}

// ---- run state (crash-resume) --------------------------------------------

func (st *Store) SaveRun(rs RunState) {
	if st == nil || st.statePath == "" {
		return
	}
	b, err := json.Marshal(rs)
	if err != nil {
		return
	}
	if err := writeFileAtomic(st.statePath, b); err != nil {
		log.Printf("run state save failed: %v", err)
	}
}

func (st *Store) LoadRun() (RunState, bool) {
	var rs RunState
	if st == nil || st.statePath == "" {
		return rs, false
	}
	b, err := os.ReadFile(st.statePath)
	if err != nil || json.Unmarshal(b, &rs) != nil {
		return RunState{}, false
	}
	return rs, true
}

// ClearRun removes the run state, so the next start is a clean one. It is
// used when the operator closes NL Event Timer on purpose.
func (st *Store) ClearRun() {
	if st != nil && st.statePath != "" {
		_ = os.Remove(st.statePath)
	}
}

// PersistRunState saves the run state whenever it changes, until stop is
// closed. An unexpected error is logged and the loop carries on.
func PersistRunState(e *Engine, st *Store, stop <-chan struct{}) {
	var last uint64
	first := true
	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("run state loop error (continuing): %v", r)
				}
			}()
			t := time.NewTicker(200 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-stop:
					return
				case <-t.C:
					if rev := e.Rev(); first || rev != last {
						first, last = false, rev
						st.SaveRun(e.RunState())
					}
				}
			}
		}()
		select {
		case <-stop:
			return
		default:
			time.Sleep(time.Second)
		}
	}
}
