<p align="center">
  <img src="docs/images/icon-256.png" width="96" alt="NL Event Timer icon">
</p>

<h1 align="center">NL Event Timer</h1>

<p align="center">
  A free, open-source countdown timer for events, conferences and stages, for Windows 10 and 11.<br>
  Control it on your laptop screen, show the countdown full screen on the stage display.
</p>

<p align="center">
  <a href="https://nlappsae.github.io/NL-Event-Timer/">Website</a> ·
  <a href="https://nlappsae.github.io/NL-Event-Timer/download/NL-Event-Timer-v0.6.1-win64.zip">Download v0.6.1 (Windows x64)</a> ·
  <a href="DISCLAIMER.md">Disclaimer</a> ·
  <a href="LICENSE">MIT licence</a>
</p>

> **100% created with Claude.** Every line of code, the Companion module, the website and these
> documents were made by [Claude](https://claude.ai), Anthropic's AI model, directed and tested by
> Neville Lobo. No code was written by hand. Read the [disclaimer](DISCLAIMER.md).

![Stage display counting down](docs/images/output-running.png)

![Control window](docs/images/control.png)

## Features

- **Big seven-segment countdown** (hh:mm:ss) full screen on the extended display, with a progress bar.
- **Green → orange → red.** Orange under an adjustable warning threshold (default 1:00), blinking red at zero. All colours adjustable.
- **Over time panel**, always visible to the operator, showing how far the speaker has gone past zero. Optional **negative count** on the stage display (`-00:01:23`).
- **Messages to the speaker** in the bottom 43% of the screen, blinking red and auto-fitted. They clear after 10 s (adjustable) or at once. At zero, a message fills the whole screen.
- **Eight quick messages** on F1–F8: TIME UP, PLEASE WRAP UP, PLEASE SPEAK LOUDER, NO Q&A, PLEASE TAKE MORE Qs, PLEASE END THE SESSION, PLEASE ANNOUNCE THE BREAK, PLEASE ANNOUNCE THE NEXT SESSION. All editable.
- **Nine presets** and a **two-row jog**: ±1 s, ±5 s, ±1 min, ±5 min.
- **Position and zoom**: move the time, the message and the time of day anywhere on the output and zoom each one, with a live preview. The time of day's colour is adjustable too.
- **Time format**: HH:MM:SS, MM:SS when under an hour, or always MM:SS (90:00).
- **Output modes**: timer, time of day, or black. Optional time of day under the timer.
- **Transparent background** for the web view, to use it as a browser input in vMix, OBS and similar.
- **Background picture** (JPG/PNG) for the stage display, with fill/fit and darkening.
- **Picks the display for you**: with one extended display it is chosen automatically; with more, choose from a dropdown.
- **Keyboard shortcuts** for everything important.
- **Remote control**: [Bitfocus Companion](https://bitfocus.io/companion) module with 70+ colour-coded presets and feedback, a browser control page, a read-only web view for extra screens, and a simple HTTP and TCP API.
- **Built for live shows**: survives a crash or power cut and resumes with the correct time, restarts itself, recovers frozen screens, keeps Windows awake, ignores network problems.
- **Portable**: one exe, no installer. Settings are kept next to the exe.

| | |
| --- | --- |
| ![Warning colour with a message](docs/images/output-warning-message.png) | ![Message fills the screen at zero](docs/images/output-takeover.png) |
| Under the threshold the time turns orange. Messages blink in the lower part of the screen. | At zero, a message takes over the whole screen. |
| ![Negative count](docs/images/output-negative.png) | ![Background picture](docs/images/output-background.jpg) |
| Optional negative count after zero. | Your own background picture, darkened for contrast. |

## Download and run

1. Download **[NL-Event-Timer-v0.6.1-win64.zip](https://nlappsae.github.io/NL-Event-Timer/download/NL-Event-Timer-v0.6.1-win64.zip)** and unzip it anywhere (a USB stick is fine).
2. Double-click **NL Event Timer.exe**. There is no installer.
3. The exe is not code-signed, so Windows may show "Windows protected your PC". Click **More info** → **Run anyway**.
4. Allow it through Windows Firewall on private networks if you want to use Companion or the web pages.

Needs Windows 10 or 11 (64-bit) and the Microsoft Edge WebView2 Runtime, which is built into
Windows 11 and nearly all Windows 10 PCs. If it is missing, the app says so and opens the download page.

Checksums are in [`docs/download/SHA256SUMS.txt`](docs/download/SHA256SUMS.txt). The full user manual
is [`app/README.txt`](app/README.txt), also included in the zip.

### Displays

Set Windows to **Extend these displays** (Win+P → Extend). The control window opens on the main
screen and the countdown goes full screen on the extended display. Press Esc on the output to bring
the control window back to the front. Without an extended display, the output opens in a window.

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| Space | Start / pause (at zero: pause / resume the over-time count) |
| R | Reset |
| 1 – 9 | Load preset 1 – 9 |
| ← / → | Jog −5 s / +5 s |
| ↑ / ↓ | Jog +1 min / −1 min |
| F1 – F8 | Send a quick message |
| Enter | Send the typed message |
| Esc | Clear the message now |

## Bitfocus Companion

Import the package for your Companion version from the
[downloads](https://nlappsae.github.io/NL-Event-Timer/#download) (also in the zip):
`nltimer-0.6.1-companion4.tgz` for Companion 4.x, `nltimer-0.6.1-companion3.tgz` for 3.4 – 3.5.
In Companion: **Modules → Import module package**, then add an **NL Event Timer** connection with the
timer computer's IP address and port 6100.

The presets are grouped as Timer, Presets, Jog, Messages, Output, Position, Set duration and Status, and use
colour and feedback to show what is running. Source and details: [`companion-module/`](companion-module/).

![Position and size](docs/images/position.png)

![Settings](docs/images/settings.png)

## Web pages and API

From any device on the same network (replace `<IP>` with the timer computer's address):

| Address | What it is |
| --- | --- |
| `http://<IP>:8181/` | Read-only copy of the stage display, for extra screens, tablets and phones, or a browser input in vMix / OBS (turn on Transparent background to key it over video) |
| `http://<IP>:8181/control` | Browser control page |
| `http://<IP>:8181/api/toggle` | Start / pause |
| `http://<IP>:8181/api/preset/3` | Load preset 3 |
| `http://<IP>:8181/api/jog/+60` | Add 60 seconds |
| `http://<IP>:8181/api/msg?text=WRAP%20UP` | Show a message |
| `http://<IP>:8181/api/clear` | Clear the message |
| `http://<IP>:8181/api/state` | Current state as JSON |

TCP port 6100 takes one command per line (`START`, `PAUSE`, `TOGGLE`, `RESET`, `SET 00:15:00`,
`PRESET 3`, `JOG +60`, `MSG text`, `QUICKMSG 2`, `CLEAR`, `MODE CLOCK`, `NEGATIVE ON`, `TIMEPOS 0 -10`, `CLOCKCOLOR #FFCC00`, `FORMAT MS`, `TRANSPARENT ON` …) and sends a
`STATE {json}` line whenever something changes. The full list is in
[`companion-module/companion/HELP.md`](companion-module/companion/HELP.md).

There is no password. Use the timer on a show network you trust.

## Build from source

Needs [Go](https://go.dev/dl/) 1.24 or newer. All Go dependencies are vendored in `app/third_party/`,
so the build works offline. It cross-compiles from Linux, macOS or Windows (Git Bash):

```sh
cd app
./build.sh          # runs the tests, then writes "dist/NL Event Timer.exe"
```

The Companion module builds with Node.js 18+: `cd companion-module && npm install && npm run package`.

## Project layout

```
app/                    Windows app (Go)
  app_windows.go        windows, displays, WebView2 hosting
  engine.go             countdown, presets, messages, over time
  server.go             TCP 6100 and HTTP 8181
  settings.go           settings with backup and safe saving
  runstate.go           crash recovery of the running countdown
  supervisor*.go        watchdog process that restarts the app
  web/                  control.html, display.html, seg.js (seven-segment digits)
  assets/icon/          icon artwork
  tools/mkres/          builds the exe's icon, version info and manifest
  third_party/          vendored dependencies
companion-module/       Bitfocus Companion module (JavaScript)
docs/                   website (GitHub Pages) and downloads
```

## Credits

Developed by **Neville Lobo** using **Claude**, with inputs from **Michael Danny Raj**.
Inspired by the layout of the Irisdown Countdown Timer. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for the open-source components used.

## Disclaimer

This software was 100% created with Claude, an AI model by Anthropic. It is provided as is, without
warranty. Test it on your own equipment before every event and keep a backup. NL Event Timer is not
affiliated with Irisdown, Bitfocus, Microsoft or Anthropic. Full text: [DISCLAIMER.md](DISCLAIMER.md).

## Licence

[MIT](LICENSE) © 2026 Neville Lobo. Free to use, change and share, including commercially.
The NL logo in the icon is Neville Lobo's; please don't use it to brand your own products.
