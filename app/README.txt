NL Event Timer v0.6.1 - event countdown timer for Windows 10 and 11
===================================================================

RUNNING IT
- NL Event Timer.exe is portable: copy it anywhere (USB stick is fine) and double-click. No install.
- It needs the Microsoft Edge WebView2 Runtime. This is built into Windows 11 and most
  Windows 10 PCs. If it is missing, NL Event Timer tells you and opens the download page.
- First launch:
  - Windows may show "Windows protected your PC" because the app is not code-signed.
    Click "More info", then "Run anyway".
  - Allow NL Event Timer through Windows Firewall (private networks) so Companion and the
    web view can connect.
- If Microsoft Defender ever removes or blocks the exe, check Windows Security >
  Virus & threat protection > Protection history, and choose Allow / Restore.
- Files NL Event Timer keeps next to the exe:
    NL Event Timer settings.json          your settings
    NL Event Timer settings.backup.json   the previous good settings (used if the main file is damaged)
    NL Event Timer state.json             the running countdown, for recovery (see below)
    NL Event Timer background.jpg/.png    the output background picture, if you chose one
    NL Event Timer log.txt                diagnostic log (never larger than about 1 MB in total)
    NL Event Timer crash.txt              only appears after a serious error
  Send the log (and crash file, if there is one) if something goes wrong.
- If the exe's folder is read-only, these files go to %APPDATA%\NL Event Timer instead.

NEW IN v0.6.1
- Time of day on the output: change its colour, size and position. Use the
  Position... button (Time of day section, with a "Show on the output" switch and
  a colour), or the new "Time of day" colour in Settings > Colours.
- The web view address at the bottom right of the control window copies itself
  when you click it. Settings > Remote control lists the web view and control page
  addresses, each with a Copy button.
- Companion: Time of day buttons on the Position page (module v0.6.1).

NEW IN v0.6
- Position and size: the Position... button (next to Time size) moves the time and
  the message left/right and up/down on the output and zooms each one, with a live
  preview and a sample message. Changes show on the output straight away. Reset
  puts everything back. The time can now be zoomed up to 200%.
- Time format (Settings > Timer): HH:MM:SS, MM:SS when under an hour, or always
  MM:SS (1 h 30 min shows as 90:00).
