# CalcMark for Obsidian

Live [CalcMark](https://calcmark.org) results beside the ```` ```cm ```` fences of a note.

- Fences are evaluated top to bottom in one shared scope: a fence sees every name defined in the fences above it.
- CalcMark settings (`globals`, `exchange`, `scale`, ...) go under the note's `calcmark:` frontmatter key.
- Definitions, variables, functions and keywords are colored. Settings → CalcMark changes each color or turns it off.
- Nothing is written into the note. Results show in Reading view and Live Preview.
- The CalcMark engine runs inside the plugin (WebAssembly); no `cm` binary or network is needed.

## Install

Download [calcmark-obsidian.zip](https://github.com/CalcMark/go-calcmark/releases/latest/download/calcmark-obsidian.zip) from the latest go-calcmark release, unzip it into `<vault>/.obsidian/plugins/`, then turn on **CalcMark** under Settings → Community plugins. The step-by-step guide is at [calcmark.org/docs/plugins](https://calcmark.org/docs/plugins/#obsidian).

## Example

````markdown
---
calcmark:
  globals:
    nights: 4
---

```cm
hotel = $180
stay = hotel * @globals.nights
```

Food is extra.

```cm
total = stay + $300
```
````

The first fence shows `$180.00` and `$720.00`; the second shows `$1,020.00`.

## Develop

```bash
npm ci
npm test        # builds the WebAssembly engine (needs Go), then runs the tests
npm run build   # writes main.js
```

The engine is `cmd/calcmark-wasm` in this repository, built with `GOOS=js GOARCH=wasm`. Every go-calcmark release (`v*` tag) builds the plugin, tests it in the real Obsidian app, and attaches `calcmark-obsidian.zip` and the three loose files to the release, with `manifest.json`'s version set to the release's (`npm run package -- vX.Y.Z`). The version in this directory's `manifest.json` is only used for local builds.

## Tests

- `npm test`: unit tests against a fake Obsidian API and the real WebAssembly engine.
- `npm run build && xvfb-run -a npm run test:obsidian`: the built plugin inside the real Obsidian desktop app (Linux; downloads Obsidian into `e2e/.cache` the first time). `e2e/install.e2e.mjs` follows the install guide with the release zip; `e2e/plugin.e2e.mjs` checks results in Reading view and Live Preview, later fences following an edit, autocomplete, error underlines with hover, the settings form, and the colors and their settings. A failed wait saves a screenshot to `e2e/.cache/failures/`. CI runs both on every pull request.
- `npm run build && xvfb-run -a npm run docs:screenshots`: retakes the screenshots on calcmark.org's Plugins page from the real app, following the install guide, into `site/static/images/obsidian/`.
