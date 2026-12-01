package main

import (
	"fmt"
	"time"
)

// RunState is the part of the timer that must survive a crash, a forced
// Windows restart or a power cut: where the countdown was and whether it was
// running. It is written to "NL Event Timer state.json" whenever it changes.
type RunState struct {
	State         string `json:"state"`
	RemainingMs   int64  `json:"remainingMs"`  // valid when not running
	EndAtUnixMs   int64  `json:"endAtUnixMs"`  // valid when running (wall clock)
	TotalMs       int64  `json:"totalMs"`      // duration plus jogs
	DurationSec   int    `json:"durationSec"`  // what the operator set
	Preset        int    `json:"preset"`       // 1-9 or 0
	ZeroAtUnixMs  int64  `json:"zeroAtUnixMs"` // FINISHED, counting: when zero was reached (wall clock)
	OverMs        int64  `json:"overMs"`       // FINISHED, held: over time at the moment it was paused
	OverHeld      bool   `json:"overHeld"`
	SavedAtUnixMs int64  `json:"savedAtUnixMs"` // when this was written
}

const (
	// A saved countdown is only resumed if it was written recently…
	runStateMaxAge = 12 * time.Hour
	// …and a countdown that ran out while the app was closed is shown at
	// zero only if it ended recently; otherwise the timer starts reset.
	runStateMaxOverrun = time.Hour
)

// Rev changes every time the run state changes; the persistence loop uses
// it to know when to save.
func (e *Engine) Rev() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.curRemaining() // latches FINISHED (and bumps rev) when time is up
	return e.rev
}

// RunState returns the current run state for saving.
func (e *Engine) RunState() RunState {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.curRemaining()
	wall := time.Now()
	rs := RunState{
		State:         e.state,
		RemainingMs:   int64(r / time.Millisecond),
		TotalMs:       int64(e.total / time.Millisecond),
		DurationSec:   int(e.duration / time.Second),
		Preset:        e.preset,
		SavedAtUnixMs: wall.UnixMilli(),
	}
	if e.state == StateRunning {
		rs.EndAtUnixMs = wall.Add(r).UnixMilli()
	}
	if e.state == StateFinished {
		o := e.curOver()
		rs.OverHeld = e.overHeld
		rs.OverMs = int64(o / time.Millisecond)
		if !e.overHeld {
			rs.ZeroAtUnixMs = wall.Add(-o).UnixMilli()
		}
	}
	return rs
}

// Restore applies a saved run state after a restart. It returns a short
// description of what was restored, or "" if the saved state was ignored
// (too old, damaged, or simply a stopped timer).
func (e *Engine) Restore(rs RunState) string {
	wall := time.Now()
	age := wall.Sub(time.UnixMilli(rs.SavedAtUnixMs))
	if rs.SavedAtUnixMs <= 0 || age < -time.Minute || age > runStateMaxAge {
		return ""
	}
	maxD := time.Duration(MaxSeconds) * time.Second
	total := time.Duration(rs.TotalMs) * time.Millisecond
	if rs.DurationSec < 0 || rs.DurationSec > MaxSeconds || total < 0 || total > 2*maxD {
		return ""
	}
	if rs.Preset < 0 || rs.Preset > 9 {
		rs.Preset = 0
	}
	clampD := func(d time.Duration) time.Duration {
		if d < 0 {
			return 0
		}
		if d > maxD {
			return maxD
		}
		return d
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	apply := func(state string, remaining time.Duration) {
		e.duration = time.Duration(rs.DurationSec) * time.Second
		e.total = total
		if e.total < remaining {
			e.total = remaining
		}
		e.preset = rs.Preset
		e.remaining = remaining
		e.state = state
		if state == StateRunning {
			e.endAt = e.now().Add(remaining)
		}
		e.rev++
	}
	applyOver := func(over time.Duration, held bool) {
		apply(StateFinished, 0)
		e.setOver(clampD(over), held)
	}
	switch rs.State {
	case StateRunning:
		rem := time.UnixMilli(rs.EndAtUnixMs).Sub(wall)
		switch {
		case rem > 0:
			rem = clampD(rem)
			apply(StateRunning, rem)
			return fmt.Sprintf("countdown resumed with %s remaining", FormatHMS(ceilSec(rem)))
		case rem > -runStateMaxOverrun:
			applyOver(-rem, false)
			return fmt.Sprintf("countdown ended while NL Event Timer was closed; now %s over", FormatHMS(ceilSec(-rem)))
		}
	case StatePaused:
		rem := clampD(time.Duration(rs.RemainingMs) * time.Millisecond)
		if rem > 0 {
			apply(StatePaused, rem)
			return fmt.Sprintf("paused countdown restored at %s", FormatHMS(ceilSec(rem)))
		}
	case StateFinished:
		if rs.OverHeld {
			if age < runStateMaxOverrun {
				over := time.Duration(rs.OverMs) * time.Millisecond
				applyOver(over, true)
				return fmt.Sprintf("paused over time restored at %s", FormatHMS(int(over/time.Second)))
			}
			break
		}
		over := time.Duration(0)
		if rs.ZeroAtUnixMs > 0 {
			over = wall.Sub(time.UnixMilli(rs.ZeroAtUnixMs))
		}
		if over >= 0 && over < runStateMaxOverrun {
			applyOver(over, false)
			return fmt.Sprintf("over time restored: %s over", FormatHMS(int(over/time.Second)))
		}
	}
	return ""
}

// AdvanceBy moves the countdown (and the message auto-clear) forward by d.
// It is used after the computer wakes from sleep, when real time passed
// that the steady clock did not count.
func (e *Engine) AdvanceBy(d time.Duration) {
	if d <= 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state == StateRunning {
		e.endAt = e.endAt.Add(-d)
		e.rev++
	}
	if e.state == StateFinished && !e.overHeld && !e.zeroAt.IsZero() {
		e.zeroAt = e.zeroAt.Add(-d) // the over-time count also missed the sleep
		e.rev++
	}
	if e.msgActive && !e.msgUntil.IsZero() {
		e.msgUntil = e.msgUntil.Add(-d)
	}
	e.curRemaining()
}