- Transparent background (Settings > Output background picture): the output page
  has no background colour or picture, so the web view (http://<IP>:8181/) can be
  used as a transparent browser input in vMix, OBS and similar. The app's own
  output window shows black behind the time while this is on.
- Companion: new Position buttons, format and transparent buttons (Companion
  module v0.6).

NEW IN v0.5.2
- New Companion module (v0.5.2): no blank buttons, most-used buttons first,
  colour-coded, with feedback for over time, negative count, the running preset
  and the message on screen. Import the matching .tgz again (see below).

NEW IN v0.5.1
- Jog has two rows: -1 s, -5 s, +5 s, +1 s and -1 min, -5 min, +5 min, +1 min.
  The Left/Right arrow keys now jog 5 seconds (Up/Down still 1 minute).

NEW IN v0.5
- Over time panel (control window, always shown): how long the speaker has gone
  past zero. Grey at 00:00:00, red once they are over.
- Optional negative count: Settings > Timer > "After zero, count into negative".
  The output then shows -00:01:23 and keeps counting, in solid red (no blink, so it
  stays readable). Without it, the output holds at 00:00:00 and blinks red as before.
  Either way the Over time panel keeps counting.
- At zero, Space (or the Start/Pause button) pauses and resumes the over-time count.
- At zero, the + jog buttons give the speaker that much fresh time.
- Over time survives a restart, like the countdown itself.
- Companion: the custom command NEGATIVE ON / OFF / TOGGLE switches the option.

NEW IN v0.4.3
- Fixed: a message sent when the time is up showed the zero time behind it. The
  message now fills the screen on its own again.

NEW IN v0.4.2
- The current time and "Ends at" now follow the time zone Windows itself shows
  (they could be hours off on some computers).

NEW IN v0.4.1
- The time is a more saturated green (WhatsApp green, #25D366). If you had changed
  the green yourself in Settings, your colour is kept.

NEW IN v0.4
- The current time of day is shown at the top of the control window.
- Background picture for the output screen: Settings > Output background picture >
  Choose JPG or PNG. Choose "Fill the screen" or "Show the whole picture", and how
  much to darken it so the time stays easy to read. Pictures larger than 4K are
  scaled down automatically. The picture is saved next to the exe as
  "NL Event Timer background.jpg" (or .png). Black mode hides it.
- About button.

NEW IN v0.3.1
- The time no longer shifts sideways as it counts down: every digit has a fixed
  width, with a "1" centred in its space.

NEW IN v0.3
- Renamed to NL Event Timer. Your settings from NL TIMER carry over automatically.
  If you added an antivirus exception for the old "NL TIMER.exe", add one for the
  new file name too.
- The control window fits any screen: it opens at a size that fits (maximised on
  smaller screens), scales its whole interface to the window, and can be resized
  much smaller than before.

STABILITY (from v0.2)
- Stays awake: while NL Event Timer is open, Windows will not sleep, blank the screens or
  start a screensaver. Closing the laptop lid can still put it to sleep; if that
  happens, the countdown catches up with the real time when it wakes.
- Screens recover by themselves: if the output or control screen crashes or freezes,
  it is reloaded or rebuilt within seconds. The timer keeps counting meanwhile.
- The countdown survives a crash, a power cut or a forced Windows restart: start
  NL Event Timer again and it carries on with the correct time left (or shows zero if the
  time ran out meanwhile). Closing NL Event Timer yourself starts clean next time.
- Restarts itself: NL Event Timer runs as two processes (you will see two "NL Event Timer"
  entries in Task Manager). One only watches the other and restarts it within a
  second if it ever crashes. To run as a single process, start the exe with --single
  (for example from a shortcut: "NL Event Timer.exe" --single).
- A network problem with Companion or a browser can no longer affect the timer or
  other connected devices.
- Runs at slightly raised priority so slides or video on the same computer do not
  make the countdown stutter.

DISPLAYS
- The control window opens on the main screen.
- The output goes full screen on the extended display.
- With exactly one extended display it is chosen automatically. With more, pick one
  in the Display dropdown. Your choice is remembered.
- With no extended display, the output opens in a normal window.
- Set Windows to "Extend these displays" (Win+P > Extend).
- Press Esc on the output screen to bring the control window back to the front.

KEYBOARD SHORTCUTS (control window)
  Space      start / pause (at zero: pause / resume the over-time count)
  R          reset
  1-9        load preset 1-9
  Left/Right jog -5 s / +5 s
  Up/Down    jog +1 min / -1 min
  F1-F8      send quick message
  Enter      send the typed message
  Esc        clear the message now

OUTPUT BEHAVIOUR
- The time shows in green.
- Under the warning threshold (default 1:00) the time turns orange.
- At zero it holds at 00:00:00 and blinks red.
- The threshold and all colours can be changed in Settings.
- Settings > Timer > Time format: HH:MM:SS, MM:SS when under an hour, or always MM:SS.
- The progress bar at the top follows the same colours.
- Messages:
  - They blink red in the bottom 43% of the screen and auto-fit to the space.
  - They clear after 10 s (adjustable), or straight away with Esc / Clear now.
  - When the timer is at zero, a message fills the whole screen. When the message
    clears, the zero display returns.

REMOTE CONTROL
- Bitfocus Companion: TCP port 6100. Install the module in the "Companion module"
  folder; its README.md explains how.
- Web view (read-only output for other screens, tablets, phones): http://<this PC's IP>:8181/
- Browser control page (control from another laptop or tablet): http://<this PC's IP>:8181/control
- HTTP API, for example:
    http://<IP>:8181/api/toggle
    http://<IP>:8181/api/preset/3
    http://<IP>:8181/api/jog/+60
    http://<IP>:8181/api/msg?text=WRAP%20UP
    http://<IP>:8181/api/clear
    http://<IP>:8181/api/state   (JSON)
- Anyone on the same network can control the timer through these ports. Use it on a
  show network you trust.

