# Disclaimer

## 100% created with Claude

NL Event Timer was created entirely with [Claude](https://claude.ai), Anthropic's AI model.
Every line of code, the Bitfocus Companion module, the timer ring added to the icon, this website,
the README and these documents were made by Claude, in conversation with Neville Lobo, who set the
requirements, tested each build and decided what went in. Michael Danny Raj contributed ideas.

No code was written by hand. The code has been tested automatically (Go unit tests, the Go race
detector and browser tests of the screens) and by people on real Windows machines, but it has not
been independently reviewed or audited. Read the code before you rely on it in a setting where that
matters.

Anthropic did not make, review or endorse this project. "Claude" is a trademark of Anthropic.

## No warranty

The software is provided "as is", without warranty of any kind, as stated in the [MIT licence](LICENSE).
The authors are not liable for any loss or damage from using it, including a timer that stops,
shows the wrong time or fails during an event.

## Test before every show

Run NL Event Timer on the actual show computer and displays before the event: start it, connect the
output display, check the time, the colours, messages and any Companion buttons. Keep a backup
(a second timer, a phone stopwatch, a stage manager) for anything that cannot go wrong.

## Unsigned exe and antivirus

The exe is not code-signed, because a signing certificate costs money every year. So:

- Windows SmartScreen may say "Windows protected your PC". Click **More info**, then **Run anyway**.
- Some antivirus products (Avast CyberCapture, for example) may hold or block a new, unsigned exe.
  Add an exception for it if you trust it.

Only download the exe from this repository or its website, and check it against `SHA256SUMS.txt`.
If you would rather not trust a downloaded exe, build it yourself from the source (see the README).

## Network control

The timer listens on TCP port 6100 (Companion) and HTTP port 8181 (web view, browser control page
and API). There is no password: anyone who can reach those ports can control the timer. Use it on
a show network you trust, and do not expose these ports to the internet.

## Not affiliated

NL Event Timer is an independent project. It is not affiliated with, endorsed by or connected to
Irisdown (whose Countdown Timer inspired its layout), Bitfocus (Companion), Microsoft (Windows,
WebView2) or Anthropic (Claude). All product names and trademarks belong to their owners.

## Icon

The app icon is based on Neville Lobo's NL logo. The code is MIT licensed; please do not use the
NL logo to brand your own products.
