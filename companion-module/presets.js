import { combineRgb } from '@companion-module/base'

// Colour code used on every button:
//   green  = start / go          amber = pause / resume      red = reset, clear, over time
//   blue   = presets and output modes (bright blue when active)
//   dark green / dark red = add / remove time               dark red = messages
const WHITE = combineRgb(255, 255, 255)
const BLACK = combineRgb(0, 0, 0)
const GREY = combineRgb(40, 44, 52)
const DIM = combineRgb(120, 126, 136)
const GREEN = combineRgb(0, 150, 60)
const DKGREEN = combineRgb(18, 72, 40)
const AMBER = combineRgb(255, 159, 28)
const RED = combineRgb(204, 32, 32)
const DKRED = combineRgb(86, 26, 26)
const MSG = combineRgb(96, 20, 20)
const BLUE = combineRgb(30, 50, 92)
const BRIGHTBLUE = combineRgb(59, 123, 255)

function button(category, name, text, actions, opts = {}) {
	return {
		type: 'button',
		category,
		name,
		style: {
			text,
			size: opts.size || '14',
			color: opts.color ?? WHITE,
			bgcolor: opts.bgcolor ?? GREY,
			show_topbar: false,
		},
		steps: [{ down: actions, up: [] }],
		feedbacks: opts.feedbacks || [],
	}
}
const act = (actionId, options = {}) => ({ actionId, options })
const fb = (feedbackId, options = {}, style) => (style ? { feedbackId, options, style } : { feedbackId, options })

