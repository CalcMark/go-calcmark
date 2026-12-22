---
title: "Frontmatter Directives"
weight: 3
---

CalcMark uses YAML frontmatter to configure document-wide behavior: global variables, directive references, template interpolation, and scaling/conversion transforms.

Editors with CalcMark LSP support (including the TUI and the CalcMark web editor) show hover documentation, completion, and document-outline entries for CalcMark-specific frontmatter keys. Completion covers nested entries too: with the cursor after `volume:` under `measurement:`, the list shows `us` and `imperial` and what each one means. Keys outside the CalcMark set (e.g., Jekyll-style `title`, `date`, `author`) pass through untouched with no editor hints; see [Other Keys](#other-keys). The authoritative list of CalcMark-grammar keys lives in [`spec/document/frontmatter_registry.go`](https://github.com/CalcMark/go-calcmark/blob/main/spec/document/frontmatter_registry.go).

### The `calcmark` key {#calcmark-key}

Every CalcMark setting goes under one top-level `calcmark:` key. The rest of the frontmatter belongs to other tools, so a file can carry Hugo, Jekyll or Obsidian keys next to CalcMark's without their names colliding:

```yaml
---
title: Datacenter budget
tags: [planning]
calcmark:
  mode: embedded
  globals:
    rate: 0.1
  exchange:
    USD_EUR: 0.92
---
```

`mode` says how CalcMark tells calculations apart from prose. Most documents never need it; see [Freeform or embedded](#mode) for when you do.

Documents written before the `calcmark:` key keep working: `globals`, `exchange`, `scale`, `convert_to`, `measurement`, `fiscal_year_starts` and `calendar_year_offset` are still read at the top level. Editors with CalcMark LSP support mark them with a hint and offer a quick fix, **Move CalcMark settings under calcmark:**, that moves them without changing what they mean. The CalcMark web editor's frontmatter panel always writes under `calcmark:`, and the first setting you change there moves any top-level ones too. Setting the same key in both places is an error. A key under `calcmark:` that CalcMark doesn't know gets a warning, since it is usually a typo.

The examples below use the shorter top-level form for brevity; under `calcmark:` each key is indented one level.

### Freeform or embedded: the `mode` key {#mode}

A CalcMark document mixes calculations and prose, so something has to decide which line is which. `mode` picks who decides: CalcMark, or you.

**`freeform`** (the default for `.cm` files): you just type. CalcMark reads every line, and any line that is a valid calculation is calculated. Everything else is prose. This is what makes a scratchpad fast, because there is nothing to mark up:

```calcmark
rent = 1200
food = 400
total = rent + food
```

The cost is that CalcMark has to guess, and a line of prose that happens to be a valid calculation is calculated. In this freeform document the second line of the sentence is a quantity, `3 hours`, so it is pulled out of the paragraph and shown as a result:

````text
# Trip

We hike for
3 hours
````

**`embedded`**: you mark every calculation by putting it in a `` ```cm `` or `` ```calcmark `` fence. Only closed fences are calculated, nothing outside them is ever read as a calculation, and the file is ordinary Markdown that GitHub, Obsidian or Hugo can render:

````text
---
calcmark:
  mode: embedded
---
# Trip

We hike for
3 hours

```cm
rent = 1200
food = 400
total = rent + food
```

The total is {{ total }}.
````

Here `3 hours` stays part of the sentence, and the fences share one scope from top to bottom exactly as freeform lines do, so `{{ total }}` in the prose still shows `1,600`.

Which one to use:

| Situation | Mode |
|---|---|
| A quick `.cm` scratchpad or a document that is mostly numbers | Leave `mode` out (freeform) |
| A `.cm` document that is mostly prose, or one where a sentence keeps turning into a calculation | `embedded` |
| A `.cm` file you also want a Markdown tool to render | `embedded` |
| A `.md` or `.markdown` file | Leave `mode` out: Markdown files are always embedded, whatever the key says |

A few more things to know:

- `mode` only changes which lines are calculations. The language, results and scope are the same in both.
- The CalcMark web editor stores its documents in embedded form and hides the fences and the `mode: embedded` line while you edit, so you type as if the document were freeform. That is why a document exported from it as `.cm` starts with `mode: embedded` when you never wrote it.
- `mode` is only read under `calcmark:`. A top-level `mode:` belongs to another tool, and CalcMark ignores it.
- To turn a freeform `.cm` file into embedded `.md` source, wrapping each run of calculations in a fence, use `cm convert doc.cm --to=md --raw`. `cm convert doc.cm --to=cm --raw` goes the other way for a `.cm` file that sets `mode: embedded`: it unwraps the fences and removes the key. See [Switching between freeform and embedded source](/docs/cli-reference/#raw).

### Global Variables {#global-variables}

Define reusable values in the frontmatter that can be referenced throughout your document:

```yaml
---
globals:
  base_date: Jan 15 2025
  tax_rate: 0.32
  base_price: $100
  sprint_length: 2 weeks
  bandwidth: 100 MB/s
---
```

Reference a global in an expression by putting `@` before its name:

```calcmark
---
calcmark:
  globals:
    base_date: Jan 15 2025
    tax_rate: 0.32
    base_price: $100
    sprint_length: 2 weeks
    bandwidth: 100 MB/s
---
net_price = @base_price * (1 - @tax_rate)
project_end = @base_date + @sprint_length * 6
monthly_transfer = @bandwidth over 30 days
```

`@tax_rate` is short for `@globals.tax_rate`. The two always give the same result, so use whichever reads better.

The `@` is required. A bare `tax_rate` is an ordinary variable name, so it is undefined unless the document assigns it. In the CalcMark web editor, the Globals section of the frontmatter panel shows the `@globals.` form, and hovering a global's name shows how to reference it.

Globals support all CalcMark literal types:

- **Numbers**: `42`, `3.14`, `1.5K`, `25%`
- **Quantities**: `10 meters`, `5 kg`, `100 MB`
- **Currencies**: `$100`, `50 EUR`
- **Dates**: `Jan 15 2025`, `Jan 15, 2025`, `Wed, Jan 15, 2025`, `2025-01-15`
- **Durations**: `5 days`, `2 weeks`
- **Rates**: `100 MB/s`, `$50/hour`
- **Booleans**: `true`, `false`

Globals must be single values. Expressions like `1 + 1` are not allowed. A value CalcMark can't read is flagged on its own frontmatter line, and the message says what to type, for example `start_date: CalcMark can't read "3rd of Jan" as a value. A date looks like Jan 3, 2027.`

### @Directive References {#directive-references}

Use `@scale` and `@name` to reference frontmatter values in expressions:

```text
per_unit = total_cost / @scale
tax = income * @tax_rate
```

`@scale` resolves to the numeric scale factor from frontmatter. `@name`, or `@globals.name` in full, resolves to the typed value of a named global. A name that is not a global is an error inside a calculation, and the message suggests the closest one.

`@scale` is always the scale factor. If you name a global `scale`, reference it as `@globals.scale`.

Lines that start with a mention, such as `@sam thanks for the help`, stay text, because `sam` is not a global. If it is one, put the mention in backticks to keep a line that is only `@sam` as text.

`@globals` without a field name (e.g., bare `@globals`) is a parser error. Use `@globals.name` to reference a specific global.

### Template Variables {#template-variables}

Use `{{variable_name}}` in prose to embed calculated values. Tags are resolved after all calculations run, so forward references work -- put a summary at the top and calculations below:

```text
## Summary

Total cost: {{total_cost}}
Per person: {{per_person}}


headcount = 12
rate = $150000
total_cost = headcount * rate
per_person = total_cost / headcount
```

The summary renders with **$1,800,000.00** and **$150,000.00** substituted in. If a variable is not defined, the `{{tag}}` is left as-is in the output.

#### Inline Patterns

Interpolated values render **bold** in Markdown output and are wrapped in `<span class="cm-interpolated">` in HTML. You can combine them with other Markdown formatting:

```text
The grand total is {{total_cost}}.

_Headcount: {{team_size}}_

## Budget: {{annual_budget}}

| Metric | Value |
|--------|-------|
| Revenue | {{revenue}} |
| Margin | {{margin}} |
```

Backticks around `{{var}}` are automatically stripped -- `` `{{cost}}` `` renders as **$1,800,000.00**, not `$1,800,000.00`. This prevents interpolated values from appearing as inline code in HTML.

#### Tips

- **Forward references are the killer feature.** Write your executive summary first, add calculations below, and the summary stays current when assumptions change.
- **Whitespace is tolerated.** `{{ total_cost }}` works the same as `{{total_cost}}`.
- **Undefined variables are safe.** `{{unknown}}` passes through unchanged -- you won't get errors for tags that don't match a variable.
- **Scale and convert_to apply.** Interpolated values match what CalcBlock results display, including any frontmatter transforms.

See the [Language Reference: Template Interpolation](/docs/language-reference/#template-interpolation) for the complete specification, the [Services P&L](/docs/examples/services-pl/) for a production dashboard with interpolated summary tables, and the [Household Budget](/docs/examples/household-budget/) for inline results in prose.

### Scale and Convert {#scale-convert}

Use `scale` and `convert_to` in the frontmatter to transform results across an entire document. This is useful for recipes, engineering estimates, and any document where you want to change units or multiply quantities globally.

#### Scaling

Scaling is explicit -- you specify which categories to scale in `unit_categories`. A bare `scale: 2` sets the factor (accessible via `@scale`) but scales nothing on its own.

```yaml
---
scale:
  factor: 2
  unit_categories: [Mass, Volume]
---
```

```text
flour = 1.5 cups       → 3 cups (doubled — Volume)
eggs = 3 eggs           → 3 eggs (unchanged — custom unit, not in categories)
oven = 350 fahrenheit   → 350 fahrenheit (unchanged — not in categories)
price = $5.00           → $5.00 (unchanged — not in categories)
```

`flour` displays as `3 cups` because Volume is in the category list. `eggs` is unchanged because `eggs` is a custom unit -- add `Custom` to `unit_categories` to scale it. Temperature and currency are unaffected unless you add `Temperature` or `Currency` to `unit_categories`.

In the editor, scaled values show a `×` (multiply) suffix in the results pane. Converted values show a `•` (bullet) suffix. When both scaling and conversion apply, the result shows `×•`. The context footer shows `@scale = N` when you're on a scaled line.

#### Converting

Convert all quantities to a target measurement system:

```yaml
---
convert_to: si
---
```

```text
distance = 5 miles       -> 8.05 km
weight = 10 pounds       -> 4.54 kg
temp = 72 fahrenheit     -> 22.2222 celsius
```

`distance` displays as `8.05 km`, `weight` as `4.54 kg`, and `temp` as `22.2222 celsius`. Converted values show a `•` suffix in the editor results pane. If you use the `in` keyword explicitly (e.g., `distance in feet`), that conversion takes priority over `convert_to`.

#### Both Together

When both are present, scale applies first, then convert:

```yaml
---
scale:
  factor: 2
  unit_categories: [Mass]
convert_to: si
---
```

```text
butter = 4 ounces       -> 227 g (doubled, then converted)
```

`butter` is first doubled to `8 ounces` (Mass is in `unit_categories`), then converted to `227 g`. In the editor, this result shows `×•` -- both the scale and convert indicators.

#### Filtering by Category

Limit scale or convert to specific unit categories:

```yaml
---
scale:
  factor: 4
  unit_categories: [Mass, Volume]
convert_to:
  system: si
  unit_categories: [Length]
---
```

Valid categories: `Acceleration`, `Area`, `Currency`, `Custom`, `DataSize`, `Energy`, `Force`, `Frequency`, `Impulse`, `Length`, `Mass`, `Number`, `Power`, `Pressure`, `Speed`, `Temperature`, `Volume`. `Custom` matches units not in the standard library (e.g., `bananas`, `eggs`). These are derived from the unit definitions -- run `cm help frontmatter` for the current list. Use `unit_categories: [All]` to scale every category.

See the [Recipe Scaling](/docs/examples/recipe-scaling/) example for a complete walkthrough, and the [Language Reference — Frontmatter](/docs/language-reference/#frontmatter) for the full specification.

#### Transform Indicators {#transform-indicators}

The editor results pane shows symbols next to values that have been transformed:

| Indicator | Meaning | Example |
|-----------|---------|---------|
| `×` | Scaled | `4 buns×` -- factor applied |
| `•` | Converted | `4.54 kg•` -- unit system changed |
| `×•` | Both | `227 g×•` -- scaled then converted |
| _(none)_ | Untransformed | `10 m` -- no transforms applied |

For details on measurement conventions that interact with scaling and conversion, see [Units & Measurement: Measurement Conventions](../units/#measurement-conventions).

### Fiscal Calendar {#fiscal-calendar}

Two keys configure how `FQ1`–`FQ4`, `FYxxxx`, `this fiscal quarter`, and `this fiscal year` resolve:

```yaml
---
fiscal_year_starts: february 2     # required for any fiscal expression
calendar_year_offset: before       # optional — `before` (default) or `after`
---
```

`fiscal_year_starts` accepts a month name (`july`, `oct`) or a month + day (`July 15`, `April 1`).

`calendar_year_offset` controls how an FY label maps to a calendar year when the fiscal year does not start in January:

- `before` (default) — FY label = year FY ends in, so the FY *starts* in the calendar year **before** its label. Matches the Australian government year, the US tax year for non-calendar fiscal periods, and most publicly traded companies. With `fiscal_year_starts: february 2`, `FY2026` = Feb 2 2025 → Feb 1 2026.
- `after` — FY label = year FY starts in, so the FY *ends* in the calendar year **after** its label. With the same start, `FY2026` = Feb 2 2026 → Feb 1 2027.

The setting only affects labeling; the duration and quarter shape of the fiscal year are unchanged. It has no effect when `fiscal_year_starts: january`.

See [Dates & Time → Fiscal Periods](../dates/#fiscal) for fiscal expressions and worked examples.

### Empty and Wrong Entries {#empty-and-wrong-entries}

An entry with a name and no value counts as not set, so a half-typed setting never stops the rest of the document. Here `volume:` is empty, and a gallon is a US gallon, the default:

```calcmark
---
calcmark:
  globals:
    start_date: Jan 3, 2027
  measurement:
    volume:
    ton: long
---
review = @globals.start_date + 1 day
tank = 1 gallon in liters
```

`review` is `Mon, Jan 4, 2027` and `tank` is `3.785 liters`. Editors with CalcMark LSP support underline `volume` once the cursor leaves its line: "volume has no value. Choose us or imperial. Until then it is us."

| Empty entry | What applies |
|---|---|
| `volume:`, `mass:`, `ton:`, `strict:` | the default for that entry |
| `USD_EUR:` under `exchange:` | no rate for that pair |
| `factor:` under `scale:` | no scaling |
| `system:` under `convert_to:` | no conversion |
| `unit_categories:` | every category |

A wrong name or value is an error, because a typo there could change every answer. The document doesn't calculate until it is fixed, and each wrong entry is named with its line:

```text
$ cm eval trip.cm
Error: parse error: frontmatter: line 6: volume can't be "pints". Choose us or imperial.
line 7: ton can't be "heavy". Choose short, long or metric.
```

### Other Keys {#other-keys}

Frontmatter is ordinary Markdown YAML frontmatter, so it can hold keys that mean nothing to CalcMark, such as the `title`, `date`, `author`, and `tags` used by Hugo, Jekyll, Obsidian, and other Markdown tools:

```yaml
---
title: 2027 Budget
author: Finance team
tags: [planning, budget]
globals:
  tax_rate: 0.32
---
```

CalcMark leaves these keys alone:

- CalcMark doesn't change them, so the same file still works with the other tools that read them.
- Calculations can't read them. `title` in a calc line is an undefined variable, and `{{title}}` in prose is not filled in. To use a value in a calculation, put it under `globals:` and reference it as `@globals.name`.
- HTML output (`cm convert --to=html`) lists them in the frontmatter section along with the CalcMark settings.
- The CalcMark web editor's frontmatter panel shows them read-only under **Other**. Edit them in the document's YAML.

The CalcMark keys are `globals`, `exchange`, `scale`, `convert_to`, `measurement`, `fiscal_year_starts`, and `calendar_year_offset`. Anything else is an other key.
