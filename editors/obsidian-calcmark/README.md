# CalcMark for Obsidian

Live [CalcMark](https://calcmark.org) results beside the ```` ```cm ```` fences of a note.

- Fences are evaluated top to bottom in one shared scope: a fence sees every name defined in the fences above it.
- CalcMark settings (`globals`, `exchange`, `scale`, ...) go under the note's `calcmark:` frontmatter key.
- Nothing is written into the note. Results show in Reading view and Live Preview.
- The CalcMark engine runs inside the plugin (WebAssembly); no `cm` binary or network is needed.

## Install

Download `main.js`, `manifest.json` and `styles.css` from the latest `obsidian-v*` release of [go-calcmark](https://github.com/CalcMark/go-calcmark/releases), put them in `<vault>/.obsidian/plugins/calcmark/`, then turn on **CalcMark** under Settings → Community plugins.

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

The engine is `cmd/calcmark-wasm` in this repository, built with `GOOS=js GOARCH=wasm`. A release is made by running the **Obsidian Plugin Release** workflow, which tags `obsidian-v<version>` from `manifest.json`.
