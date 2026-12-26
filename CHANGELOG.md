# Changelog

All notable changes to `go-calcmark` are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The v1.x history lives in the git log (`git log v1.0.0..v1.14.0`) and was
not previously captured here. This file starts at the v2.0 cycle and will
track every release going forward.

## [Unreleased]

### Added

- **`cm eval --set` and `--get`.** `cm eval trip.cm --set nights=6 --get
  total` tries another value without changing the file and prints only the
  answer. `cm eval` also reads the `cm` fences of a `.md` file, and in a
  terminal it shows each value's name beside it. Piped output is unchanged;
  `--names` adds the names there.

- **`cm check`** lists the problems in any number of `.cm` and `.md` files,
  as text or JSON with suggested fixes, and exits 1 on an error.

- **`cm fmt`** tidies the spacing of calculations. It never touches prose or
  changes a result.

- **`cm mcp`**, a Model Context Protocol server, lets AI agents calculate,
  check, format and look up the language. It works only on the text it is
  sent.

- **JSON for `cm help` and `cm version`** with `--format json`.

- **Try other numbers in the editor.** Ctrl+U highlights a number; the arrow
  keys change it while every result follows, and Esc puts it back.

- **Get around in the editor.** Ctrl+F finds text, Ctrl+L goes to a line, and
  F12 or Ctrl+] goes to where a name is defined and back. A click places the
  cursor, a drag selects, and a double click selects a word.

- **One key fixes a slip in the editor.** Ctrl+R takes the fix suggested for
  the line, such as `nights` for `night`.

- **The editor never loses a version of your file.** It shows changes that
  another program makes, asks before a save would overwrite one, replaces
  the file in one step, and offers to restore unsaved text after a crash.

- **Colors in Obsidian.** The plugin tints a name where it is defined and
  colors names, functions and keywords in cm fences, in Reading view and
  while you edit. Settings → CalcMark picks a color for each, turns it off,
  or goes back to the default. Also fixed: tooltips were unreadable in dark
  themes, and a function's signature kept showing after its closing
  parenthesis.

- **Colors in Hugo fences.** The `hugo-calcmark` module tints a name where
  it is defined and colors names, functions and keywords in the lines, as
  calcmark.app does. Each has a CSS variable and a class; `<code>` now holds
  `span`s with the new classes `calcmark-definition`, `calcmark-variable`,
  `calcmark-function` and `calcmark-keyword`. The pieces come from the new
  `tokens` in `cm fences` output and `calcmark.Fence`, made by the new
  package `spec/highlight`. Results from an older `cm` still show, in one
  color.

