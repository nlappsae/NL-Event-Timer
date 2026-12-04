# NL Event Timer – Bitfocus Companion module (v0.6.1)

Actions, feedbacks, variables and more than 70 ready-made, colour-coded button presets for
[NL Event Timer](https://github.com/nlappsae/NL-Event-Timer). See `companion/HELP.md` for setup,
the preset list and the full command list.

## Install the ready-made package

Download the package for your Companion version from the
[downloads](https://nlappsae.github.io/NL-Event-Timer/#download) (also inside the app's zip, in the
`Companion module` folder):

| Companion | Package |
| --- | --- |
| 4.x | `nltimer-0.6.1-companion4.tgz` |
| 3.4 – 3.5 | `nltimer-0.6.1-companion3.tgz` |

In Companion open **Modules** → **Import module package**, choose the `.tgz`, then add an
**NL Event Timer** connection and enter the IP address of the timer computer (port 6100).

## Build from source

Needs Node.js 18 or newer.

```
cd companion-module
npm install
npm run package
```

This creates `nltimer-0.6.1.tgz` using `@companion-module/base` ~1.10 (runs on Companion 3.4 and
later). The Companion 4 package is the same source built against `@companion-module/base` 1.12 with
`"type": "node22"` in `companion/manifest.json`.

## Licence

MIT, like the rest of the project. See [LICENSE](../LICENSE) and [DISCLAIMER](../DISCLAIMER.md).
