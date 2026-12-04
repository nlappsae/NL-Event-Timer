# Changelog

## 0.6.1
- Time of day on the output: colour, size and position (Position panel, Settings → Colours,
  `CLOCKPOS`, `CLOCKSIZE`, `CLOCKCOLOR`, `NUDGE CLOCK`).
- Click the web view address in the control window to copy it; Settings lists the web view and
  control page addresses with Copy buttons.
- Companion module 0.6.1: time-of-day buttons on the Position page.

## 0.6
- Position and size: move the time and the message left/right and up/down on the output and
  zoom each one, from a new panel with a live preview. The time zooms up to 200%.
- Time format: HH:MM:SS, MM:SS when under an hour, or always MM:SS (90:00).
- Transparent background for the output page, for browser inputs in vMix, OBS and similar.
- New commands: `TIMEPOS`, `MSGPOS`, `NUDGE`, `MSGSIZE`, `LAYOUT RESET`, `FORMAT`, `TRANSPARENT`.
- Companion module 0.6: Position buttons, time format and transparent buttons, new variables and
  feedback.

## 0.5.2
- New Companion module: no blank buttons, the most-used buttons first, colour-coded, and feedback
  for over time, negative count, the running preset and the message on screen.

## 0.5.1
- Jog has two rows: −1 s, −5 s, +5 s, +1 s and −1 min, −5 min, +5 min, +1 min.
- Left/Right arrow keys jog 5 seconds (Up/Down still 1 minute).

## 0.5
- Over time panel in the control window, always shown: how long the speaker has gone past zero.
- Optional negative count after zero (Settings → Timer).
- At zero, Space pauses and resumes the over-time count; the + jog buttons give fresh time.
- Over time survives a restart.
- Companion: `NEGATIVE ON / OFF / TOGGLE`.

## 0.4.3
- Fixed: a message sent at zero showed the zero time behind it.

## 0.4.2
- The current time and "Ends at" follow the time zone Windows shows.

## 0.4.1
- More saturated green (#25D366).

## 0.4
- Current time of day in the control window.
- JPG or PNG background picture for the output, with fill/fit and darkening.
- About box.

## 0.3.1
- Digits no longer shift sideways as the time counts down.

## 0.3
- Renamed from NL TIMER to NL Event Timer (settings carry over).
- The control window scales to fit any screen, including 1080p.

## 0.2
- Stability: stays awake, screens recover by themselves, the countdown survives a crash or power
  cut, a watchdog process restarts the app, network problems cannot affect the timer.
- Seven-segment digits drawn as shapes instead of a font.
- New quick messages and the ring icon.

## 0.1
- First version: countdown with presets, jog, warning and zero colours, messages, quick messages,
  display selection, keyboard shortcuts, web view, HTTP API and Companion control.