- **`@name` is short for `@globals.name`.** `x = 100 * @tax_rate` reads the
  frontmatter global `tax_rate`, and so does `{{@tax_rate}}` in prose.
  `@globals.tax_rate` still works. A line that starts with a mention
  (`@sam thanks`) is now text instead of an error, a mistyped global says
  what it was close to, and the language server suggests the short form
  (#250).

- **calcmark.org: Report a Bug.** A page on filing bugs and feature
  requests, linked from the top menu and the footer, and GitHub issue
  forms for both. The Plugins page now has a screenshot for every Obsidian
  install step, taken from the real app by `npm run docs:screenshots`.

- **Suggestions inside frontmatter settings.** After `volume:` the language
  server offers `us` and `imperial` with what each means, and the same for
  every entry of `measurement:`, `scale:` and `convert_to:`. Settings that
  are already there aren't offered again.

- **`Evaluator.EvaluateContext` and `Interpreter.EvalContext`.** Go programs
  can stop an evaluation with a `context.Context`. `Evaluate` and `Eval` are
  unchanged. The language server uses it, so its one-second limit now stops
  a slow document partway instead of only being checked before it starts
  (#257).

### Changed

- **Ctrl+F in the editor finds text.** Insert Frontmatter, which had that key,
  is now Ctrl+B.

- **Limits on runaway calculations.** `^` takes exponents from -1000 to 1000,
  and a power with more than 10,000 digits before the decimal point is an
  error. `compound` rejects a negative period count, which used to skip the
  10,000-period limit. A number longer than 100 characters is an error on
  its own line, and so is a name longer than 256, which used to leave its
  line without a result or a reason (#257).

- **`missing as precise` is caught before it runs**, with the same undefined
  variable message as `as napkin` and `in kg` (#257).

- **The Hugo module has a quieter look and fixed HTML.** Dotted leaders join
  each line to its result, results line up on the right, and colors follow
  the page's light or dark theme. Fences are now `div`s, not a `<table>`, so
  a theme's table borders no longer show. Every existing class name is kept,
  but a site rule that targets `table`, `tr` or `td` inside `calcmark-fence`
  needs to use the classes instead. The styles are now
  a Hugo asset, `assets/css/calcmark.css`, which a site can replace, bundle
  or link from its `<head>`. calcmark.org/docs/hugo lists the classes and
  the new `--calcmark-*` CSS variables.
- **`in` and `to` convert the whole sum, as `as` already did.**
  `1 km + 500 m in m` used to show 1.5 km, because only the 500 m was
  converted; it now shows 1,500 m. Existing documents with a conversion at
  the end of a sum can show a new result, or a new error where the sum
  can't be converted (`today + 2 weeks in days`). Use parentheses to
  convert one part: `1 km + (500 m in cm)` (#245).
- **`as` takes everything `in` does:** rates (`10 km/hour as m/s`),
  two-word units (`10 km as nautical miles`), and more sum after it
  (`10 USD as GBP + 1 GBP`) (#245).
- **Different currencies add up when the line names one.**
  `$100 + €50 as USD` is $155.00, the same with `in` and `to`, and in any
  order. Each amount is converted, then added (#245).
- **An empty frontmatter entry counts as not set.** `volume:` with no value
  used to stop the whole document. It now uses the default, and the language
  server warns on that line once the cursor leaves it (#238).
- **Wrong frontmatter entries are reported where they are.** Every wrong
  entry is listed, with its line and what to type instead, and the language
  server underlines the entry itself instead of line 1 (#238).

### Fixed

- **A quantity divided by zero is an error, not a crash.** `5 kg / 0` and
  `100 MB/s / 0 MB/s` stopped `cm` with a stack trace. The line now says
  "division by zero", and the other lines keep their results (#278).

- **Every result has the size limit that powers have.** A value with more than
  10,000 digits before the decimal point is an error on its line, and digits
  after the point are rounded at the 10,000th. Results past that took a very
  long time to print, and a number too large to store stopped `cm` with a
  stack trace. `sqrt` and `as napkin` now answer numbers past 1.8e308, and
  `capacity`, `read` and `transfer_time` refuse them with an error (#282).

- `cm fmt`, and the `check` and `format` tools of `cm mcp`, stop at a time
  limit.

- **Long runs of calculations have results.** The limit of 10,000 tokens now
  counts for each line. It counted for every line up to the next blank one, so
  about 1,650 simple lines in a row got no results (#285).

- JSON output leaves out `numeric_value` for a value past about 1.8e308, and
  keeps the text. Such a value made the whole output fail, in `cm mcp` too
  (#285).

- In the editor, selecting part of a line that wraps highlights the text that
  is selected, and typing after Shift+arrow there and back no longer replaces
  the characters just typed.
- In the editor, undo after pasting several lines or deleting the first line
  brings back exactly what was there; it could mix up the lines. Deleting a
  selection that runs out of the frontmatter, or pausing after typing
  `10 kg / 0`, no longer closes the editor.
- `cm evla budget.cm` says the command is unknown and suggests `cm eval
  budget.cm`. Opening the editor without a terminal points to `cm eval`
  instead of hanging. `cm help frontmatter` lists every key, including
  `measurement`, the fiscal settings and `mode`.

- **Editor colors and suggestions after `€` or an accent.** On a line with a
  non-ASCII character, such as `café = €5 in USD`, the language server's
  semantic colors were shifted left, and typing a unit after `in` or `as`
  didn't bring up units.

- **Fractional powers of numbers like `1e6` are right.** `1e6 ^ 0.5` gave
  992.3 and `1e10 ^ 0.5` gave 0. They now give 1,000 and 100,000, the same
  as when the number is written out. Any fractional power of a number with a
  positive exponent was affected, and so were values worked out from one
  (#260).

- **Code blocks in other languages get no CalcMark warnings.** A line such
  as `x = 5 thanks for this` in a ```` ```go ```` block was reported as a
  failed calculation, and made `--strict` fail (#254).

- **"Did you mean" quick fixes work in editors.** The diagnostic's code was
  lost on the way back from the editor, so no fix was offered (#250).

- **calcmark.org on phones.** Docs pages no longer run wider than a phone
  screen (up to 824px on a 390px phone). Wide code blocks and tables now
  scroll on their own, long inline commands wrap, and the home page's
  feature cards and install command fit.

- **Obsidian: `*` in a fence is multiplication.** Obsidian pairs `*` as
  Markdown emphasis even inside code fences, so typing `2 * 3` in a cm
  fence gave `2 * 3*`. Inside cm fences the plugin now inserts `*` as
  typed; prose keeps Obsidian's pairing.
- **calcmark.org: every docs page is in the sidebar.** Plugins, IDE &
  Editor Setup, Hugo Sites, Custom HTML Templates and Contributing were
  live but not linked from the docs menu. A test now fails when a page is
  left out.

- **Obsidian: the engine no longer stops after an error underline.** When
  a note's errors arrived while Obsidian was still applying an edit, the
  editor refused the update and the CalcMark engine stopped, taking
  results and autocomplete with it until Obsidian restarted. Errors are now
  shown just after the edit, and a failure there can't stop the engine.
  Found by the new tests that run the plugin in the real Obsidian app.

- **Obsidian: later fences follow an edit.** Editing a fence now redraws
  every fence of the note on screen, so a later fence no longer shows
  answers worked out from the old text. Source and results also use the
  same font size. Found by running the plugin in Obsidian 1.15.1.

- **Hugo module on phones.** On a narrow column each result now sits under
  its line instead of off the right edge of the page.
- **`cm fences -o` makes its directory.** `-o data/calcmark.json` works on a
  Hugo site that has no `data` directory yet.

### Added

- **The Obsidian plugin ships with every release.** Each go-calcmark
  release attaches `calcmark-obsidian.zip` (and the three plugin files),
  versioned like the release, once the plugin passes its tests in the real
  Obsidian app. The separate `obsidian-v*` releases are gone. A new
  [Plugins](https://calcmark.org/docs/plugins/) page walks through
  installing it, and the Hugo module and code editor setups, step by step.

- **Obsidian: editor help and a settings form** (plugin 0.2.0). Inside cm
  fences the plugin now suggests names, `@globals`, functions and units as
  you type, shows a function's signature, underlines errors and shows
  values on hover, from the language server compiled into the plugin. A
  "CalcMark settings" form (header button or command) edits a note's
  globals, exchange rates and units under `calcmark:`, checking each
  global as you type.
- **`lsp.NewLocal`** runs the language server in process, JSON in and out,
  for editor plugins with no stdio. The WebAssembly engine exposes it as
  `calcmarkLSP(method, params)`. The stdio and WebSocket transports moved
  to a file the WebAssembly build leaves out.

- **Dates the way people write them** (#224). `Jan 3, 2027` and
  `January 3, 2027` take a comma before the year, and a leading weekday
  (`Sun, Jan 3, 2027`, the form CalcMark prints) is accepted and checked:
  `Mon, Jan 3, 2027` is an error that says "Jan 3, 2027 is a Sunday, not a
  Monday". Works in calc lines and in frontmatter globals.

- **A frontmatter global CalcMark can't read is flagged on its own line**
  (#224). `semantic.CheckFrontmatter` checks every `globals` value, and the
  message says what to type: `start_date: CalcMark can't read "3rd of Jan"
  as a value. A date looks like Jan 3, 2027.` `Frontmatter.KeyRanges` has a
  `globals.<name>` entry per global.

- **TUI closes a fence you open.** Pressing Enter at the end of a
  ```` ```cm ```` or ```` ```calcmark ```` line with no closing ```` ``` ````
  adds an empty line and the closer, with the cursor inside. One undo
  removes both.

- **Obsidian plugin.** `editors/obsidian-calcmark` shows results beside each
  cm fence of a note, evaluating the whole note top to bottom with the
  engine compiled to WebAssembly (`cmd/calcmark-wasm`). Nothing is written
  into the note. Releases come from the "Obsidian Plugin Release" workflow.
  The spec/document package now builds for WebAssembly with goldmark, like
  every other build.

- **Results fence by fence.** `calcmark.FenceResults` evaluates a Markdown
  source as an embedded document and returns each ```` ```cm ```` fence with a
  result or error per line, without rewriting the file. `cm fences file.md`
  prints the same as JSON, and `cm fences --hugo content -o data/calcmark.json`
  writes one data file for a Hugo site.

- **Hugo module.** `integrations/hugo-calcmark` renders each cm fence of a
  Hugo page with its results beside it, from the `cm fences --hugo` data, and
  adds a `{{< calcmark "name" >}}` shortcode for values in prose. A fence
  whose data is stale shows as plain code. See calcmark.org/docs/hugo.

- **Switch a document between freeform and embedded source.**
  `calcmark.ToEmbedded` wraps each run of calculation lines in a ```` ```cm ````
  fence; `calcmark.ToFreeform` unwraps them (or keeps them with
  `KeepFences`) and puts prose that would read as a calculation into a
  ```` ```text ```` block. Results stay the same: a test round-trips every
  golden example through both. Other code fences pass through untouched.
  The CLI exposes this as `cm convert --raw` (`--to=md` from a `.cm`,
  `--embedded --to=cm` from a `.md`, plus `--keep-fences`).
  `document.SetMode` sets or removes `calcmark.mode` in the frontmatter.

- **One `calcmark:` key holds every CalcMark setting.** Frontmatter can now
  nest `globals`, `exchange`, `scale`, `convert_to`, `measurement`,
  `fiscal_year_starts`, `calendar_year_offset` and the new `mode` under a
  single top-level `calcmark:` key, so a markdown file's frontmatter can be
  shared with Hugo, Jekyll or Obsidian without name collisions. The old
  top-level form still works; the LSP marks each such key with a
  `frontmatter_legacy_key` hint and a quick fix that moves it, and
  `document.MoveLegacyKeys` does the same for other tools. A key set in both
  places is an error, and an unknown key under `calcmark:` gets a
  `frontmatter_unknown_key` warning. Completion at the top level now offers
  only `calcmark`; inside it, every setting. `Frontmatter.Serialize` writes
  the nested form.

- **`calcmark.mode`** (`freeform` or `embedded`) records which lines of a
  document are calculations. A `.cm` with `mode: embedded` reads only its
  closed `cm` fences: `document.NewDocument` honours it (the detector's new
  `WithFencesOnly`), so `cm eval`, `cm convert`, the LSP and the TUI all do.
  `embedded.ParseDocument` in `impl/embedded` also leaves island fences out
  of the shared scope. A top-level `mode:` is left to other tools.

- **The TUI opens markdown files.** `cm notes.md` (and Ctrl+O, which now
  lists `.md` files) opens a markdown file in embedded mode: only its `cm`
  fences are calculations, with or without `calcmark.mode`, and it saves
  under its own name. Fence delimiter lines are dimmed, and **Ctrl+G** (also
  "Wrap in Fence" in the command menu) puts the current line or the
  selected lines in a `cm` fence, as one undo step.
  `document.NewDocumentInMode` parses a source in a mode the caller picks.

- **An amount divided by a rate is a duration.** `cash / burn` with
  `cash = $420k` and `burn = $31k/month` is 13.55 months, and
  `635 miles / 65 mph` is 9.77 hours. Money or a quantity divided by a rate
  per unit of time, of the same kind, gives how long the amount lasts, in
  the rate's time unit. Both used to fail, which pushed people to strip
  units with `number()` and add them back with `* 1 month`. A plain number
  over a rate keeps its old meaning (`100 / (10/second)` is 10), and
  `100 km / (50 km/hour)` is now 2 hours instead of the plain number 2.

- **A unit after a plain number's name gets a warning.** With `n = 15`,
  `n days`, `today + n days` and `y CLP in GBP` used to fall silently to
  prose. They now carry a `unit_on_name` warning on the name and unit:
  `"n days" isn't calculated because a unit after a name doesn't attach to
  it; did you mean "n * 1 days"?`. The LSP offers the rewrite as a quick
  fix. The warning only fires when the name holds a plain number defined
  above and the rewritten line parses; currency codes outside the built-in
  table count when the document's exchange rates name them.

- **`--strict` for `cm` and `cm eval`.** Exits non-zero when a line looks
  like a calculation but was treated as prose (for example `x = 20 # note`),
  so scripts and agents can rely on the exit code instead of comparing
  output shapes.
- **Prose-fallback warnings in JSON.** `--format json` now includes the
  `diagnostics` of text blocks, so `LIKELY_CALCULATION` and
  `hyphenated_name` warnings reach tools. They were computed before but
  dropped by the JSON formatter.
- **Docs snippets are tested.** Every ```calcmark block on calcmark.org must
  evaluate without errors and without lines silently becoming prose
  (`cmd/doceval` `TestSiteSnippetsCalculate`). Deliberate error examples are
  marked ```calcmark {expect="error"}. Pages also get `/llms.txt`.

- **`Rate × Duration`, `Rate × Quantity`, and `Rate × Rate` arithmetic
  with same-dimension unit cancellation across every category.** A
  long-standing gap closed: rates can now be multiplied by durations,
  cancellable quantities, and other rates, and the dimension cancels
  rather than erroring or silently coercing. The user-facing
  principle: *CalcMark works when a normal human reading the
  expression aloud would expect it to work — and refuses with a
  clear message when they wouldn't.* Concretely:
  - `cost = $100/hour; work = 3 weeks; fee = cost * work` → `$50,400`
    (the duration is auto-converted to the rate's `PerUnit`).
  - `$100/hour * 40 hours/week * 3 weeks` → `$12,000` (chained
    cancellation through Rate × Rate).
  - `100 MB/s * 10 seconds` → `1000 MB` (data-rate × time → data).
  - `60 mph * 2 hours` → `120 miles` (Speed-quantity widens to its
    underlying rate, then the cancellation engine handles it).
  - Rate literals can carry a Duration numerator: `40 hours / week`.
  - Currency identity is preserved through the pipeline: `100 USD/hour
    × 3 weeks → 50,400 USD` (Code preserved); `€50/hour × 8 hours →
    €400` (Symbol/Code both populated from `NewCurrency`).

### Changed

- **ISO dates are dates (breaking).** `2027-01-03` was the subtraction
  2,023; it is now Sun, Jan 3, 2027. Write `2027 - 1 - 3` to subtract.

- **Frontmatter commands write under `calcmark:`.** The LSP's
  `calcmark.frontmatter.*` commands (the web editor's frontmatter panel)
  now set and clear settings under the `calcmark:` key, and move any
  legacy top-level settings there in the same edit. Removing the last
  setting drops the empty `calcmark:` key.

- **Multiplication with a rate is commutative (breaking).** `8 * rate`
  now scales the rate (`$160.00/h`) exactly like `rate * 8`, and
  `3 days * rate` cancels like `rate * 3 days`. Previously a rate on the
  right of `*` was silently "widened" to its bare amount, so
  `8 * $20/hour * 3 days` failed with "cannot multiply quantity by
  duration". Widening now applies only to a rate on the right of `/`
  (`100 / (10/second)` → `10`). Documents that relied on
  `3 * (2 posts/week)` evaluating to `6 posts` now get `6 posts/week`;
  use `over` to accumulate a rate into an amount.
- **`over` on an amount explains itself.** `weekly over 1 year` with a
  currency `weekly` now says `cannot accumulate currency ($480.00) over
  1 year: it is not a rate. Make it a rate first, e.g. "... per week"`
  instead of leaking a Go type name.
- **`Convert(Mode: Embedded)` evaluates the host document as one unit.**
  Each ```` ```cm ```` fence used to be evaluated in isolation, so a
  variable from one fence was undefined in the next and `{{var}}` in
  prose never resolved. Rendering now goes through `NewDocumentEmbedded`
  (the API cmw already uses), which is also what lets a named table in
  the markdown feed the fences below it.

- **Same-kind amounts compare and divide.** `1 km > 500 m`,
  `5 kg == 5000 g` and `2 hours > 90 minutes` convert to one unit and
  compare, so `min` and `max` work on quantities and durations. Dividing
  two amounts of the same kind gives a plain ratio: `1 km / 250 m` is 4,
  `$100 / $20` is 5, `2 hours / 30 minutes` is 4. These used to be errors
  pointing at `number()`. Different kinds (`10 km / 5 kg`) still refuse.

- **Unit spellings people type.** `s` and `h` are seconds and hours
  (`90 s in minutes` is 1.5). A conversion target of `m` is metres after a
  length and minutes after a duration, so `5 km in m` is 5,000 m instead of
  an error. `sqft`, `sqm` and the other `sq` forms without a space are
  area units. Durations display in the plural unless the number is one:
  `2 hours`, not `2 hour`. A time unit that is also a defined variable
  (`h = 2` then `3 h`) is now the same ambiguity error as `3x`.

- **KB, MB, GB and TB are decimal; KiB, MiB, GiB and TiB are binary.**
  `1 GB in MB` is now 1000 (was 1024), so `1 GB in GiB` is 0.93 instead
  of a no-op. A lowercase `b` after a capital prefix means bits (`Mb`,
  `Gb`, `Kb`), so `1 Mb in bytes` is 125,000. All-lowercase `kb`, `mb`,
  `gb` and `tb` stay bytes. `read()` and `transfer_time()` size their
  input through the same table, so `read(1 GB, ssd)` is 1.82 s (was
  1.86 s) and they now accept GiB. The `mixed_base_units` hint fires for
  GiB with GB rather than GB with Mbps.

- **Multiplication with a rate is commutative (breaking).** `8 * rate`
  now scales the rate (`$160.00/h`) exactly like `rate * 8`, and
  `3 days * rate` cancels like `rate * 3 days`. Previously a rate on the
  right of `*` was silently "widened" to its bare amount, so
  `8 * $20/hour * 3 days` failed with "cannot multiply quantity by
  duration". Widening now applies only to a rate on the right of `/`
  (`100 / (10/second)` → `10`). Documents that relied on
  `3 * (2 posts/week)` evaluating to `6 posts` now get `6 posts/week`;
  use `over` to accumulate a rate into an amount.
- **`over` on an amount explains itself.** `weekly over 1 year` with a
  currency `weekly` now says `cannot accumulate currency ($480.00) over
  1 year: it is not a rate. Make it a rate first, e.g. "... per week"`
  instead of leaking a Go type name.
- **`Convert(Mode: Embedded)` evaluates the host document as one unit.**
  Each ```` ```cm ```` fence used to be evaluated in isolation, so a
  variable from one fence was undefined in the next and `{{var}}` in
  prose never resolved. Rendering now goes through `NewDocumentEmbedded`
  (the API cmw already uses), which is also what lets a named table in
  the markdown feed the fences below it.

- **Retired the long-standing too-permissive `Rate × Quantity →
  Quantity` rule** (`100/second * 10 KB → 1000 KB`, ignoring the
  rate's `PerUnit`). It silently produced dimensionally-wrong results.
  Replaced with same-category cancellation: `100 MB/s * 10 seconds →
  1000 MB` cancels cleanly, but `100/second * 10 KB` (cross-category)
  now errors with a friendly message naming both operands and
  explaining the non-cancellation. Documents that exercised the old
  rule will see new errors and need updating; the [migration note in
  rates.cm](testdata/eval/success/features/rates.cm) shows the
  pattern.

### Fixed

- **The LSP reads a `.md` file as embedded.** A markdown file is always
  embedded, but the language server only looked at `calcmark.mode`, so a
  `README.md` without the key had its prose checked as calculations. The
  file type now sets the mode, as it already did in the CLI and the TUI.
  `document.NewDocumentEditingInMode` and `embedded.ParseDocumentInMode`
  take the mode from the caller.

- **`ToEmbedded` keeps the blank line before prose outside the fence.**
  A blank line after the last calculation of a run used to end up inside
  the new ```` ```cm ```` fence, gluing the closing fence to the next
  paragraph.

- **A hint no longer hides a TUI result.** The `per <word>` hint arrived
  in the TUI as an error, so `5 GB per dya` showed the message instead of
  `5 GB/dya`. Hints now sit beside the value like other notes.

- Data sizes display in decimal steps to match `in`: `100 MB/s over 1 day` shows `8.64 TB` (it showed `8.24 TB` while `in TB` said `8.64 TB`), and bit units such as `8000 Mb` are no longer rescaled into bytes.
- **`depreciate … over 5 to $5000` parses.** With a plain period count, the
  salvage clause's `to` was read as a unit of the count.
- **`as precise` on plain numbers.** `5024.97 as precise` showed `5.03K`;
  it now shows `5,024.97`, as documented.
- **Docs.** About 80 doc snippets errored or rendered as prose (inline
  `->` and `#` annotations, growth functions with `over 10 years`,
  fiscal examples without `fiscal_year_starts`, reassigned variables).
  The type table, `sqrt` unit claims, error-output description and the
  Agents page were wrong and are corrected.
- **`round`, `ceil`, `floor` and `abs`.** `round(x)` rounds half away
  from zero, `round(x, 2)` to two decimal places, `round(x, -2)` to the
  nearest hundred. `ceil` (also `ceiling`) rounds up and `floor` rounds
  down, with the same optional places. All four keep the unit or currency:
  `ceil(1700 / 300)` is 6, `round($12.345, 2)` is $12.35, `floor(7.9 m)`
  is 7 m. A line that calls a function synonym (`ceiling(4.2)`,
  `average(1, 3)`) is now recognised as a calculation.

- **Hyphenated names get a clear diagnostic.** `days_in-year = 1 year in days`
  used to fall through to prose with no message, because `-` is the minus
  operator and the line reads as `days_in - year = …`. It now carries a
  `hyphenated_name` diagnostic on the name: `"days_in-year" can't be a
  variable name because "-" means minus; did you mean "days_in_year"?`.
  It is a warning on a prose line and replaces the generic parse error
  inside a `cm` fence. The LSP offers a quick fix that renames it to the
  underscore spelling. Lines only get the diagnostic when the underscore
  spelling parses, so hyphenated prose stays quiet.

- **Informational notes on results.** When rate arithmetic converts a
  duration into the rate's time unit, the statement now carries an
  `info` diagnostic saying so: `$20/hour * 3 days` reports
  `3 days = 72 hours (rate is per hour)`, and `$480/week over 1 year`
  reports `1 year = 52.14 weeks (rate is per week)`. An hourly rate times
  whole days adds a pointer to the `8 hours/day` form. Notes never
  block evaluation. The TUI shows them dimmed after the value and in
  full in the context footer; JSON output lists them under
  `diagnostics` with `"severity": "info"`. `document.Diagnostic.Severity`
  gains the value `"info"`.

- **Named tables and arrays** (#118). A markdown table preceded by
  `<!-- table: name (col1, col2, …) -->` registers a table whose columns
  are arrays. Calc blocks read columns with dot access (`rates.rate`),
  combine them element-wise with scalar broadcasting
  (`rates.rate * rates.hc`, `rates.rate * 1.1`), and reduce them with
  `sum`, `avg`, and the new `min`, `max`, and `count` builtins.
  `{{array_var}}` inside a markdown table row substitutes that row's
  element; `{{table.column}}` and arrays in prose render as `[a, b, c]`.
  JSON output decomposes array results as `type: "array"` with an
  `elements` list. Text cells (`Senior`) are display-only `text` values:
  they can be counted and interpolated but not used in arithmetic. The
  LSP completes column names after `table.`. Diagnostics for a malformed
  directive, a column-count mismatch, a mixed-type column (positioned at
  the cell), a missing table, a duplicate or colliding name, and an
  array whose length does not match the rows it is interpolated into.
- `sum(x)` with a single argument now parses (it may be an array); the
  scalar form's 2-argument minimum is enforced at evaluation time.

- **A line that does not parse no longer blanks its whole block.** A
  half-typed line such as `100 /` used to fail the parse of the entire
  calc block, so every other line lost its value until the line was
  finished. The parser now recovers at the end of the failing line
  (`parser.ParseStatements`), the line gets a `parse_error` diagnostic
  and a nil result, and the rest of the block evaluates as usual,
  including `scale:` / `convert_to:` transforms. `Results()` and
  `Statements()` keep one slot per non-blank line. `parser.Parse` keeps
  its strict all-or-nothing contract.

- **Blocks with semantic errors still evaluate their clean statements**
  (#113). The evaluator used to stop at the first checker error, so a
  block containing one redefinition showed no values at all and never
  discovered runtime errors on the other lines. Checker-rejected
  statements are now skipped (their variable is marked errored so later
  references cascade) while every other statement runs. JSON per-result
  `error` is now the diagnostic reported against that statement — a
  clean line no longer inherits a neighbor's redefinition message.
- **Runtime diagnostics now carry a column span** (#164). Argument-type
  rejections from `grow`, `compound`, `depreciate`, and `capacity` point
  at the offending argument; operator errors (currency ÷ currency,
  division by zero) point at the failing sub-expression; cascading
  errors point at the errored reference. `Diagnostic.Column` /
  `EndColumn` are populated for `eval_error` diagnostics, so LSP and
  editor consumers can underline the exact token the way they already
  do for semantic-checker diagnostics.
- **Lexer token columns no longer drift after numbers.** Lookaheads that
  rewound `pos` but not `column` shifted every later token on the line
  by the number's width; line/column are now derived from position.
- **`FY<year> FQ<n>` now honors `calendar_year_offset`** (#162). The
  explicit-year quarter form built its fiscal year from the typed label
  directly, so under the default end-year labeling `FY2027 FQ1` started a
  year after `FY2027` did. Both forms now resolve the label through the
  same convention, so `start of FY2027` and `FY2027 FQ1` agree.

### Deprecated

- **Settings inside a fence (island fences).** A `cm` fence that opens with
  its own `---` frontmatter still evaluates on its own in embedded
  documents, but the form is going away: one frontmatter block, at the top
  of the document, now sets everything. `cm eval` and `cm convert` print a
  warning with the fence's line, and the LSP adds an `island_fence` warning
  with a quick fix that moves the settings under the top `calcmark:` key
  (`embedded.HoistIsland`). The embedded datacenter example no longer uses
  islands.

### Internal

- New helpers in `impl/interpreter/rate_arithmetic.go`:
  `categoryOf(unit)`, `convertWithinCategory(value, from, to)`,
  `tryRateCancellation(rate, value, unit)`, `cancellable(a, b)`,
  `coerceSpeedQuantityToRate(qty)`, `rateMismatchError(left, right)`,
  `categoryPhrase(unit, category)`. Foundation generalised from
  PR #148's time-only first slice.

## [2.0.0] — 2026-04-30

Promoted from 2.0.0-rc.1; same content. Tagged stable after the soak
window closed without surfacing issues. See the 2.0.0-rc.1 section
below for full release notes, breaking changes, and migration guidance.

## [2.0.0-rc.1] — 2026-04-30

The 2.0 cycle promotes calendar/fiscal periods to a first-class type and
makes period-bearing language (Q1, FQ1, `this fiscal year`, `between A and
B`, `length of Q3`) behave consistently across the parser, interpreter,
formatters, and editor surfaces. The work spans 26 commits since v1.14.0.

### Breaking

- **Module path is now `github.com/CalcMark/go-calcmark/v2`.** Per Go's
  [module versioning rules](https://go.dev/ref/mod#major-version-suffixes),
  any major version ≥ 2 must encode the major version in the module
  path. Go consumers update their imports:
  ```diff
  - import "github.com/CalcMark/go-calcmark"
  - import "github.com/CalcMark/go-calcmark/spec/types"
  + import "github.com/CalcMark/go-calcmark/v2"
  + import "github.com/CalcMark/go-calcmark/v2/spec/types"
  ```
  And bump the `require` line: `github.com/CalcMark/go-calcmark/v2 v2.0.0`.
  Mechanical: every existing import gets a `/v2` segment after
  `go-calcmark`. Non-Go consumers (the CLI binary, the lark playground,
  the calcmark-web embedded server) are unaffected — only direct Go
  module consumers need to change anything.
- **Period-bearing keywords now evaluate to `*types.Period`, not `Date`.**
  `Q1`, `FQ2`, `CY2026`, `FY2027`, `this month`, `this fiscal quarter`, bare
  month names like `April`, etc. now produce a `Period` value instead of
  the period's start `Date`. Code that consumed the result as a `Date` must
  read `.Start` (the start day) or use the explicit `start of <period>`
  operator. The `End` field is now also populated for every period kind.
- **`Period + Duration` arithmetic extends from the period's END, not its
  start.** Pre-v2: `Q1 + 30 days` = Jan 1 + 30 = Jan 31. v2: `Q1 + 30 days`
  = Mar 31 + 30 = Apr 30. Documents that want the old "from the start"
  behavior now write `start of Q1 + 30 days` explicitly. The asymmetric
  rule matches how people describe ranges in conversation ("a week after
  Q1 ends") and removes the silent ambiguity of pre-v2 arithmetic.
- **`grow` / `compound` / `depreciate` 3-arg form: the periods argument
  must be a plain Number.** v1 silently coerced a Duration: `compound
  $1000 by 5% over 3 years` interpreted `3 years` as 3 iterations. v2
  rejects the Duration with a clear diagnostic and asks for the count
  without a unit (`over 3`). The 4-arg form with `compounded monthly`
  still accepts a Duration as the time argument because that form has
  separate iteration semantics. Fixes the only remaining unit→count
  coercion in the language.
- **`between` is now a reserved keyword.** Documents that previously used
  `between` as an identifier (variable name, function-call positional)
  must rename it.
- **Spaces are no longer permitted in identifiers.** Identifiers like
  `tax rate` must use `tax_rate`. (This change shipped progressively
  across the v1 series; v2.0 removes the last remaining quirks.)

### Added

- **First-class `Period` type** (`spec/types/period.go`). Concrete kinds:
  `PeriodCalendarQuarter`, `PeriodCalendarYear`, `PeriodCalendarMonth`,
  `PeriodFiscalQuarter`, `PeriodFiscalYear`, `PeriodRelativeQuarter`,
  `PeriodRelativeFiscalQuarter`, `PeriodRelativeYear`,
  `PeriodRelativeFiscalYear`, `PeriodCustom`. Every Period carries both
  `Start` and `End` (closed interval, day precision).
- **First-class `end of <period>` and `start of <period>` operators.**
  `end of Q1` = Mar 31; `start of FQ2` = the first day of fiscal quarter 2.
  Compose with every period kind.
- **Custom date ranges** via `between A and B` and the equivalent
  `from A to B`. Produces a `PeriodCustom` spanning the two dates
  inclusive. Backed by `ast.BetweenExpr` and `types.NewCustomPeriod`.
- **Period→Duration conversion** via `length of <period>` and
  `days in <period>`. `length of Q1` returns the Duration covering the
  quarter; `days in Q1` returns the day count as a Number.
- **Period basis conversion** via `<period> as fiscal` and
  `<period> as calendar`. Year-grain conversions match by label
  (`CY2026 as fiscal` → `FY2026`); quarter-grain conversions preserve the
  underlying date range and pick the FQ whose dates contain the input
  midpoint.
- **Bare month names parse as period literals.** `April` (with no year)
  resolves to April of the current year as a `PeriodCalendarMonth`.
  `April 2027` resolves to April 2027.
- **Directed notation** for relative periods: `next FQ1` / `last CY26` /
  `this Q1`. Combines a direction prefix with year-bearing notation.
- **Bare `fiscal quarter` / `fiscal year` aliases for `this`.** Documents
  can write `next fiscal quarter` and `last fiscal year` without the
  redundant `this` prefix.
- **`calendar_year_offset` frontmatter key** (`before` / `after`) selects
  whether an FY label refers to the calendar year the FY ends in
  (default — Australian government year, US tax year, most publicly
  traded companies) or the calendar year the FY starts in (some
  companies). Has no effect when `fiscal_year_starts: january`. Backed by
  `types.FYLabelMode`, `NewFiscalYearWithMode`, `NewFiscalQuarterWithMode`,
  and `Interpreter.SetFiscalCalendar`.
- **Configurable date format** via `cm config date_format` and
  `cm config period_date_format`. Locale-aware DSL (`MON dd, YYYY`,
  `dd-MON-YYYY`, etc.) backed by the `goodsign/monday` library so weekday
  and month names render in the user's locale.
- **LSP completion + documentation for period vocabulary.** Period
  literals (`Q1`, `FY2027`), the `end of` / `start of` operators, the
  `between` / `from-to` / `length of` / `days in` keywords, and the
  `as fiscal/calendar` conversion all surface in completion popups with
  hover documentation. New `keywordPhrases` LSP request lets editors
  highlight multi-word keyword phrases as a single chip.
- **Documentation:** new sections in
  [`docs/user-guide/dates.md`](site/content/docs/user-guide/dates.md)
  (Fiscal Periods → `calendar_year_offset`) and
  [`docs/user-guide/frontmatter.md`](site/content/docs/user-guide/frontmatter.md)
  (Fiscal Calendar) covering both keys with worked examples.

### Changed

- **Period display is locale-aware and compact.** A Period now renders as
  a `dd-MON-YYYY → dd-MON-YYYY` range (single day collapses to one
  date) using the configured date format and the user's locale, instead
  of the kind-bare label that pre-v2 relative kinds produced.
- **Period stores `End` natively.** Pre-v2 code that recomputed the end
  from `Start` + kind-specific math can now read `period.End` directly.

### Fixed

- `NewFiscalQuarter` correctly labels the FY by the year it ends in (the
  default labeling). Previously the label drifted by one in some Jan-start
  configurations.
- Period TUI output renders the date range for relative kinds (was: bare
  label for `this fiscal quarter` etc.).
- Doc examples (`testdata/examples/datacenter-cost.cm`,
  `embedded-datacenter-cost.md`, `investment-growth.cm`) updated to the
  v2 plain-Number iteration count for `grow` / `compound` / `depreciate`.

### Internal

- `spec/features/registry.go` now catalogs the v2.0 period operators
  (`between`, `length of`, `days in`, `as fiscal/calendar`,
  `start of`/`end of`) plus the previously-missing `fiscal_year_starts`
  and the new `calendar_year_offset` frontmatter entries.
- Semantic checker arms collapsed and rewritten for the new period AST
  nodes; transitional shim removed.
- Interpreter `evalNode` rewritten so all period keywords return
  `*types.Period` directly instead of going through a date-coercion
  shim.
- Classifier recognises bare-line `end of Q1` as a calculation rather
  than prose (was: misclassified before U2.5).

### Migration notes

If your documents do any of the following, update them before bumping
to v2.0.0:

1. Use `period + duration` arithmetic and rely on extending from the
   start. Replace `Q1 + 30 days` with `start of Q1 + 30 days` to keep
   the v1 behavior, or accept the v2 end-extension semantics if that's
   what you actually meant.
2. Pass a Duration as the period count to `grow`/`compound`/`depreciate`
   in the 3-arg form. Replace `over 5 years` with `over 5`.
3. Use a variable named `between`. Rename it.
4. Have a multi-word identifier with spaces. Rename to use underscores.

If your **Go code** imports go-calcmark as a library, also:

5. Add `/v2` to every import path:
   `github.com/CalcMark/go-calcmark/...` → `github.com/CalcMark/go-calcmark/v2/...`.
   Run `gofmt -w -r '"github.com/CalcMark/go-calcmark" -> "github.com/CalcMark/go-calcmark/v2"'`
   plus a sed pass for the sub-package paths, then `go mod tidy` against
   `github.com/CalcMark/go-calcmark/v2 v2.0.0`.

Documents that don't touch any of the above need no changes — period
literals (`Q1`, `FY2027`) read identically; `start of <period>` was
always the explicit form; the new `between` / `length of` / `days in`
keywords are net-new vocabulary.

[Unreleased]: https://github.com/CalcMark/go-calcmark/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/CalcMark/go-calcmark/compare/v1.14.0...v2.0.0
[2.0.0-rc.1]: https://github.com/CalcMark/go-calcmark/compare/v1.14.0...v2.0.0-rc.1
