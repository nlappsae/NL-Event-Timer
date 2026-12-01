# Contributing

Bug reports, ideas and pull requests are welcome.

## Reporting a bug

Open an [issue](https://github.com/nlappsae/nl-event-timer/issues) with:

- your Windows version and the NL Event Timer version (About box),
- what you did, what you expected and what happened,
- `NL Event Timer log.txt` (and `NL Event Timer crash.txt` if there is one) from the exe's folder.

## Changing the code

1. Build and test: `cd app && ./build.sh` (Go 1.24+; works on Linux, macOS or Windows with Git Bash).
   It runs `go test` first. The engine, server and settings code also build and test on non-Windows
   systems, so most changes can be tested anywhere.
2. Keep changes focused, and say in the pull request how you tested them, ideally on Windows with
   an extended display.
3. Stability comes first: the timer must keep counting whatever else fails.

By contributing you agree that your contribution is released under the [MIT licence](LICENSE).

AI-assisted contributions are welcome. This project itself was written with Claude; see the
[disclaimer](DISCLAIMER.md).
