import { combineRgb } from '@companion-module/base'

const hexToRgb = (hex, fallback) => {
	const m = /^#?([0-9a-f]{6})$/i.exec(hex || '')
	if (!m) return fallback
	const n = parseInt(m[1], 16)
	return combineRgb((n >> 16) & 255, (n >> 8) & 255, n & 255)
}
const WHITE = combineRgb(255, 255, 255)
const BLACK = combineRgb(0, 0, 0)

export function getFeedbacks(self) {
	const st = () => self.state || {}
	const yes = (b) => !!b
	return {
		over_time: {
			type: 'boolean',
			name: 'Speaker is over time',
			description: 'True once the countdown has passed zero.',
			defaultStyle: { bgcolor: combineRgb(204, 32, 32), color: WHITE },
			options: [],
			callback: () => (st().overrunSec | 0) > 0,
		},
		over_held: {
			type: 'boolean',
			name: 'Over-time count is paused',
			defaultStyle: { bgcolor: combineRgb(255, 159, 28), color: BLACK },
			options: [],
			callback: () => yes(st().overHeld),
		},
		negative_on: {
			type: 'boolean',
			name: 'Count into negative is on',
			defaultStyle: { bgcolor: combineRgb(204, 32, 32), color: WHITE },
			options: [],
			callback: () => yes(st().countNegative),
		},
		preset_running: {
			type: 'boolean',
			name: 'Preset is loaded and running',
			defaultStyle: { bgcolor: combineRgb(0, 150, 60), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'n',
					label: 'Preset',
					default: 1,
					choices: Array.from({ length: 9 }, (_, i) => ({ id: i + 1, label: `Preset ${i + 1}` })),
				},
			],
			callback: (fb) => st().preset === Number(fb.options.n) && st().state === 'RUNNING',
		},
		quick_showing: {
			type: 'boolean',
			name: 'Quick message is on screen',
			defaultStyle: { bgcolor: combineRgb(204, 32, 32), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'n',
					label: 'Quick message',
					default: 1,
					choices: Array.from({ length: 8 }, (_, i) => ({ id: i + 1, label: `F${i + 1}` })),
				},
			],
			callback: (fb) => {
				const s = st()
				const q = (s.quickMessages || [])[Number(fb.options.n) - 1]
				return yes(s.messageActive) && !!q && s.message === q
			},
		},
		message_is: {
			type: 'boolean',
			name: 'This message is on screen',
			defaultStyle: { bgcolor: combineRgb(204, 32, 32), color: WHITE },
			options: [{ type: 'textinput', id: 'text', label: 'Message text', default: 'PLEASE WRAP UP' }],
			callback: (fb) => {
				const s = st()
				return yes(s.messageActive) && String(s.message || '').toUpperCase() === String(fb.options.text || '').trim().toUpperCase()
			},
		},
		timer_colour: {
			type: 'advanced',
			name: 'Timer colours (green / warning / red)',
			description: 'Colours the button like the output: normal, warning and zero colours from NL Event Timer. At zero the button flashes.',
			options: [
				{
					type: 'dropdown',
					id: 'target',
					label: 'Colour the',
					default: 'bg',
					choices: [
						{ id: 'bg', label: 'Background (black text)' },
						{ id: 'text', label: 'Text (black background)' },
					],
				},
			],
			callback: (fb) => {
				const s = st()
				if (!s.phase) return {}
				const col =
					s.phase === 'zero'
						? hexToRgb(s.colorZero, combineRgb(255, 45, 45))
						: s.phase === 'warning'
							? hexToRgb(s.colorWarning, combineRgb(255, 159, 28))
							: hexToRgb(s.colorNormal, combineRgb(61, 220, 132))
				// flashes at zero, but not while counting into negative (stays readable)
				const dim = s.phase === 'zero' && !s.negative && Math.floor(Date.now() / 500) % 2 === 1
				if (fb.options.target === 'text') return { color: dim ? combineRgb(60, 0, 0) : col, bgcolor: BLACK }
				return { bgcolor: dim ? combineRgb(60, 0, 0) : col, color: BLACK }
			},
		},
		state: {
			type: 'boolean',
			name: 'Timer state is…',
			defaultStyle: { bgcolor: combineRgb(0, 150, 60), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'state',
					label: 'State',
					default: 'RUNNING',
					choices: [
						{ id: 'RUNNING', label: 'Running' },
						{ id: 'PAUSED', label: 'Paused' },
						{ id: 'STOPPED', label: 'Stopped (reset)' },
						{ id: 'FINISHED', label: 'Finished (at zero)' },
					],
				},
			],
			callback: (fb) => st().state === fb.options.state,
		},
		phase: {
			type: 'boolean',
			name: 'Colour phase is…',
			defaultStyle: { bgcolor: combineRgb(255, 159, 28), color: BLACK },
			options: [
				{
					type: 'dropdown',
					id: 'phase',
					label: 'Phase',
					default: 'warning',
					choices: [
						{ id: 'normal', label: 'Normal' },
						{ id: 'warning', label: 'Warning (under threshold)' },
						{ id: 'zero', label: 'Zero' },
					],
				},
			],
			callback: (fb) => st().phase === fb.options.phase,
		},
		mode: {
			type: 'boolean',
			name: 'Output mode is…',
			defaultStyle: { bgcolor: combineRgb(36, 54, 89), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'mode',
					label: 'Mode',
					default: 'TIMER',
					choices: [
						{ id: 'TIMER', label: 'Timer' },
						{ id: 'CLOCK', label: 'Clock' },
						{ id: 'BLACK', label: 'Black' },
					],
				},
			],
			callback: (fb) => st().mode === fb.options.mode,
		},
		message_active: {
			type: 'boolean',
			name: 'Message is on screen',
			defaultStyle: { bgcolor: combineRgb(198, 40, 40), color: WHITE },
			options: [],
			callback: () => !!st().messageActive,
		},
		preset_loaded: {
			type: 'boolean',
			name: 'Preset is loaded',
			defaultStyle: { bgcolor: combineRgb(59, 123, 255), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'n',
					label: 'Preset',
					default: 1,
					choices: Array.from({ length: 9 }, (_, i) => ({ id: i + 1, label: `Preset ${i + 1}` })),
				},
			],
			callback: (fb) => st().preset === Number(fb.options.n),
		},
		progress_on: {
			type: 'boolean',
			name: 'Progress bar is on',
			defaultStyle: { bgcolor: combineRgb(36, 54, 89), color: WHITE },
			options: [],
			callback: () => !!st().showProgress,
		},
		tod_on: {
			type: 'boolean',
			name: 'Time of day is on',
			defaultStyle: { bgcolor: combineRgb(36, 54, 89), color: WHITE },
			options: [],
			callback: () => !!st().showClock,
		},
		format_is: {
			type: 'boolean',
			name: 'Time format is…',
			defaultStyle: { bgcolor: combineRgb(59, 123, 255), color: WHITE },
			options: [
				{
					type: 'dropdown',
					id: 'f',
					label: 'Format',
					default: 'HMS',
					choices: [
						{ id: 'HMS', label: 'HH:MM:SS' },
						{ id: 'AUTO', label: 'MM:SS under an hour' },
						{ id: 'MS', label: 'Always MM:SS' },
					],
				},
			],
			callback: (fb) => (st().format || 'HMS') === fb.options.f,
		},
		transparent_on: {
			type: 'boolean',
			name: 'Transparent background is on',
			defaultStyle: { bgcolor: combineRgb(59, 123, 255), color: WHITE },
			options: [],
			callback: () => !!st().transparent,
		},
		layout_moved: {
			type: 'boolean',
			name: 'Time or message is moved or zoomed',
			description: 'True when the layout is not the normal one (LAYOUT RESET would change something).',
			defaultStyle: { bgcolor: combineRgb(59, 123, 255), color: WHITE },
			options: [],
			callback: () => {
				const s = st()
				return !!(s.timeX || s.timeY || s.msgX || s.msgY || s.clockX || s.clockY || (s.msgSize && s.msgSize !== 100) || (s.timeSize && s.timeSize !== 90) || (s.clockSize && s.clockSize !== 100))
			},
		},
		under_seconds: {
			type: 'boolean',
			name: 'Time remaining is at or below…',
			defaultStyle: { bgcolor: combineRgb(255, 159, 28), color: BLACK },
			options: [{ type: 'number', id: 'sec', label: 'Seconds', default: 300, min: 0, max: 359999 }],
			callback: (fb) => self.state != null && (self.state.remainingSec | 0) <= Number(fb.options.sec),
		},
	}
}
