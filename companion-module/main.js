import { InstanceBase, InstanceStatus, Regex, TCPHelper, runEntrypoint } from '@companion-module/base'
import { getActions } from './actions.js'
import { getFeedbacks } from './feedbacks.js'
import { getPresets } from './presets.js'
import { getVariables, variableValues } from './variables.js'

class NLTimerInstance extends InstanceBase {
	constructor(internal) {
		super(internal)
		this.state = null
		this.socket = undefined
		this.buffer = ''
	}

	async init(config) {
		this.config = config
		this.setActionDefinitions(getActions(this))
		this.setFeedbackDefinitions(getFeedbacks(this))
		this.setVariableDefinitions(getVariables())
		this.setPresetDefinitions(getPresets())
		this.connect()
		// Keeps the "flash at zero" feedback blinking between state updates.
		this.blink = setInterval(() => {
			if (this.state && this.state.phase === 'zero') this.checkFeedbacks('timer_colour')
		}, 250)
	}

	async destroy() {
		if (this.blink) clearInterval(this.blink)
		if (this.socket) {
			this.socket.destroy()
			delete this.socket
		}
	}

	async configUpdated(config) {
		this.config = config
		this.connect()
	}

	getConfigFields() {
		return [
			{
				type: 'static-text',
				id: 'info',
				width: 12,
				label: 'NL Event Timer',
				value:
					'Enter the IP address of the computer running NL Event Timer (shown in NL Event Timer under Settings → Remote control). Use 127.0.0.1 if Companion runs on the same computer.',
			},
			{
				type: 'textinput',
				id: 'host',
				label: 'NL Event Timer IP address',
				width: 8,
				default: '127.0.0.1',
				regex: Regex.IP,
			},
			{
				type: 'number',
				id: 'port',
				label: 'TCP port',
				width: 4,
				default: 6100,
				min: 1,
				max: 65535,
			},
		]
	}

	connect() {
		if (this.socket) {
			this.socket.destroy()
			delete this.socket
		}
		this.state = null
		this.buffer = ''
		const host = (this.config.host || '').trim()
		const port = Number(this.config.port) || 6100
		if (!host) {
			this.updateStatus(InstanceStatus.BadConfig, 'Enter the NL Event Timer IP address')
			return
		}
		this.updateStatus(InstanceStatus.Connecting)
		this.socket = new TCPHelper(host, port, { reconnect: true, reconnect_interval: 2000 })
		this.socket.on('status_change', (status, message) => this.updateStatus(status, message))
		this.socket.on('error', (err) => {
			this.updateStatus(InstanceStatus.ConnectionFailure, err.message)
			this.log('debug', 'Network error: ' + err.message)
		})
		this.socket.on('connect', () => {
			this.updateStatus(InstanceStatus.Ok)
			this.buffer = ''
		})
		this.socket.on('data', (chunk) => {
			this.buffer += chunk.toString('utf8')
			let i
			while ((i = this.buffer.indexOf('\n')) !== -1) {
				const line = this.buffer.slice(0, i).replace(/\r$/, '')
				this.buffer = this.buffer.slice(i + 1)
				this.handleLine(line)
			}
			if (this.buffer.length > 1e6) this.buffer = ''
		})
	}

	handleLine(line) {
		if (line.startsWith('STATE ')) {
			try {
				const s = JSON.parse(line.slice(6))
				const prev = this.state
				this.state = s
				this.setVariableValues(variableValues(s, prev))
				this.checkFeedbacks()
			} catch (e) {
				this.log('debug', 'Bad state line: ' + e.message)
			}
		} else if (line.startsWith('ERR ')) {
			this.log('warn', 'NL Event Timer: ' + line.slice(4))
		}
	}

	// noteMessage records a message change straight away (text, or null for
	// cleared), so a quick second button press sees it before NL Event
	// Timer's next state update arrives.
	noteMessage(text) {
		if (!this.state) return
		if (text === null) this.state.messageActive = false
		else {
			this.state.message = text
			this.state.messageActive = true
		}
		this.checkFeedbacks('message_active', 'message_is', 'quick_showing')
	}

	send(cmd) {
		cmd = String(cmd).replace(/[\r\n]+/g, ' ').trim()
		if (!cmd) return
		if (this.socket && this.socket.isConnected) {
			this.socket.send(cmd + '\r\n').catch((e) => this.log('debug', 'Send failed: ' + e.message))
		} else {
			this.log('debug', 'Not connected, dropped: ' + cmd)
		}
	}
}

runEntrypoint(NLTimerInstance, [])
