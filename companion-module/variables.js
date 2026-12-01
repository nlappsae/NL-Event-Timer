export function fmtShort(sec) {
	sec = Math.max(0, sec | 0)
	const h = Math.floor(sec / 3600)
	const m = Math.floor(sec / 60) % 60
	const s = sec % 60
	const p = (n) => String(n).padStart(2, '0')
	return h ? `${h}:${p(m)}:${p(s)}` : `${m}:${p(s)}`
}

export function getVariables() {
	const v = [
		{ variableId: 'remaining', name: 'Time remaining (hh:mm:ss)' },
		{ variableId: 'remaining_short', name: 'Time remaining, short (m:ss or h:mm:ss)' },
		{ variableId: 'remaining_hh', name: 'Time remaining: hours' },
		{ variableId: 'remaining_mm', name: 'Time remaining: minutes' },
		{ variableId: 'remaining_ss', name: 'Time remaining: seconds' },
		{ variableId: 'remaining_seconds', name: 'Time remaining in seconds' },
		{ variableId: 'elapsed', name: 'Time elapsed (hh:mm:ss)' },
		{ variableId: 'duration', name: 'Duration set (hh:mm:ss)' },
		{ variableId: 'ends_at', name: 'Time of day the timer ends (hh:mm:ss)' },
		{ variableId: 'state', name: 'Timer state (STOPPED, RUNNING, PAUSED, FINISHED)' },
		{ variableId: 'phase', name: 'Colour phase (normal, warning, zero)' },
		{ variableId: 'progress', name: 'Time remaining in percent' },
		{ variableId: 'mode', name: 'Output mode (TIMER, CLOCK, BLACK)' },
		{ variableId: 'clock', name: 'Time of day on the NL Event Timer computer' },
		{ variableId: 'message', name: 'Last message text' },
		{ variableId: 'message_active', name: 'Message on screen (true/false)' },
		{ variableId: 'message_left', name: 'Seconds until the message clears' },
		{ variableId: 'preset', name: 'Loaded preset number (0 = none)' },
		{ variableId: 'time_size', name: 'Output time size (%)' },
		{ variableId: 'threshold', name: 'Warning threshold (hh:mm:ss)' },
		{ variableId: 'overrun', name: 'Over time (hh:mm:ss), 00:00:00 when not over' },
		{ variableId: 'overrun_seconds', name: 'Over time in seconds' },
		{ variableId: 'over', name: 'Speaker is over time (true/false)' },
		{ variableId: 'negative', name: 'Count into negative is on (true/false)' },
		{ variableId: 'version', name: 'NL Event Timer version' },
	]
	for (let i = 1; i <= 9; i++) v.push({ variableId: `preset_${i}`, name: `Preset ${i} duration` })
	for (let i = 1; i <= 8; i++) v.push({ variableId: `quick_${i}`, name: `Quick message F${i}` })
	return v
}

const hms = (sec) => {
	sec = Math.max(0, sec | 0)
	const p = (n) => String(n).padStart(2, '0')
	return `${p(Math.floor(sec / 3600))}:${p(Math.floor(sec / 60) % 60)}:${p(sec % 60)}`
}

export function variableValues(s) {
	const r = s.remainingSec | 0
	const out = {
		remaining: s.remaining,
		remaining_short: fmtShort(r),
		remaining_hh: String(Math.floor(r / 3600)).padStart(2, '0'),
		remaining_mm: String(Math.floor(r / 60) % 60).padStart(2, '0'),
		remaining_ss: String(r % 60).padStart(2, '0'),
		remaining_seconds: r,
		elapsed: s.elapsed,
		duration: s.duration,
		ends_at: s.endsAt || '--:--:--',
		state: s.state,
		phase: s.phase,
		progress: Math.round((s.progress || 0) * 100),
		mode: s.mode,
		clock: s.clock,
		message: s.message || '',
		message_active: !!s.messageActive,
		message_left: s.messageLeft | 0,
		preset: s.preset | 0,
		time_size: s.timeSize,
		threshold: hms(s.threshold),
		overrun: s.overrun || '00:00:00',
		overrun_seconds: s.overrunSec | 0,
		over: (s.overrunSec | 0) > 0,
		negative: !!s.countNegative,
		version: s.version,
	}
	;(s.presets || []).forEach((p, i) => (out[`preset_${i + 1}`] = fmtShort(p)))
	;(s.quickMessages || []).forEach((m, i) => (out[`quick_${i + 1}`] = m || ''))
	return out
}
