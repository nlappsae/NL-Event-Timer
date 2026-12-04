const nums = (n, prefix = '') => Array.from({ length: n }, (_, i) => ({ id: i + 1, label: `${prefix}${i + 1}` }))
const onOff = [
	{ id: 'TOGGLE', label: 'Toggle' },
	{ id: 'ON', label: 'On' },
	{ id: 'OFF', label: 'Off' },
]

export function getActions(self) {
	const simple = (name, cmd) => ({ name, options: [], callback: () => self.send(cmd) })
	return {
		toggle: simple('Start / Pause (toggle)', 'TOGGLE'),
		start: simple('Start', 'START'),
		pause: simple('Pause', 'PAUSE'),
		reset: simple('Reset', 'RESET'),

		set_duration: {
			name: 'Set duration (loads and resets)',
			options: [
				{
					type: 'textinput',
					id: 'time',
					label: 'Duration (hh:mm:ss, mm:ss, or e.g. 15m, 90s)',
					default: '00:15:00',
					useVariables: true,
				},
				{ type: 'checkbox', id: 'start', label: 'Start immediately', default: false },
			],
			callback: async (a) => {
				const t = await self.parseVariablesInString(a.options.time)
				self.send('SET ' + t)
				if (a.options.start) self.send('START')
			},
		},
		preset: {
			name: 'Load preset',
			options: [
				{ type: 'dropdown', id: 'n', label: 'Preset', default: 1, choices: nums(9, 'Preset ') },
				{ type: 'checkbox', id: 'start', label: 'Start immediately', default: false },
			],
			callback: (a) => self.send((a.options.start ? 'PRESETGO ' : 'PRESET ') + a.options.n),
		},
		store_preset: {
			name: 'Change a preset duration',
			options: [
				{ type: 'dropdown', id: 'n', label: 'Preset', default: 1, choices: nums(9, 'Preset ') },
				{ type: 'textinput', id: 'time', label: 'Duration (hh:mm:ss)', default: '00:10:00', useVariables: true },
			],
			callback: async (a) => self.send(`SETPRESET ${a.options.n} ${await self.parseVariablesInString(a.options.time)}`),
		},
		jog: {
			name: 'Jog (add or remove time)',
			options: [
				{
					type: 'dropdown',
					id: 'dir',
					label: 'Direction',
					default: '+',
					choices: [
						{ id: '+', label: 'Add time' },
						{ id: '-', label: 'Remove time' },
					],
				},
				{ type: 'textinput', id: 'time', label: 'Amount (seconds, mm:ss or hh:mm:ss)', default: '60', useVariables: true },
			],
			callback: async (a) => self.send(`JOG ${a.options.dir}${await self.parseVariablesInString(a.options.time)}`),
		},

		message: {
			name: 'Show message',
			options: [{ type: 'textinput', id: 'text', label: 'Message', default: 'PLEASE WRAP UP', useVariables: true }],
			callback: async (a) => {
				const t = (await self.parseVariablesInString(a.options.text)).trim()
				if (t) self.send('MSG ' + t)
			},
		},
		quick_message: {
			name: 'Show quick message (F1–F8)',
			options: [{ type: 'dropdown', id: 'n', label: 'Quick message', default: 1, choices: nums(8, 'F') }],
			callback: (a) => self.send('QUICKMSG ' + a.options.n),
		},
		clear_message: {
			name: 'Clear message',
			options: [],
			callback: () => {
				self.send('CLEAR')
				self.noteMessage(null) // update right away, before NL Event Timer's next update arrives
			},
		},
		message_toggle: {
			name: 'Show / clear message (toggle)',
			options: [{ type: 'textinput', id: 'text', label: 'Message', default: 'PLEASE WRAP UP', useVariables: true }],
			callback: async (a) => {
				const t = (await self.parseVariablesInString(a.options.text)).replace(/\s+/g, ' ').trim()
				if (!t) return
				const s = self.state || {}
				// Clears only if this message is the one on screen; otherwise shows it.
				if (s.messageActive && String(s.message || '').toUpperCase() === t.toUpperCase()) {
					self.send('CLEAR')
					self.noteMessage(null)
				} else {
					self.send('MSG ' + t)
					self.noteMessage(t)
				}
			},
		},
		set_quick_message: {
			name: 'Change a quick message text',
			options: [
				{ type: 'dropdown', id: 'n', label: 'Quick message', default: 1, choices: nums(8, 'F') },
				{ type: 'textinput', id: 'text', label: 'Text', default: '', useVariables: true },
			],
			callback: async (a) => self.send(`SETQUICKMSG ${a.options.n} ${await self.parseVariablesInString(a.options.text)}`),
		},

		mode: {
			name: 'Output mode',
			options: [
				{
					type: 'dropdown',
					id: 'mode',
					label: 'Mode',
					default: 'TIMER',
					choices: [
						{ id: 'TIMER', label: 'Timer' },
						{ id: 'CLOCK', label: 'Clock (time of day)' },
						{ id: 'BLACK', label: 'Black' },
					],
				},
			],
			callback: (a) => self.send('MODE ' + a.options.mode),
		},
		progress: {
			name: 'Progress bar on output',
			options: [{ type: 'dropdown', id: 'v', label: 'Progress bar', default: 'TOGGLE', choices: onOff }],
			callback: (a) => self.send('PROGRESS ' + a.options.v),
		},
		time_of_day: {
			name: 'Time of day on output (timer mode)',
			options: [{ type: 'dropdown', id: 'v', label: 'Time of day', default: 'TOGGLE', choices: onOff }],
			callback: (a) => self.send('CLOCKDISPLAY ' + a.options.v),
		},
		negative: {
			name: 'Count into negative after zero',
			options: [{ type: 'dropdown', id: 'v', label: 'Count into negative', default: 'TOGGLE', choices: onOff }],
			callback: (a) => self.send('NEGATIVE ' + a.options.v),
		},
		takeover: {
			name: 'Message fills the screen at zero',
			options: [{ type: 'dropdown', id: 'v', label: 'Full screen at zero', default: 'TOGGLE', choices: onOff }],
			callback: (a) => self.send('TAKEOVER ' + a.options.v),
		},
		size: {
			name: 'Output time zoom',
			options: [
				{
					type: 'dropdown',
					id: 'how',
					label: 'Change',
					default: 'up',
					choices: [
						{ id: 'up', label: 'Bigger' },
						{ id: 'down', label: 'Smaller' },
						{ id: 'set', label: 'Set to' },
					],
				},
				{ type: 'number', id: 'v', label: 'Percent (step or value)', default: 5, min: 1, max: 200 },
			],
			callback: (a) => {
				const v = Number(a.options.v) || 5
				if (a.options.how === 'set') self.send('SIZE ' + v)
				else self.send('SIZE ' + (a.options.how === 'up' ? '+' : '-') + v)
			},
		},
		position: {
			name: 'Move the time, message or time of day (set position)',
			options: [
				{ type: 'dropdown', id: 'what', label: 'Item', default: 'TIMEPOS', choices: [{ id: 'TIMEPOS', label: 'Time' }, { id: 'MSGPOS', label: 'Message' }, { id: 'CLOCKPOS', label: 'Time of day' }] },
				{ type: 'number', id: 'x', label: 'Left/right (% of screen, −50 to 50)', default: 0, min: -50, max: 50, step: 0.5 },
				{ type: 'number', id: 'y', label: 'Up/down (% of screen, −50 to 50)', default: 0, min: -50, max: 50, step: 0.5 },
			],
			callback: (a) => self.send(`${a.options.what} ${Number(a.options.x) || 0} ${Number(a.options.y) || 0}`),
		},
		nudge: {
			name: 'Nudge the time, message or time of day',
			options: [
				{ type: 'dropdown', id: 'what', label: 'Item', default: 'TIME', choices: [{ id: 'TIME', label: 'Time' }, { id: 'MSG', label: 'Message' }, { id: 'CLOCK', label: 'Time of day' }] },
				{
					type: 'dropdown',
					id: 'dir',
					label: 'Direction',
					default: 'UP',
					choices: [
						{ id: 'LEFT', label: 'Left' },
						{ id: 'RIGHT', label: 'Right' },
						{ id: 'UP', label: 'Up' },
						{ id: 'DOWN', label: 'Down' },
					],
				},
				{ type: 'number', id: 'step', label: 'Step (% of screen)', default: 1, min: 0.1, max: 50, step: 0.1 },
			],
			callback: (a) => self.send(`NUDGE ${a.options.what} ${a.options.dir} ${Number(a.options.step) || 1}`),
		},
		msg_size: {
			name: 'Message zoom',
			options: [
				{
					type: 'dropdown',
					id: 'how',
					label: 'Change',
					default: 'up',
					choices: [
						{ id: 'up', label: 'Bigger' },
						{ id: 'down', label: 'Smaller' },
						{ id: 'set', label: 'Set to' },
					],
				},
				{ type: 'number', id: 'v', label: 'Percent (step or value)', default: 10, min: 1, max: 200 },
			],
			callback: (a) => {
				const v = Number(a.options.v) || 10
				if (a.options.how === 'set') self.send('MSGSIZE ' + v)
				else self.send('MSGSIZE ' + (a.options.how === 'up' ? '+' : '-') + v)
			},
		},
		clock_size: {
			name: 'Time of day zoom',
			options: [
				{
					type: 'dropdown',
					id: 'how',
					label: 'Change',
					default: 'up',
					choices: [
						{ id: 'up', label: 'Bigger' },
						{ id: 'down', label: 'Smaller' },
						{ id: 'set', label: 'Set to' },
					],
				},
				{ type: 'number', id: 'v', label: 'Percent (step or value)', default: 20, min: 1, max: 400 },
			],
			callback: (a) => {
				const v = Number(a.options.v) || 20
				if (a.options.how === 'set') self.send('CLOCKSIZE ' + v)
				else self.send('CLOCKSIZE ' + (a.options.how === 'up' ? '+' : '-') + v)
			},
		},
		clock_color: {
			name: 'Time of day colour',
			options: [{ type: 'colorpicker', id: 'c', label: 'Colour', default: 0xbfbfbf }],
			callback: (a) => self.send('CLOCKCOLOR #' + (Number(a.options.c) >>> 0).toString(16).padStart(6, '0').slice(-6)),
		},
		layout_reset: simple('Reset position and zoom (time, message, time of day)', 'LAYOUT RESET'),
		time_format: {
			name: 'Time format',
			options: [
				{
					type: 'dropdown',
					id: 'f',
					label: 'Format',
					default: 'HMS',
					choices: [
						{ id: 'HMS', label: 'HH:MM:SS' },
						{ id: 'AUTO', label: 'MM:SS when under an hour' },
						{ id: 'MS', label: 'Always MM:SS (90:00)' },
					],
				},
			],
			callback: (a) => self.send('FORMAT ' + a.options.f),
		},
		transparent: {
			name: 'Transparent background (web view / browser inputs)',
			options: [{ type: 'dropdown', id: 'v', label: 'Transparent', default: 'TOGGLE', choices: onOff }],
			callback: (a) => self.send('TRANSPARENT ' + a.options.v),
		},
		threshold: {
			name: 'Set warning threshold',
			options: [{ type: 'textinput', id: 'time', label: 'Warning colour at (hh:mm:ss)', default: '00:01:00', useVariables: true }],
			callback: async (a) => self.send('THRESHOLD ' + (await self.parseVariablesInString(a.options.time))),
		},
		autoclear: {
			name: 'Set message auto-clear time',
			options: [{ type: 'number', id: 'v', label: 'Seconds (0 = never)', default: 10, min: 0, max: 3600 }],
			callback: (a) => self.send('AUTOCLEAR ' + a.options.v),
		},
		display: {
			name: 'Choose output display',
			options: [
				{ type: 'textinput', id: 'v', label: 'AUTO, or display number (1 = main screen)', default: 'AUTO' },
			],
			callback: (a) => self.send('DISPLAY ' + a.options.v),
		},
		custom: {
			name: 'Custom command',
			options: [
				{
					type: 'textinput',
					id: 'cmd',
					label: 'Command (see the module help)',
					default: 'JOG +00:05:00',
					useVariables: true,
				},
			],
			callback: async (a) => self.send(await self.parseVariablesInString(a.options.cmd)),
		},
	}
}