// Categories are listed in the order Companion shows them: the buttons used
// during a show come first, read-only status buttons last.
export function getPresets() {
	const p = {}

	// ---- 1. Timer ----
	const T = '1 · Timer'
	p.go = button(T, 'Start / Pause (shows the time)', 'START\\n$(label:remaining)', [act('toggle')], {
		bgcolor: GREEN,
		feedbacks: [
			fb('state', { state: 'RUNNING' }, { bgcolor: AMBER, color: BLACK, text: 'PAUSE\\n$(label:remaining)' }),
			fb('state', { state: 'PAUSED' }, { bgcolor: GREEN, color: WHITE, text: 'RESUME\\n$(label:remaining)' }),
			fb('state', { state: 'FINISHED' }, { bgcolor: RED, color: WHITE, text: 'PAUSE OVER\\n$(label:overrun)' }),
			fb('over_held', {}, { bgcolor: AMBER, color: BLACK, text: 'RESUME OVER\\n$(label:overrun)' }),
		],
	})
	p.start = button(T, 'Start', 'START', [act('start')], {
		size: '18',
		bgcolor: DKGREEN,
		feedbacks: [fb('state', { state: 'RUNNING' }, { bgcolor: GREEN, color: WHITE })],
	})
	p.pause = button(T, 'Pause', 'PAUSE', [act('pause')], {
		size: '18',
		bgcolor: GREY,
		feedbacks: [fb('state', { state: 'PAUSED' }, { bgcolor: AMBER, color: BLACK }), fb('over_held', {}, { bgcolor: AMBER, color: BLACK })],
	})
	p.reset = button(T, 'Reset', 'RESET', [act('reset')], {
		size: '18',
		bgcolor: DKRED,
		feedbacks: [fb('state', { state: 'FINISHED' }, { bgcolor: RED, color: WHITE })],
	})
	p.time_left = button(T, 'Time left (coloured like the output)', 'LEFT\\n$(label:remaining)', [], {
		bgcolor: BLACK,
		feedbacks: [fb('timer_colour', { target: 'text' })],
	})
	p.over = button(T, 'Over time', 'OVER\\n$(label:overrun)', [], {
		color: DIM,
		bgcolor: BLACK,
		feedbacks: [fb('over_time', {}, { bgcolor: RED, color: WHITE })],
	})
	p.negative = button(T, 'Count into negative on/off', 'NEGATIVE\\nCOUNT', [act('negative', { v: 'TOGGLE' })], {
		feedbacks: [fb('negative_on', {}, { bgcolor: RED, color: WHITE, text: 'NEGATIVE\\nCOUNT ON' })],
	})

	// ---- 2. Presets ----
	const P = '2 · Presets'
	for (let i = 1; i <= 9; i++) {
		p[`preset_${i}`] = button(P, `Load preset ${i}`, `P${i}\\n$(label:preset_${i})`, [act('preset', { n: i, start: false })], {
			size: '18',
			bgcolor: BLUE,
			feedbacks: [fb('preset_loaded', { n: i }, { bgcolor: BRIGHTBLUE, color: WHITE })],
		})
	}
	for (let i = 1; i <= 9; i++) {
		p[`presetgo_${i}`] = button(P, `Load and start preset ${i}`, `GO P${i}\\n$(label:preset_${i})`, [act('preset', { n: i, start: true })], {
			size: '14',
			bgcolor: DKGREEN,
			feedbacks: [fb('preset_running', { n: i }, { bgcolor: GREEN, color: WHITE })],
		})
	}

	// ---- 3. Jog (same buttons as the app) ----
	const J = '3 · Jog'
	for (const [label, dir, t] of [
		['−1 SEC', '-', '1'],
		['−5 SEC', '-', '5'],
		['+5 SEC', '+', '5'],
		['+1 SEC', '+', '1'],
		['−1 MIN', '-', '60'],
		['−5 MIN', '-', '300'],
		['+5 MIN', '+', '300'],
		['+1 MIN', '+', '60'],
	]) {
		p[`jog_${dir === '+' ? 'add' : 'sub'}_${t}`] = button(J, `Jog ${label}`, label, [act('jog', { dir, time: t })], {
			size: '18',
			bgcolor: dir === '+' ? DKGREEN : DKRED,
		})
	}

	// ---- 4. Messages ----
	const M = '4 · Messages'
	for (let i = 1; i <= 8; i++) {
		p[`quick_${i}`] = button(M, `Quick message F${i}`, `F${i}\\n$(label:quick_${i})`, [act('quick_message', { n: i })], {
			size: 'auto',
			bgcolor: MSG,
			feedbacks: [fb('quick_showing', { n: i }, { bgcolor: RED, color: WHITE })],
		})
	}
	p.clear = button(M, 'Clear message', 'CLEAR\\nMESSAGE', [act('clear_message')], {
		bgcolor: GREY,
		feedbacks: [fb('message_active', {}, { bgcolor: RED, color: WHITE, text: 'CLEAR\\n$(label:message_left)s' })],
	})
	p.msg_toggle = button(M, 'Show / clear PLEASE WRAP UP', 'WRAP UP\\nON / OFF', [act('message_toggle', { text: 'PLEASE WRAP UP' })], {
		bgcolor: MSG,
		feedbacks: [fb('message_is', { text: 'PLEASE WRAP UP' }, { bgcolor: RED, color: WHITE })],
	})
	for (const [name, text] of [
		['5 minutes left', '5 MINUTES LEFT'],
		['1 minute left', '1 MINUTE LEFT'],
	]) {
		p[`msg_${name}`] = button(M, `Message: ${text}`, text, [act('message', { text })], {
			size: 'auto',
			bgcolor: MSG,
			feedbacks: [fb('message_is', { text }, { bgcolor: RED, color: WHITE })],
		})
	}

	// ---- 5. Output ----
	const O = '5 · Output'
	for (const mode of ['TIMER', 'CLOCK', 'BLACK']) {
		p[`mode_${mode}`] = button(O, `Output mode ${mode}`, mode, [act('mode', { mode })], {
			size: '18',
			bgcolor: GREY,
			feedbacks: [fb('mode', { mode }, { bgcolor: BRIGHTBLUE, color: WHITE })],
		})
	}
	p.progress = button(O, 'Progress bar on/off', 'PROGRESS\\nBAR', [act('progress', { v: 'TOGGLE' })], {
		feedbacks: [fb('progress_on', {}, { bgcolor: BRIGHTBLUE, color: WHITE })],
	})
	p.tod = button(O, 'Time of day on/off', 'TIME OF\\nDAY', [act('time_of_day', { v: 'TOGGLE' })], {
		feedbacks: [fb('tod_on', {}, { bgcolor: BRIGHTBLUE, color: WHITE })],
	})
	p.size_down = button(O, 'Time smaller', 'SIZE −\\n$(label:time_size)%', [act('size', { how: 'down', v: 5 })], { bgcolor: BLUE })
	p.size_up = button(O, 'Time bigger', 'SIZE +\\n$(label:time_size)%', [act('size', { how: 'up', v: 5 })], { bgcolor: BLUE })
	p.size_max = button(O, 'Time size 100%', 'SIZE\\n100%', [act('size', { how: 'set', v: 100 })], { bgcolor: BLUE })
	for (const [f, label] of [['HMS', 'HH:MM\\n:SS'], ['AUTO', 'MM:SS\\n< 1 HR'], ['MS', 'MM:SS\\nALWAYS']]) {
		p[`format_${f}`] = button(O, `Time format ${f}`, label, [act('time_format', { f })], {
			feedbacks: [fb('format_is', { f }, { bgcolor: BRIGHTBLUE, color: WHITE })],
		})
	}
	p.transparent = button(O, 'Transparent background on/off', 'TRANS-\\nPARENT', [act('transparent', { v: 'TOGGLE' })], {
		feedbacks: [fb('transparent_on', {}, { bgcolor: BRIGHTBLUE, color: WHITE })],
	})

	// ---- 6. Position ----
	const L = '6 · Position'
	const arrows = { LEFT: '◀', RIGHT: '▶', UP: '▲', DOWN: '▼' }
	for (const [what, word, xv, yv] of [['TIME', 'TIME', 'time_x', 'time_y'], ['MSG', 'MSG', 'msg_x', 'msg_y'], ['CLOCK', 'CLOCK', 'clock_x', 'clock_y']]) {
		for (const dir of ['LEFT', 'UP', 'DOWN', 'RIGHT']) {
			const v = dir === 'LEFT' || dir === 'RIGHT' ? xv : yv
			p[`nudge_${what}_${dir}`] = button(L, `Move ${word.toLowerCase()} ${dir.toLowerCase()}`, `${word} ${arrows[dir]}\\n$(label:${v})%`, [act('nudge', { what, dir, step: 1 })], {
				bgcolor: BLUE,
			})
		}
	}
	p.msg_smaller = button(L, 'Message smaller', 'MSG −\\n$(label:msg_size)%', [act('msg_size', { how: 'down', v: 10 })], { bgcolor: BLUE })
	p.msg_bigger = button(L, 'Message bigger', 'MSG +\\n$(label:msg_size)%', [act('msg_size', { how: 'up', v: 10 })], { bgcolor: BLUE })
	p.clock_smaller = button(L, 'Time of day smaller', 'CLOCK −\\n$(label:clock_size)%', [act('clock_size', { how: 'down', v: 20 })], { bgcolor: BLUE })
	p.clock_bigger = button(L, 'Time of day bigger', 'CLOCK +\\n$(label:clock_size)%', [act('clock_size', { how: 'up', v: 20 })], { bgcolor: BLUE })
	p.layout_reset = button(L, 'Reset position and zoom', 'RESET\\nLAYOUT', [act('layout_reset')], {
		feedbacks: [fb('layout_moved', {}, { bgcolor: BRIGHTBLUE, color: WHITE })],
	})

	// ---- 6. Set duration ----
	const D = '7 · Set duration'
	for (const [label, t] of [
		['1 MIN', '00:01:00'],
		['2 MIN', '00:02:00'],
		['5 MIN', '00:05:00'],
		['10 MIN', '00:10:00'],
		['15 MIN', '00:15:00'],
		['20 MIN', '00:20:00'],
		['30 MIN', '00:30:00'],
		['45 MIN', '00:45:00'],
		['60 MIN', '01:00:00'],
		['90 MIN', '01:30:00'],
	]) {
		p[`set_${t}`] = button(D, `Set ${label}`, `SET\\n${label}`, [act('set_duration', { time: t, start: false })], {
			size: '18',
			bgcolor: BLUE,
		})
	}

	// ---- 7. Status (display only) ----
	const S = '8 · Status'
	p.status_big = button(S, 'Time left, large', 'LEFT\\n$(label:remaining_short)', [], {
		size: '24',
		bgcolor: BLACK,
		feedbacks: [fb('timer_colour', { target: 'text' })],
	})
	p.status_hh = button(S, 'Hours left', 'HRS\\n$(label:remaining_hh)', [], { size: '24', bgcolor: BLACK, feedbacks: [fb('timer_colour', { target: 'text' })] })
	p.status_mm = button(S, 'Minutes left', 'MIN\\n$(label:remaining_mm)', [], { size: '24', bgcolor: BLACK, feedbacks: [fb('timer_colour', { target: 'text' })] })
	p.status_ss = button(S, 'Seconds left', 'SEC\\n$(label:remaining_ss)', [], { size: '24', bgcolor: BLACK, feedbacks: [fb('timer_colour', { target: 'text' })] })
	p.status_state = button(S, 'Timer state', 'STATE\\n$(label:state)', [], {
		feedbacks: [
			fb('state', { state: 'RUNNING' }, { bgcolor: GREEN, color: WHITE }),
			fb('state', { state: 'PAUSED' }, { bgcolor: AMBER, color: BLACK }),
			fb('state', { state: 'FINISHED' }, { bgcolor: RED, color: WHITE }),
		],
	})
	p.status_elapsed = button(S, 'Elapsed', 'ELAPSED\\n$(label:elapsed)', [])
	p.status_duration = button(S, 'Duration', 'DURATION\\n$(label:duration)', [])
	p.status_ends = button(S, 'Ends at', 'ENDS AT\\n$(label:ends_at)', [])
	p.status_clock = button(S, 'Time of day', 'TIME\\n$(label:clock)', [])
	p.status_progress = button(S, 'Percent left', 'LEFT\\n$(label:progress)%', [], {
		bgcolor: BLACK,
		feedbacks: [fb('timer_colour', { target: 'text' })],
	})

	return p
}
