---
title: "Agents"
summary: "Use CalcMark as a calculation engine from scripts, AI agents, and pipelines."
weight: 36
---

CalcMark works as a command-line calculation engine. Pipe a document in, get structured JSON out: no SDK, just stdin and stdout. Agents that speak MCP can use [`cm mcp`](#mcp) instead.

{{< repo-file path="site/content/docs/agent-integration.md" text="View source on GitHub" >}}

## Read This First

CalcMark is line-oriented. Each line is either a **calculation** or **Markdown prose**, and a line that does not parse as a calculation becomes prose. That is the main way agents go wrong: the document still evaluates, nothing errors, and the line you meant as a calculation has no result.

Every agent workflow should therefore:

1. Write calculation lines with nothing else on them. CalcMark has **no comment syntax**: `x = 20 # note` is prose, not a calculation.
2. Evaluate with `--format json --strict`. `--strict` exits non-zero when a line looks like a calculation but was treated as prose.
3. Check that every line you meant as a calculation appears in a `results` array, and read numbers from `numeric_value` and `unit`, not from the display `value`.
4. When unsure what a construct does, run it. `cm` is the source of truth; these docs are checked against it, but your memory of them is not.

## Installation

Check if `cm` is available:

```bash
cm version
```

If not found, install it. Always ask the user before installing software.

**macOS / Linux (Homebrew):**

```bash
brew install calcmark/tap/calcmark
```

**Linux (direct download):**

```bash
ARCH=$(uname -m)
case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64) ARCH="arm64" ;;
  armv6l)  ARCH="armv6" ;;
esac
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
curl -sL "https://github.com/CalcMark/go-calcmark/releases/latest/download/calcmark_${OS}_${ARCH}.tar.gz" | tar xz -C /usr/local/bin cm
```

## Quick Start

```bash
printf 'price = $100\ntax = price * 0.08\ntotal = price + tax\n' | cm --format json --strict
```

Use `printf`, not `echo`: bash's `echo` does not turn `\n` into a newline, so the whole input arrives as one line.

For longer documents, use a quoted heredoc so the shell leaves `$` alone:

```bash
cm --format json --strict <<'CM'
distance = 42.195 km
time = 3.5 hours
pace = time / distance
CM
```

Or evaluate a file:

```bash
cm eval budget.cm --format json --strict
```

### Ask What If

`--set` replaces a value without editing the document, and `--get` returns only the answers you need:

```bash
cm eval budget.cm --set rent=2000 --set 'savings_rate=10%' --get remaining --format json
```

The output is one object keyed by name, such as `{"remaining": {"value": "$1,640.00", "numeric_value": 1640, "unit": "USD", ...}}`. A misspelled name is an error that suggests the right one.

### Check Before You Hand It Over

```bash
cm check --strict --format json budget.cm notes.md
```

`cm check` lists the same problems a person would see underlined in the editor, with `line`, `column`, `code` and often a `fix` to put there. It exits 1 on an error, and with `--strict` on a warning too. `cm fmt -w budget.cm` tidies the spacing of the calculations without touching prose or results.

## MCP Server {#mcp}

`cm mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server. Add it to an agent once and the agent can calculate with CalcMark in any conversation:

```bash
claude mcp add calcmark -- cm mcp      # Claude Code
```

Other agents take the same command in their settings file:

```json
{
  "mcpServers": {
    "calcmark": { "command": "cm", "args": ["mcp"] }
  }
}
```

| Tool | Takes | Returns |
|------|-------|---------|
| `calculate` | `document`, and optionally `set`, `get`, `markdown`, `locale` | `results` with `name`, `value`, `number` and `unit`, and any `problems` |
| `check` | `document`, `markdown` | `ok` and `problems`, each with its line and, when known, the fix |
| `format` | `document`, `markdown` | The tidied `document` and whether it `changed` |
| `reference` | `topic` (`functions`, `units` or `frontmatter`) and `search` | Syntax, descriptions and examples |

Every tool works on the text it is given. The server never opens a file or the network, and one call can take at most 10 seconds and 1 MB of text. Set `markdown` to true for a `.md` file, where only the `cm` fences calculate.

## Rules That Trip Agents

Each of these produces a wrong or missing result without an obvious error. They are the reason to always evaluate and check.

| Rule | Example | What happens |
|------|---------|--------------|
| No comments | `x = 20 # note` | Whole line becomes prose |
| No trailing words | `$100 budget` | Error, not a currency |
| Currency codes are capitals | `32 gbp in usd` | A `currency_case` error that shows the fix. Use `32 GBP in USD` |
| Assignments need `=` | `Rent: $1,200`, `rent $1,200` | Prose with a `label_value` warning. Use `rent = $1,200` |
| Names are one word | `monthly cost = 4`, `monthly-cost = 4` | Prose with a warning (`LIKELY_CALCULATION` or `hyphenated_name`). Use `monthly_cost` |
| No implicit multiplication | `2(3)`, `3x` when `x` is a variable | Parse error. Use `*`; `3 x 4`, `3 × 4` and `12 ÷ 4` do work |
| Variables are immutable | `x = 1` then `x = 2` | Error: cannot reassign |
| Whitespace around `/` matters | `1/3` vs `1 / 3` | Exact fraction vs decimal `0.3333` |
| `^` binds tighter than a leading minus | `-3^2` | `-9`, as in math. Write `(-3)^2` for `9` |
| Data sizes are decimal unless you write `i` | `1 GB in MB`, `1 GiB in MiB` | `1,000 MB`, `1,024 MiB`. `Mb`/`Gb` are bits, `MB`/`GB` bytes |
| Cups are 240 mL | `1 cup in mL` | `240 mL` |
| A rate times a number is still a rate | `$389/month * 12` | `$4,668.00/month`. Use `$389/month over 1 year` for a total |
| Display values are rounded and rescaled | `1234567.891` shows `1.235M`; `2 cups * 2` shows `1 qt` | Read `numeric_value`, or add `as precise` |
| `~` rounds one value, `as napkin` rounds the result | `~$1234 * 128` vs `$1234 * 128 as napkin` | `$153,600.00` vs `~$160K`. [See the table](#napkin-math-and-precision) |
| Growth-function periods are counts | `compound $1000 by 5% over 10 years` | Error. Write `over 10` |

## Essential Syntax

### Variables and Expressions

```calcmark
price = $100
quantity = 12
total = price * quantity
```

### Units and Conversions

```calcmark
distance = 42.195 km
distance in miles
weight = 5 kg in pounds
```

Use frontmatter to convert all, or some, categories of units:

```calcmark
---
convert_to:
  system: si
  unit_categories: [Mass, Volume]
---
flour = 2 cups
weight = 5 pounds
```

`system` is `si` or `imperial`. `unit_categories` limits conversion to the listed categories.

### Currency

Supported symbols: `$` (USD), `€` (EUR), `£` (GBP), `¥` (JPY). Any 3-letter ISO code works as a postfix: `100 CHF`, `50 CAD`.

Adding two different currencies is an error unless the document has an exchange rate (see [Frontmatter](#frontmatter)).

### Percentages

```calcmark
marked_up = $100 + 15%
discounted = $250 - 20%
15% of $2000
```

When added to or subtracted from another type, percentages widen: `$100 + 15%` is `$115.00`.

### Fractions

Write fractions without spaces around `/` to get exact rational arithmetic:

```calcmark
flour = 2/3 cup
sugar = 1/4 cup
total = flour + sugar
bolt = 5/8 inch
pipe = 11 3/8 inch
```

Fractions stay exact through arithmetic: `1/3 + 1/3 + 1/3` is exactly `1`. `1 / 3` (with spaces) is division and produces a decimal.

### Dates and Durations

```calcmark
deadline = Jan 15 2027
remaining = deadline - today
launch = today + 90 days
2 weeks from today
```

### Rates

```calcmark
speed = 100 MB/s
cost = $50/hour
throughput = 1000 req/s
```

Accumulate a rate over a duration with `over`:

```calcmark
monthly_cost = $50/hour over 30 days
data = 100 MB/s over 1 day
```

### Capacity Planning

```calcmark
servers = 50000 req/s at 2000 req/s per server with 25% buffer
```

### Named Tables

A Markdown table preceded by `<!-- table: name (col1, col2) -->` is data. Columns are arrays; arithmetic is row-wise; `sum`/`avg`/`min`/`max`/`count` reduce them; `{{array_var}}` inside a table row shows that row's value.

```text
<!-- table: rates (role, rate, hc) -->
| Role   | Rate | HC |
|--------|------|----|
| Senior | $250 | 2  |
| Junior | $150 | 5  |

line_costs = rates.rate * rates.hc
total = sum(line_costs)
```

`line_costs` evaluates to `[$500.00, $750.00]` and `total` to `$1,250.00`.

### Napkin Math and Precision

`as napkin` rounds to 2 significant figures; `as precise` shows the full value with no rounding or K/M suffix:

```calcmark
1234567 as napkin
1234567.891 as precise
```

`as napkin` goes at the end of a line and rounds the result of the whole calculation. `~` goes in front of one value and rounds only that value, before the calculation uses it:

| You write | You see | What gets rounded |
|---|---|---|
| `$1234 * 128` | `$157,952.00` | Nothing |
| `$1234 * 128 as napkin` | `~$160K` | The result, after multiplying |
| `~($1234 * 128)` | `~$160K` | The result, because the parentheses hold the whole calculation |
| `~$1234 * 128` | `$153,600.00` | The price, before multiplying: `$1,200 * 128` |
| `$1234 * ~128` | `$160,420.00` | The quantity, before multiplying: `$1,234 * 130` |

To round a final answer, use `as napkin`. Use `~` only for an input that is itself a guess. The result of a line with a `~` input is not marked approximate: it has no leading `~` and no `is_approximate`.

### Multiplier Suffixes

```calcmark
10K
5M
2B
1.5T
```

## Functions

Prefer the natural language (NL) form where available. Growth-function periods are plain counts, not durations.

| Function | NL Form | Example |
|----------|---------|---------|
| `compound(p, r, n)` | `compound P by R over N` | `compound $10000 by 7% over 30` |
| `depreciate(v, r, n, floor?)` | `depreciate V by R over N [to F]` | `depreciate $50000 by 15% over 5 to $5000` |
| `grow(start, step, n)` | `grow S by X over N` | `grow $500 by $100 over 36` |
| `accumulate(r, t)` | `rate over duration` | `1000 req/s over 1 day` |
| `capacity(d, c, u, b)` | `demand at cap per unit` | `50000 req/s at 2000 req/s per server with 25% buffer` |
| `convert_rate(r, t)` | `rate per time` | `1200 req/s per minute` |
| `read(size, type)` | `read X from Y` | `read 100 MB from ssd` |
| `compress(size, algo)` | `compress X using Y` | `compress 1 GB using gzip` |
| `transfer_time(s, scope, net)` | `transfer X across Y Z` | `transfer 500 KB across regional gigabit` |
| `avg(a, b, c)` | `average of a, b, c` | `average of $100, $200, $300` |
| `sum(a, b, c)` | `sum of a, b, c` | `sum of $50, $75, $100` |
| `sqrt(x)` | `square root of x` | `square root of 144` (plain numbers only) |
| `number(x)` | | `number($100)` is `100` (strips the unit) |

Every NL example above is a valid line:

```calcmark
compound $10000 by 7% over 30
depreciate $50000 by 15% over 5 to $5000
grow $500 by $100 over 36
1000 req/s over 1 day
1200 req/s per minute
read 100 MB from ssd
compress 1 GB using gzip
transfer 500 KB across regional gigabit
average of $100, $200, $300
sum of $50, $75, $100
square root of 144
```

Run `cm help functions` for the complete list with signatures, or add `--format json` to read it from a program.

### Smart Type Handling

CalcMark handles many type combinations without `number()`:

```calcmark
monthly_users = 2500 customers
price = $49
revenue = price * monthly_users
```

`revenue` is `$122,500.00`: currency times a custom-unit quantity gives currency.

Dividing two amounts of the same kind gives a plain ratio (`ltv / cac`). Use `number()` only to strip the unit from a single value.

## Frontmatter

Documents can start with YAML frontmatter. CalcMark reads `exchange`, `globals`, `scale`, `convert_to`, `measurement`, `fiscal_year_starts` and `calendar_year_offset`; other keys such as `title` pass through untouched.

```calcmark
---
title: Budget Analysis
globals:
  headcount: 15
exchange:
  EUR_USD: 1.09
---
salary = $120000
team_cost = salary * @globals.headcount
budget = €4500
budget_usd = budget in USD
```

Reference globals with `@name`, short for `@globals.name`. An exchange key `EUR_USD: 1.09` means 1 EUR = 1.09 USD. An agent can look up current rates and write them here, but should tell the user the rate and its date.

Scaling is handy for recipes:

```calcmark
---
scale:
  factor: 2
  unit_categories: [Volume, Mass]
---
flour = 2 cups
oven = 180 celsius
```

`factor: 2` doubles the recipe. Listing only `Volume` and `Mass` keeps the oven temperature unscaled. Note that the display rescales units: 4 cups shows as `1 qt`.

Run `cm help frontmatter` for all directives.

## Template Interpolation

Embed calculated values in prose with `{{variable_name}}`. The variable can be defined later in the document:

```calcmark
The project costs {{total}} and requires {{servers}} app servers.

total = $1500
servers = 50000 req/s at 2000 req/s per server with 25% buffer
```

Interpolation is the only way to put a value inside a sentence. A calculation written inside prose, such as ``We need `larks = 3 mascots` today``, is just text.

When combined with `cm convert --to=html`, this produces readable reports with inline results, and the numbers in the prose can never drift from the calculations.

## JSON Response Structure

The response is an array of **blocks**. Each block is either `"calculation"` or `"text"` (Markdown):

```json
{
  "blocks": [
    {
      "type": "text",
      "source": ["# Budget"],
      "html": "<h1 id=\"budget\">Budget</h1>\n"
    },
    {
      "type": "calculation",
      "source": ["price = $100", "tax = price * 0.08"],
      "results": [
        {
          "source": "price = $100",
          "value": "$100.00",
          "type": "currency",
          "numeric_value": 100,
          "unit": "USD",
          "variable": "price"
        },
        {
          "source": "tax = price * 0.08",
          "value": "$8.00",
          "type": "currency",
          "numeric_value": 8,
          "unit": "USD",
          "variable": "tax"
        }
      ]
    }
  ]
}
```

### Result Fields

| Field | Always present | Description |
|-------|---------------|-------------|
| `source` | yes | The original CalcMark expression |
| `value` | on success | Display-formatted result (locale-aware, rounded, may rescale units) |
| `type` | on success | CalcMark type: `number`, `currency`, `quantity`, `fraction`, `duration`, `rate`, `date`, `boolean`, `array` |
| `numeric_value` | on success | Machine-readable number (always `.` decimal, no rounding) |
| `error` | on failure | The error for this line |
| `variable` | when assigned | Variable name if this was an assignment (`x = ...`) |
| `unit` | when typed | Unit identifier: `USD`, `km`, `second`, `pint`, etc. |
| `numerator` | for fractions | Exact numerator after GCD reduction (e.g., `25` for `12 1/2`) |
| `denominator` | for fractions | Exact denominator after GCD reduction (e.g., `2` for `12 1/2`) |
| `is_explicit` | when converted | `true` if the result used an explicit `in`/`as` conversion |
| `is_approximate` | when napkin | `true` if `as napkin` rounding was applied |
| `date_value` | for dates | ISO 8601 date string (`2025-01-08`) |

Use `type` for dispatch, `numeric_value` + `unit` for computation, and `value` for display.

Array results (a named-table column or row-wise arithmetic on one) have `"type": "array"`, a display `value` like `[$500.00, $750.00]`, and an `elements` list where each entry is shaped like a scalar result.

### Diagnostics

Calculation blocks carry a `diagnostics` list for errors. Text blocks carry one for **warnings**: a `LIKELY_CALCULATION` warning means the line looked like a calculation but did not parse, so it was rendered as prose. A hyphenated name such as `monthly-cost = 4` gets its own warning. Fenced code blocks in other languages are never checked, so a ` ```go ` sample has no warnings and never fails `--strict`.

```json
{
  "type": "text",
  "source": ["x = 20 # note"],
  "diagnostics": [
    {
      "severity": "warning",
      "code": "LIKELY_CALCULATION",
      "message": "line looks like an assignment: Inline octothorpe (#) is not supported in a calculation ...",
      "line": 1
    }
  ]
}
```

`line` in a diagnostic counts from the start of its block.

#### Fraction results

Fraction results include `numerator` and `denominator` for exact rational reconstruction. The `numeric_value` is a decimal approximation. Example for `flour = 1/2 pint`:

```json
{
  "source": "flour = 1/2 pint",
  "value": "1 cup",
  "type": "fraction",
  "numeric_value": 0.5,
  "numerator": 1,
  "denominator": 2,
  "unit": "pint",
  "variable": "flour"
}
```

`value` is the display string (here rescaled from pints to cups), while `numeric_value`, `numerator`, `denominator`, and `unit` reflect the exact computed value in the original unit.

## Errors and Exit Codes

| Situation | stdout (`--format json`) | stderr | Exit code |
|-----------|--------------------------|--------|-----------|
| Clean document | Full JSON | nothing | 0 |
| A line fails (undefined variable, type error, reassignment) | Full JSON; the line has an `error` field and its block has `diagnostics` | `Error: evaluation error: partial evaluation ...` | 1 |
| A line fell back to prose, no `--strict` | Full JSON with a `LIKELY_CALCULATION` warning | nothing | 0 |
| A line fell back to prose, with `--strict` | Full JSON with the warning | `Error: strict: N line(s) not calculated ...` | 1 |
| Input could not be read or parsed at all | `{"error": {"type": ..., "message": ...}}` | the same message | 1 |

stdout is valid JSON in every case, so parse it before deciding what went wrong:

```bash
cm eval file.cm --format json --strict > result.json
status=$?
# result.json is valid JSON even when status is 1; look for "error" fields and diagnostics
```

## Output Formats

| Flag | Use case |
|------|----------|
| `--format json` | Structured data for programs and agents |
| `--format text` | Human-readable plain text (the default) |
| `cm convert --to=html` | HTML document with rendered Markdown and results |
| `cm convert --to=md` | Markdown with results inline |

Convert to a file with `-o`:

```bash
cm convert report.cm --to=html -o report.html
```

In text mode, add `-v` to show each line next to its result. JSON always includes every result.

## Feature Discovery

List all available functions, units, and frontmatter directives at runtime:

```bash
cm help functions    # All functions with signatures and NL forms
cm help constants    # Unit constants with aliases
cm help frontmatter  # All frontmatter directives with valid options
cm help --all        # Everything at once
```

## Workflow Patterns

### Quick Calculation

Pipe a one-liner and read `numeric_value` from the JSON:

```bash
printf 'servers = 50000 req/s at 2000 req/s per server with 25%% buffer\n' | cm --format json --strict
```

(`%%` is how `printf` writes a literal `%`.)

### Estimate the User Will Edit

The strongest use of CalcMark for an agent is a document a person can read and change:

1. Put assumptions at the top as named values (or in `globals`), with a sentence of prose explaining each one.
2. Derive everything else from those names, so the user can change one number and see the whole estimate update.
3. Use `{{variable}}` in prose instead of copying numbers into sentences.
4. Evaluate with `--strict` and fix every warning before handing it over.

### Document Deliverable

1. Write the `.cm` file with frontmatter, headings, calculations, and `{{variable}}` interpolation
2. Check it: `cm eval report.cm --format json --strict`
3. Convert: `cm convert report.cm --to=html -o report.html`

### Hand a Document to the User

When the person should keep editing the result, give them a document in the web app rather than a file:

1. Check it: `cm eval estimate.cm --format json --strict`
2. Get a link: `cm open --print estimate.cm`, or build it yourself as `https://calcmark.app/new#text=<encodeURIComponent(text)>&title=<encodeURIComponent(title)>`
3. Give the person the link. Opening it shows the document and creates nothing until they click **Create document**.

The text travels in the URL fragment, so it is never sent to a server until the person creates the document. `cm open` refuses links over 2,000,000 characters; for those, ask the person to use **Import files** on the Files page instead.

## Security

- Always ask the user before installing `cm`
- Write `.cm` files only in the project directory or a temp directory
- Never modify shell profiles or global PATH
- Never run `cm` with elevated privileges

## Agent Skill

The [CalcMark Agent Skill](https://github.com/CalcMark/agent-skill) packages the rules on this page as an offline cheat sheet for Claude Code, Cursor, GitHub Copilot CLI and Gemini CLI. Each platform installs with a single `curl` command; see the [agent-skill README](https://github.com/CalcMark/agent-skill#install).

A plain-text index of these docs for language models is at [/llms.txt](/llms.txt). Every function, keyword, unit, date form and frontmatter key, each with an example and the result the engine gives, is at [/llms-full.txt](/llms-full.txt). It is generated from the feature registry, and a test keeps it in step with the engine on `main`.

## Source Code

CalcMark is open source: [github.com/CalcMark/go-calcmark](https://github.com/CalcMark/go-calcmark)

| Path | What's there |
|------|-------------|
| `spec/` | Language specification (grammar, types, parser) |
| `spec/features/registry.go` | Canonical feature list with all functions, units, and aliases |
| `spec/units/canonical.go` | All supported physical units |
| `spec/document/frontmatter_registry.go` | Frontmatter keys CalcMark reads |
| `impl/interpreter/` | Evaluation engine |
| `testdata/examples/` | Complete worked examples (runnable) |
