## NL Event Timer

Controls **NL Event Timer**, the event countdown timer for Windows, over the network.

### Setup

1. Start NL Event Timer on the show computer. Allow it through Windows Firewall when asked (private networks).
2. In Companion, add a **NL Event Timer** connection.
3. Enter the IP address of the NL Event Timer computer (shown in NL Event Timer under **Settings → Remote control**). Use `127.0.0.1` if Companion runs on the same computer.
4. Leave the TCP port at **6100** unless you changed it in NL Event Timer.

The connection turns green when connected. NL Event Timer shows **Companion connected** in its title bar.

### Presets

Ready-made buttons, in the order Companion lists them. Colours: green = start, amber = pause, red = reset / clear / over time, blue = presets and output (bright blue = active), dark green / dark red = add / remove time.

1. **Timer**: Start/Pause showing the live time (changes to PAUSE, RESUME and PAUSE OVER as needed), Start, Pause, Reset, Time left, Over time (turns red when the speaker is over), Count into negative on/off.
2. **Presets**: load presets 1–9 (bright blue when loaded), and GO 1–9 to load and start (green while running).
3. **Jog**: −1 s, −5 s, +5 s, +1 s, −1 min, −5 min, +5 min, +1 min.
4. **Messages**: F1–F8 quick messages (red while on screen), Clear (shows the seconds until it clears), Wrap-up on/off, 5 and 1 minutes left.
5. **Output**: Timer / Clock / Black, progress bar, time of day, time size.
6. **Set duration**: 1 to 90 minutes.
7. **Status**: large time, hours/minutes/seconds, state, elapsed, duration, ends at, time of day, percent left.

### Variables

`remaining`, `remaining_short`, `remaining_hh`, `remaining_mm`, `remaining_ss`, `remaining_seconds`, `elapsed`, `duration`, `ends_at`, `state`, `phase`, `progress`, `mode`, `clock`, `message`, `message_active`, `message_left`, `preset`, `time_size`, `threshold`, `overrun`, `overrun_seconds`, `over`, `negative`, `version`, `preset_1`–`preset_9`, `quick_1`–`quick_8`.

### Custom command

The **Custom command** action sends any NL Event Timer command, one per line:

| Command | What it does |
| --- | --- |
| `START`, `PAUSE`, `TOGGLE`, `RESET` | Timer control |
| `SET 00:15:00` | Load a duration and reset (also `15m`, `90s`, `mm:ss`) |
| `PRESET 3` / `PRESETGO 3` | Load preset 3 / load it and start |
| `JOG +60`, `JOG -00:00:10` | Add or remove time |
| `MSG text`, `QUICKMSG 2`, `CLEAR` | Messages |
| `MODE TIMER`, `MODE CLOCK`, `MODE BLACK` | Output mode |
| `PROGRESS ON/OFF/TOGGLE` | Progress bar |
| `CLOCKDISPLAY ON/OFF/TOGGLE` | Time of day on the output |
| `SIZE 80`, `SIZE +5` | Output time size |
| `THRESHOLD 00:02:00` | Warning threshold |
| `COLOR WARNING #FF9F1C` | Colours: `NORMAL`, `WARNING`, `ZERO`, `BACKGROUND` |
| `AUTOCLEAR 10` | Message auto-clear time in seconds |
| `NEGATIVE ON/OFF/TOGGLE` | Count into negative after zero |
| `TAKEOVER ON/OFF` | Message fills the screen at zero |
| `DISPLAY AUTO`, `DISPLAY 2` | Output display |
