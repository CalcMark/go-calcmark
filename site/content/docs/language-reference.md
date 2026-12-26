---
title: "Language Reference"
summary: "Formal specification for the CalcMark language."
weight: 30
---

This is the complete and authoritative specification for the CalcMark language. The sidebar table of contents is generated automatically from headings.

---

## Overview

CalcMark is a calculation language that blends seamlessly with Markdown. It allows calculations to live naturally within prose documents.

### Design Goals

- **Familiar**: Syntax feels like calculator/spreadsheet usage
- **Minimal**: Only essential features, no unnecessary complexity
- **Unambiguous**: One way to do things, clear error messages
- **Unicode-aware**: Full international character support
- **Markdown-compatible**: Works within existing Markdown documents

### Key Characteristics

- **Line-based**: Each line is classified independently
- **Context-aware**: Variables must be defined before use
- **Strongly typed**: Minimal type coercion, clear type errors
- **Arbitrary precision**: Decimal math for exact results

---

## Philosophy

### Calculation by Exclusion

CalcMark uses "calculation by exclusion" - if a line looks like Markdown, it's Markdown. Only unambiguous calculations are treated as calculations.

```calcmark
# My Budget
salary = $5000
This is text
5 + 3
- List item
-5 + 3
```

The heading, the sentence and the list item render as Markdown. `salary = $5000`, `5 + 3` and `-5 + 3` calculate.

### Explicit Over Implicit

- Spaces NOT allowed in identifiers (`my_budget`, not `my budget`)
- Hyphens NOT allowed in identifiers (`days_in_year`, not `days_in-year`): `-` is always minus, so `a-b` means `a - b`. The editor flags a hyphenated name and offers the underscore spelling
- Forward references not allowed (define before use)
- Type mismatches are errors (no silent coercion)
- Reserved keywords cannot be variable names

---

## Document Model

A CalcMark document is a sequence of **lines**. Each line is independently:

1. **Classified** as BLANK, MARKDOWN, or CALCULATION
2. **Parsed** (if CALCULATION)
3. **Validated** (optional, produces diagnostics)
4. **Evaluated** (if CALCULATION and valid)

### Three Line Types

| Type | Description | Examples |
|------|-------------|----------|
| **BLANK** | Empty or whitespace-only | `""`, `"   "`, `"\t"` |
| **MARKDOWN** | Prose, headers, lists, or invalid calculations | `"# Header"`, `"Some text"`, `"- Item"` |
| **CALCULATION** | Valid CalcMark expression or assignment | `"x = 5"`, `"10 + 20"`, `"salary * 12"` |

---

## Frontmatter {#frontmatter}

A CalcMark document can begin with a YAML frontmatter block delimited by `---`. Frontmatter defines document-level configuration that is available to all calculations.

{{< feature-table category="frontmatter" >}}

### Exchange Rates {#exchange-rates}

Define currency conversion rates using `FROM_TO: rate` format (underscore separator):

```yaml
---
exchange:
  USD_EUR: 0.92
  EUR_GBP: 0.86
  USD_GBP: 0.79
  GBP_USD: 1.27
---
```

One rate converts both ways. With only `GBP_USD` set, converting USD to GBP divides by that rate:

```calcmark
---
calcmark:
  exchange:
    GBP_USD: 1.25
---
32 GBP in USD
32 USD in GBP
32 USD to GBP
```

The results are $40.00, £25.60 and £25.60. If you set both `GBP_USD` and `USD_GBP`, each is used exactly as written, even if they disagree. Rates are never chained: `GBP_USD` and `USD_EUR` do not give you GBP to EUR.

### Global Variables {#global-variables}

Define values available throughout the document:

```yaml
---
globals:
  tax_rate: 0.32
  base_price: $100
  start_date: Jan 15, 2025
  bandwidth: 100 MB/s
---
```

Globals support all CalcMark literal types (numbers, currencies, quantities, dates, durations, rates, booleans, percentages). Expressions like `1 + 1` are not allowed -- only literal values.

Globals are not plain variables. Reference them with an `@`, as in `@tax_rate`, or in full as `@globals.tax_rate` (see [@Directive References](#directive-references)). A bare `tax_rate` is undefined unless the document assigns it, and the error suggests the prefixed form.

### Scale {#scale}

Multiply all quantity results by a factor. Applied after evaluation, before display.

```yaml
---
scale: 2
---
```

Scale accepts a number or a map with `factor` and optional `unit_categories`:

```yaml
---
scale:
  factor: 4
  unit_categories: [Length, Mass]
---
```

**Rules:**

- Scaling is **explicit**: you must specify `unit_categories` for any scaling to occur. A bare `scale: 2` sets the factor but scales nothing.
- **Quantities** in listed categories are multiplied by the factor
- **Currency** scales only when `Currency` is listed in `unit_categories`
- **Number** (unitless values) scales only when `Number` is listed in `unit_categories`
- **Boolean**, **Date**, **Duration**, and **Rate** are always immune to scale
- The special keyword `All` matches every category: `unit_categories: [All]`
- Expressions containing `@scale` are exempt from scaling to prevent double-scaling

Valid categories: `Acceleration`, `All`, `Area`, `Currency`, `Custom`, `DataSize`, `Energy`, `Force`, `Frequency`, `Impulse`, `Length`, `Mass`, `Number`, `Power`, `Pressure`, `Speed`, `Temperature`, `Volume`.

### @Directive References {#directive-references}

Use `@scale` and `@name` to reference frontmatter values in expressions. `@name` is short for `@globals.name`, and both always give the same result:

```calcmark
---
calcmark:
  scale: 4
  globals:
    tax_rate: 8%
    distance: 5 km
---
income = $2000
tax = income * @tax_rate
same_tax = income * @globals.tax_rate
per_unit = $100 / @scale
@distance in m
```

The results are $160.00, $160.00, $25.00 and 5,000 m.

**`@scale`** resolves to the numeric scale factor from frontmatter. Requires `scale:` to be defined.

**`@name`** and **`@globals.name`** resolve to the typed value of a named global. Both require `globals:` with that key, spelled the same way, capitals included.

`@scale` is always the scale factor. A global named `scale` can only be referenced as `@globals.scale`.

**Validation rules:**

| Reference | Valid when | Error otherwise |
|-----------|-----------|-----------------|
| `@scale` | `scale:` defined in frontmatter | `@scale requires 'scale:' in frontmatter` |
| `@name` in a calculation | `globals:` has `name` key | `undefined global "@name"; did you mean "@names"?`, or the list of defined globals when none is close |
| `@globals.name` | `globals:` has `name` key | `undefined global 'name'; defined globals: ...` |
| `@name = 5` | Never | `"@name" is set under 'globals:' in frontmatter, not in a calculation` |
| `name` (bare, no prefix) | `name` is assigned in the document | `undefined variable "name" — did you mean "@globals.name"?` when `name` is a global |
| `@globals` (no field) | Never | Parser error: `@globals requires a field name` |
| `@globals.a.b` | Never | Parser error: nested dots not supported |

**Mentions are text.** Outside a `cm` fence, a line that starts with `@name` is a calculation only when `name` is a global (or `scale`) and the whole line reads as a calculation. So `@sam thanks for the help`, `@media print` and `@types/node` are ordinary text. If the name is close to a global, as in `@tax_rat * 100`, the line is still text and carries a hint: `no global named "tax_rat": did you mean "@tax_rate"?` An `@` later in a line of prose, or in an email address, is never read as a reference.

`@scale` always resolves to a `Number`. `@name` resolves to whatever type the global is (Number, Currency, Quantity, etc.).

### Convert To {#convert-to}

Convert quantity results to a target measurement system. Applied after scale.

```yaml
---
convert_to: si
---
```

Valid systems: `si` (metric) and `imperial` (US customary). Accepts a string or a map with `system` and optional `unit_categories`:

```yaml
---
convert_to:
  system: imperial
  unit_categories: [Length, Volume]
---
```

**Rules:**

- Quantities already in the target system are unchanged
- Explicit `in` conversions override `convert_to` (the user chose the unit)
- Custom units (e.g., `eggs`, `servers`) have no system mapping and are not converted
- Currency, numbers, and other non-quantity types are unaffected
- Rates have their amount converted, leaving the time denominator unchanged
- Frequency units are unaffected by `convert_to` — hertz is universal across measurement systems

Valid categories: `Acceleration`, `All`, `Area`, `Currency`, `Custom`, `DataSize`, `Energy`, `Force`, `Frequency`, `Impulse`, `Length`, `Mass`, `Number`, `Power`, `Pressure`, `Speed`, `Temperature`, `Volume`.

### Measurement Conventions {#measurement-conventions}

Some unit names are ambiguous — a "gallon" in the US (3.785 L) is different from a "gallon" in the UK (4.546 L). Similarly, an "ounce" of gold (troy, 31.10g) differs from an "ounce" of flour (standard, 28.35g).

CalcMark defaults to US Customary definitions for backwards compatibility. Use `measurement:` to declare which conventions your document uses:

```yaml
measurement:
  volume: imperial    # gallon, pint, fl oz → Imperial (UK) definitions
  mass: troy          # ounce, pound → troy (precious metals) definitions
  ton: long           # ton → Imperial long ton (2240 lb)
```

Each axis is independent — only specify axes that differ from the US defaults.

| Axis | Options | Default | Affected Units |
|------|---------|---------|---------------|
| `volume` | `us`, `imperial` | `us` | gallon, quart, pint, fl oz, cup |
| `mass` | `standard`, `troy` | `standard` | ounce, pound |
| `ton` | `short`, `long`, `metric` | `short` | ton |

**What does "standard" mass mean?** Standard is the avoirdupois system — the everyday weight you encounter at the grocery store and on bathroom scales (1 oz = 28.35g, 1 lb = 16 oz). Troy weight is used for precious metals and gemstones (1 troy oz = 31.10g, 1 troy lb = 12 troy oz).

#### Inline Qualifiers

Override the document convention for a single expression using explicit prefixes:

```
gold = 10 troy oz          # Always troy, regardless of frontmatter
milk = 2 imp pt            # Always imperial pint
shipping = 5 short ton     # Always US short ton
```

Available prefixes: `us`, `imp`/`imperial`, `troy`, `short`, `long`, `metric`.

#### Strict Mode

By default, when `measurement:` is present, the formatter annotates bare ambiguous units in output so readers always know which definition is active:

| Source | Frontmatter | Output |
|--------|-------------|--------|
| `2 oz` | (none) | `2 us oz` |
| `2 oz` | `mass: troy` | `2 troy ounce` |
| `2 troy oz` | (any) | `2 troy oz` (already explicit) |

Set `strict: false` to suppress annotation:

```yaml
measurement:
  volume: imperial
  strict: false       # bare units display without prefix
```

#### Precedence

`config.toml` (global default) < frontmatter (per-document) < inline qualifier (per-expression).

#### Interaction with Other Directives

- **`convert_to`**: Independent. `measurement` controls input interpretation (which gallon definition is used). `convert_to` controls output system (convert everything to SI or Imperial). They compose cleanly.
- **`scale`**: Unaffected. Scale multiplies values; measurement resolves unit identities.
- **`locale`**: Independent. Locale controls number formatting (decimal/thousand separators), not unit definitions.

All three directives compose. Here's how `1 gallon` flows through each combination:

| Directives | Result | What happened |
|-----------|--------|---------------|
| (none) | `1 gal` | US gallon, default display |
| `measurement: { volume: imperial }` | `1 imperial gallon` | Resolved as imperial |
| `convert_to: si` | `3.79 l` | US gallon → liters |
| `measurement: { volume: imperial }` + `convert_to: si` | `4.55 l` | Imperial gallon → liters |
| `measurement: { volume: imperial }` + `scale: 3` + `convert_to: si` | `13.6 l` | Imperial gallon × 3 → liters |
| `1 us gal` (inline) + `measurement: { volume: imperial }` + `convert_to: si` | `3.79 l` | Inline qualifier overrides convention |
| `1 gallon in ml` (explicit) + `convert_to: si` | `3,785 ml` | Explicit `in` skips `convert_to` |

### Transform Order {#transform-order}

When frontmatter directives are present, they apply in this order:

1. **Resolve** measurement conventions (bare unit names mapped to qualified forms)
2. **Evaluate** all expressions
3. **Scale** quantity results
4. **Convert** to target measurement system
5. **Annotate** ambiguous units in output (strict mode)

See the [Recipe Scaling](/docs/examples/recipe-scaling/) example for a complete walkthrough, and the [User Guide — Frontmatter](/docs/user-guide/frontmatter/) for a gentler introduction.

### Template Interpolation {#template-interpolation}

Template variables embed calculated values into prose. After all calculations are evaluated, `{{variable_name}}` tags in text blocks are replaced with display-formatted results. Resolved values render **bold** in Markdown and are wrapped in `<span class="cm-interpolated">` in HTML.

#### Forward References

The primary use case is forward references — a summary at the top of a document that pulls in values computed below:

```text
## Executive Summary

| Metric | Value |
|--------|-------|
| Revenue | {{total_rev}} |
| Gross Margin | {{gross_margin}} |
| Team | {{team_hc}} |


total_rev = $4.2M
gross_margin = 28%
team_hc = 14 people
```

The summary table renders with **$4,200,000.00**, **28%**, and **14 people** — even though the calculations appear below the text.

#### Inline Formatting

Combine `{{var}}` with Markdown formatting for emphasis, headings, and lists:

```text
The grand total is {{total_cost}}.

_Team: {{headcount}}_

## Budget: {{annual_budget}}

- Revenue: {{revenue}}
- Costs: {{costs}}
- Margin: {{margin}}
```

Backticks around tags are consumed — `` `{{var}}` `` renders as **value**, not `value`. This prevents interpolated values from appearing as inline code.

#### Tables

Interpolation works naturally in Markdown tables. Use it for dashboard-style summaries:

```text
| Scenario | Revenue | Margin |
|----------|---------|--------|
| Baseline | {{base_rev}} | {{base_margin}} |
| Optimistic | {{opt_rev}} | {{opt_margin}} |
| Stressed | {{stress_rev}} | {{stress_margin}} |
```

#### Syntax

`{{variable_name}}` — variable names use word characters (letters, digits, underscore). Whitespace inside braces is tolerated: `{{ total_rev }}` resolves the same as `{{total_rev}}`.

#### Rules

| Behavior | Detail |
|----------|--------|
| Resolved values | Display-formatted with locale, currency symbols, units, K/M/B suffixes |
| Markdown rendering | Resolved values are **bold**; backticks around tags are stripped |
| HTML rendering | Resolved values wrapped in `<span class="cm-interpolated">` |
| Scale / convert_to | Applied before formatting — interpolated values match CalcBlock display |
| Missing variables | `{{unknown}}` is left as-is in the output |
| Scope | Text blocks only — `{{var}}` inside a CalcBlock is a syntax error, not interpolation |
| Round-trip safety | Saving a `.cm` file preserves raw `{{var}}` tags (interpolation is render-time only) |
| Empty / expression tags | `{{}}` and `{{a + b}}` are not matched |
| Directives | `{{@scale}}`, `{{@name}}` and `{{@globals.name}}` show the frontmatter value |

**JSON output:** The JSON formatter includes both `source` (raw text with `{{var}}` tags) and `interpolated_source` (resolved text) for programmatic consumers.

See the [Services P&L](/docs/examples/services-pl/) example for a production use of interpolated summary tables, and the [Household Budget](/docs/examples/household-budget/) for inline results in prose.

### Named Tables and Arrays {#named-tables}

A markdown table preceded by `<!-- table: name (col1, col2, …) -->` becomes a named data source. Each declared column is an **array** — an ordered, homogeneous list of values. Calc blocks read a column with dot access (`rates.rate`), combine arrays element-wise (`rates.rate * rates.hc`, with scalars broadcast to every row), and reduce them with `sum`, `avg`, `min`, `max`, and `count`. Inside a markdown table row, `{{array_var}}` substitutes that row's element. Tables register in document order: only calc blocks below a table can read it. Cells that are not CalcMark literals are display-only text. See the [Named Tables & Arrays](user-guide/tables/) guide.

## Line Classification

### Classification Rules

Lines are classified in this order:

1. **BLANK** — Empty or only whitespace
2. **INDENTED CODE** → MARKDOWN — Line starts with 4+ spaces or a tab
3. **FENCED CODE BLOCK** → MARKDOWN — Lines between `` ``` `` or `~~~` fences (stateful; all content inside is Markdown regardless of what it looks like). **CalcMark fences are the exception:** when a closed fence's info-string is exactly `cm` or `calcmark` (e.g., `` ```cm ``, `` ```calcmark ``), its content is a **CALCULATION** block, in a `.cm` document and in Embedded mode alike. Inside a CalcMark fence every non-blank line is calc: a line that does not parse is an error, never prose. The fence lines themselves are not rendered. A fence that is not closed yet is ordinary Markdown. To deliberately render CalcMark code STATICALLY (as a syntax-highlighted code block, not as a live calc), use any other info-string — `` ```text ``, `` ```go ``, `` ```output `` all work and are the conventional escape hatch.
4. **MARKDOWN pattern** — Matches a known CommonMark construct:
   - Block-level: `#` (ATX heading), `>` (blockquote), `- ` / `* ` / `+ ` (unordered list), `digit.` (ordered list), `---` / `***` / `___` (horizontal rule), `===` / `---` (setext heading underline), `` ``` `` / `~~~` (fenced code fence)
   - Inline-level at start of line: `![` (image), `[text](url)` (inline link), `[id]: url` (link definition), `**text**` (bold formatting)
5. **CALCULATION** — Attempt to parse and validate:
   - Starts with a literal (number, currency, boolean)
   - Contains assignment (`=`)
   - Is a valid expression
   - All variables are defined (context-aware)
6. **MARKDOWN** (fallback) — Anything else

A `.cm` document can mix bare calculation lines with CalcMark fences. Scoping is the same as for any calculation: a fence sees the frontmatter and every variable defined above it (in bare lines or earlier fences), and nothing defined below it.

````text
days = 365

```cm
weeks = days / 7    -> 52.1 (sees `days` from above)
total = later + 1   -> error: undefined variable "later"
```

later = 5
````

### Context-Aware Classification

```calcmark {expect="error"}
x = 5
y = x + 10
z = unknown * 2
```

`z` refers to a variable that was never defined, so that line is reported as an `undefined variable` error rather than silently treated as prose.

### Edge Cases

| Input | Classification | Reason |
|-------|----------------|--------|
| `$100 budget` | ERROR | A currency followed by a word is reported as an error, not treated as prose |
| `-5 + 3` | CALCULATION | Negative number (no space after `-`) |
| `- 5` | MARKDOWN | Bullet list (space after `-`) |
| `+ item` | MARKDOWN | Unordered list (`+` marker with space) |
| `    x = 10` | MARKDOWN | Indented code block (4-space prefix) |
| `![alt](img.png)` | MARKDOWN | Image syntax |
| `[ref]: https://…` | MARKDOWN | Link definition |
| `x *` | MARKDOWN | Incomplete expression |
| `price = 100` on the line right after prose | CALCULATION | Calc lines never merge into the paragraph above or below; no blank line is needed |
| `average` | MARKDOWN | Not reserved, not in context |
| `avg` | MARKDOWN | Reserved keyword alone (not a valid expression) |

---

## Syntax & Grammar

### EBNF Grammar

The grammar below covers the core expression hierarchy. Natural language function syntax (described in [Natural Language Syntax](#natural-language-syntax)) is parsed at the Primary level but omitted here for clarity.

```
Statement       ::= Assignment | Expression
Assignment      ::= IDENTIFIER "=" Expression
Expression      ::= Or
Or              ::= And ("or" And)*
And             ::= Comparison ("and" Comparison)*
Comparison      ::= Additive (ComparisonOp Additive)*
ComparisonOp    ::= ">" | "<" | ">=" | "<=" | "==" | "!="
Additive        ::= Multiplicative (("+"|"-") Multiplicative | Conversion)*
                     ("as" ("napkin" | "precise" | "%" "of" Expression))?
Conversion      ::= ("in" | "to" | "as") UnitName (("/"|"per") UnitName)?
Multiplicative  ::= Exponent (("*"|"/"|"%") Exponent)*
                     ("per" TimeUnit)?
                     ("over" Expression)?
                     ("at" Expression "per" Expression ("with" Expression)?)?
Exponent        ::= ("not" | "-" | "+" | "~") Exponent | Postfix ("^" Exponent)?
Postfix         ::= Primary ("%" ("of" Expression)?)?
Primary         ::= Number | Currency | Quantity | Percentage
                   | Boolean | Date | Duration | Rate
                   | DirectiveRef | Identifier
                   | FunctionCall | "(" Expression ")"
FunctionCall    ::= FunctionName "(" (Expression ("," Expression)*)? ")"
DirectiveRef    ::= "@scale" | "@globals." IDENTIFIER | "@" IDENTIFIER
```

### Operator Precedence

From **highest** to **lowest**:

1. Parentheses `()`
2. Exponentiation `^` (right-associative)
3. Unary `not`, `-`, `+`, `~` (prefix)
4. Postfix `%`, `% of`
5. Multiplicative `*`, `/`, `%` (left-associative); postfix `per`, `over`, `at`
6. Additive `+`, `-` (left-associative); postfix `in`, `to`, `as`
7. Comparison `>`, `<`, `>=`, `<=`, `==`, `!=`
8. Logical AND `and` (left-associative)
9. Logical OR `or` (left-associative)

A conversion applies to the whole sum before it, so `1 km + 500 m in m` is `1,500 m`. See [Conversion and Postfix](#conversion-and-postfix).

Because `^` binds tighter than a leading minus, `-3^2` is `-(3^2)` = `-9`, as in math notation. Write `(-3)^2` for `9`. The exponent can carry its own sign: `2^-1` is `0.5`.

---

## Type System {#type-system}

### Data Types

| Type | Example | Internal |
|------|---------|----------|
| **Number** | `42`, `3.14`, `1,000` | Arbitrary-precision decimal |
| **Percentage** | `50%`, `8.25%` | Fractional decimal (0.5, 0.0825) |
| **Currency** | `$100`, `€50.99` | Symbol + decimal |
| **Boolean** | `true`, `false`, `yes`, `no` | Boolean |
| **Quantity** | `10 meters`, `5 kg`, `100 MB` | Value + unit |
| **Duration** | `5 days`, `2 weeks`, `1 year` | Value + time unit |
| **Rate** | `100 MB/s`, `$50/hour`, `1000 req/s` | Numerator / time unit |
| **Date** | `Jan 15 2025`, `today` | Calendar date |
| **Period** | `Q1`, `FQ2`, `this month`, `this fiscal quarter` | Calendar / fiscal span. **Structural type — full type-system integration is forthcoming.** Today, period-bearing keywords evaluate to `Date` (the period's start day). The `Period` type is defined in `spec/types/period.go` for a future PR that will plumb it through the interpreter. Period vs Duration distinction in function arguments and Period arithmetic semantics (`Period − Period`, `Period + Duration`, equality) are tracked as open design questions — see issues against [`go-calcmark`](https://github.com/CalcMark/go-calcmark/issues). |

### Type Compatibility

**Binary operations (preserve units):**

```text
Number + Number          -> Number
Currency + Number        -> Currency   ($100 + 5 = $105.00)
Number + Currency        -> Currency
Currency + Currency      -> Currency   (same currency only)
Currency + Currency      -> ERROR      (different currencies; say which one you want: $100 + €50 in USD)
Quantity + Quantity      -> Quantity   (compatible units)
Date + Duration          -> Date
Date - Date              -> Duration
Currency / Duration      -> Rate       ($1000 / 4 days = $250.00/day)
Rate * Duration          -> Currency or Quantity  (cancels the time unit: $20/hour * 3 days = $1,440.00)
Speed * Duration         -> Quantity   (60 mph * 2 hours = 120 mi)
Number * Rate            -> Rate       (3 * 10 MB/s = 30 MB/s)
Rate * Number            -> Rate       (still a rate: $389/month * 12 = $4,668.00/month)
Number / Rate            -> Number     (100 / (10/second) = 10)
```

This table is reference text, not a runnable snippet. Every example in parentheses evaluates as shown.

**Percentage widening:**

When a percentage appears in addition or subtraction with another type, it widens to a proportion of that value:

```calcmark
$100 + 15%
$100 - 15%
10 kg + 50%
15% of 200
```

In multiplication or standalone use, percentages behave as their decimal value (`50%` = `0.5`).

**Functions (drop units when mixed):**

```calcmark
avg($100, $200)
avg($100, €200)
```

`sqrt()` takes a plain number: `sqrt($100)` is an error.

**Type errors:**

```text
Boolean + Number    -> ERROR (no boolean arithmetic)
Quantity + Currency -> ERROR (incompatible types)
```

### Literals

#### Numbers

```
42              Valid integer
3.14            Valid decimal
1,000           Thousands separator (comma)
1_000_000       Thousands separator (underscore)
0.5             Leading zero
.5              Invalid (must have leading zero)
1.2.3           Invalid (multiple decimal points)
```

A number can be up to 100 characters long, not counting `_`. A longer one is an error on its line: `number literal exceeds maximum length of 100 characters`. Write very large numbers with a [suffix](#multiplier-suffixes) or in [scientific notation](#scientific-notation).

#### Multiplier Suffixes

```calcmark
10K
5M
2B
1.5T
1.5K
```

#### Scientific Notation

```calcmark
1.2e10
5e3
2.5e-2
```

A number means the same thing however it is written, so `1e6 ^ 0.5` and `1000000 ^ 0.5` are both `1,000`:

```calcmark
root = 1e6 ^ 0.5
```

#### Currency

Currency literals use either a prefix symbol or a postfix ISO 4217 code.

**Symbol syntax** (prefix only):

```
$100            USD
$1,000.50       With separators
€50             EUR
£25.99          GBP
¥1000           JPY
100$            Invalid (symbol must be prefix)
$ 100           Invalid (no space between symbol and number)
```

**Supported symbols:** `$` (USD), `€` (EUR), `£` (GBP), `¥` (JPY)

**ISO code syntax** (postfix):

Any 3-letter uppercase code works as a postfix currency identifier. Codes with a corresponding symbol display with that symbol; others display with the ISO code:

```calcmark
100 USD
50 EUR
25 GBP
1000 JPY
100 CHF
50 CAD
```

Semantic validation checks whether the code is a known ISO 4217 currency. Unknown codes produce an `invalid_currency_code` diagnostic. Currency conversion between different codes requires `exchange:` rates defined in [Frontmatter](#frontmatter).

#### Percentages

Percentages are their own type, stored as a decimal fraction internally:

```calcmark
50%
8.25%
15% of 200
10% off $200
```

`N% off` is the value after taking the discount, the same as `price - N%`. It works before the value (`10% off price`, `discount off price`) or after it with `*` or `-` (`price * 10% off`). On its own, or after `+` or `/`, it is an error that shows how to write it.

See [Type Compatibility](#type-compatibility) for percentage widening rules.

#### Booleans

Case-insensitive keywords:

```
true, false     Standard
yes, no         Natural language
t, f            Single letter
y, n            Single letter
True, FALSE     Any case
```

#### Quantities

```calcmark
10 meters
5 kg
100 MB
```

#### Custom Units

Any identifier following a number becomes a unit. CalcMark does not require units to be predefined — these are called custom units:

```calcmark
5 apples
1000 req/s
10 servers
```

Arithmetic with matching custom units preserves the unit:

```calcmark
5 apples + 3 apples
10 servers * 2
```

Mismatched custom units produce an error:

```calcmark {expect="error"}
5 apples + 3 oranges
```

#### Variables Beat Units {#variables-beat-units}

A name you defined is never read as a unit. After a slash, it divides; written straight after a number, it is an error that shows the multiplication you probably meant:

```calcmark
s = 10.28
average = 82
(95 - average) / s
```

The last line divides by `s` (1.26), not "per second". Writing a defined name straight after a number is an error:

```calcmark {expect="error"}
x = 5
3x + 5
```

The word `per` always makes a rate (`100 MB per s`), and a conversion target (`in meters`) is always a unit. A variable defined further down does not change lines above it.

A unit attaches to a number, not to a name. To give a plain number a unit, multiply by one of that unit. Writing the unit after the name leaves the line as prose, with a warning that shows the fix:

```calcmark
nights = 30 / 2
stay = nights * 1 days
checkout = today + stay
```

Here `stay` is 15 days. Written as `nights days`, the line stays prose and carries a warning:

```text
nights days      -> warning: did you mean "nights * 1 days"?
(nights) days    -> warning: did you mean "nights * 1 days"?
$nights          -> warning: did you mean "nights * $1"?
nights in days   -> error: ... to make it days, write nights * 1 days
nights per day   -> error: ... to make it 15 per day, write nights * 1 per day
```

Inside a ```` ```cm ```` fence, `nights days` is an error with the same suggestion.

#### Rates

```calcmark
100 MB/s
$50/hour
1000 req/s
$120000/year
```

#### Dates

```calcmark
Jan 15 2025
Dec 25 2025
today
tomorrow
yesterday
```

#### Durations

```calcmark
5 days
2 weeks
3 months
1 year
```

#### Identifiers

- Must start with letter, underscore, or Unicode character (not digit)
- Can contain letters, digits, underscores, Unicode, emoji
- Cannot be reserved keywords or constants
- Spaces NOT allowed (use underscores)
- Up to 256 characters

```
x               Valid
salary          Valid
tax_rate        Valid (use underscores, not spaces)
_private        Valid (underscore prefix)
123abc          Invalid (cannot start with digit)
my budget       Invalid (spaces not allowed, use my_budget)
avg             Invalid (reserved keyword)
PI              Invalid (reserved constant)
```

### Mathematical Constants

Built-in constants (read-only, case-insensitive):

| Constant | Value |
|----------|-------|
| `PI`, `pi` | `3.141592653589793` |
| `E`, `e` | `2.718281828459045` |
| `AVOGADRO` | `6.02214076e23 /mol` (particles per mole, exact) |

Constants cannot be assigned. `PI = 3` is an error; use constants in expressions instead:

```calcmark
radius = 5
area = PI * radius ^ 2
```

---

## Operators {#operators}

### Arithmetic

| Operator | Name | Example | Result | Associativity |
|----------|------|---------|--------|---------------|
| `^` | Exponent | `2 ^ 3` | `8` | Right |
| `*` | Multiply | `3 * 4` | `12` | Left |
| `/` | Divide | `10 / 2` | `5` | Left |
| `%` | Modulus | `10 % 3` | `1` | Left |
| `+` | Add | `5 + 3` | `8` | Left |
| `-` | Subtract | `5 - 3` | `2` | Left |

`×` and a lone `x` between two values also multiply (`$35 x 18`, `3 × 4`), and `÷` divides (`12 ÷ 4`). An `x` that is not between two values stays a name or a unit. If you also have a variable called `x`, `3 x 4` still multiplies and a note on the line points out that `*` is clearer.

Dividing by zero is an error on that line, whatever is being divided. The lines that don't use it keep their results:

```calcmark {expect="error"}
flour = 5 kg
each = flour / 0
double = flour * 2
```

Exponents run from `-1000` to `1000`:

```calcmark
doubled = 2 ^ 10
two_years_daily = (1 + 5% / 365) ^ 730
```

Past that, the line is an error instead of a number too big to use: `2 ^ 1001` gives `exponent 1001 exceeds maximum allowed magnitude (1000)`. A power whose answer has more than 10,000 digits before the decimal point is an error too, and digits after the point are rounded at the 10,000th. For growth over more periods, [`compound`](#growth) takes up to 10,000.

### Size of a result

Every result follows the same size limit as a power. A value with more than 10,000 digits before the decimal point is an error on its own line, `the result has more than 10000 digits`, and digits after the point are rounded at the 10,000th. Lines that don't use the value keep their results:

```calcmark {expect="error"}
fine = 1e6000 / 1e5998
too_big = 1e6000 * 1e6000
still_fine = fine + 1
```

A few functions estimate with ordinary floating-point numbers, which end at about 1.8e308: `capacity`, `read` and `transfer_time` answer larger ones with `the number is too large for this calculation`.

A document can have any number of calculations in a row. One line can hold up to 10,000 names, numbers and signs; a longer one isn't calculated, and the lines around it are.

### Comparison

| Operator | Name | Example | Result |
|----------|------|---------|--------|
| `>` | Greater than | `5 > 3` | `true` |
| `<` | Less than | `5 < 3` | `false` |
| `>=` | Greater or equal | `5 >= 5` | `true` |
| `<=` | Less or equal | `5 <= 3` | `false` |
| `==` | Equal | `5 == 5` | `true` |
| `!=` | Not equal | `5 != 3` | `true` |

### Logical

| Operator | Name | Example | Result |
|----------|------|---------|--------|
| `and` | Logical AND | `true and false` | `false` |
| `or` | Logical OR | `true or false` | `true` |
| `not` | Logical NOT | `not true` | `false` |

Case-insensitive: `AND`, `and`, `And` all work.

### Unary

| Operator | Name | Example | Result |
|----------|------|---------|--------|
| `-` | Negation | `-5` | `-5` |
| `+` | Plus | `+5` | `5` |
| `not` | Logical NOT | `not true` | `false` |

### Conversion and Postfix

| Operator | Name | Example | Result |
|----------|------|---------|--------|
| `in` | Unit conversion | `10 meters in feet` | `32.81 feet` |
| `to` | Unit conversion, same as `in` | `10 miles to km` | `16.09 km` |
| `as` | Unit conversion, same as `in`, or display modifier | `1 mile as km`, `1234567 as napkin` | `1.61 km`, `~1.2M` |
| `~` | Estimate one value (prefix); see [`~` versus `as napkin`](#tilde-vs-napkin) | `~1234 + 5678` | `6,878` |
| `per` | Rate denominator | `100 MB per day` | `100 MB/day` |
| `over` | Accumulation | `100 MB/s over 1 day` | `8.64 TB` (data units are decimal: 1 TB = 1000 GB) |
| `at...per` | Capacity | `10 TB at 2 TB per disk` | `5 disk` |
| `% of` | Percentage of | `15% of 200` | `30` |
| `as % of` | Ratio as percentage | `$100 as % of $500` | `20%` |
| `% off` | Price after a discount | `10% off $200` | `$180` |
| `from` | Date offset | `2 days from today` | *(date)* |

`in`, `to` and `as` convert everything before them in a sum, and the sum can carry on afterwards. Use parentheses to convert only one part:

```calcmark
---
calcmark:
  exchange:
    EUR_USD: 1.10
    USD_GBP: 0.80
---

whole_sum = 1 km + 500 m in m
two_currencies = $100 + €50 in USD
carries_on = 10 USD to GBP + 1 GBP
one_part = 1 km + (500 m in cm)
```

`whole_sum` is `1,500 m`, `two_currencies` is `$155.00` (each amount is converted, then added), `carries_on` is `£9.00` and `one_part` is `1.5 km`.

### Assignment

| Operator | Name | Example | Effect |
|----------|------|---------|--------|
| `=` | Assign | `x = 5` | Stores 5 in variable x |

### Type Arithmetic Rules {#type-arithmetic-rules}

Not every combination of types can be multiplied or divided. CalcMark
follows **dimensional analysis**: the result of an operation must have a
meaningful type.

| Expression | Result | Why |
|-----------|--------|-----|
| `$100 + $50` | `$150` | Adding prices is natural |
| `$100 - $50` | `$50` | Subtracting prices is natural |
| `$100 * 5` | `$500` | Scaling a price by a number |
| `$100 / 5` | `$20` | Splitting a price evenly |
| `$100 * $50` | **error** | "Square dollars" isn't a real unit |
| `$100 / $50` | `2` | Same currency divides to a plain ratio |
| `10 kg + 5 kg` | `15 kg` | Adding quantities is natural |
| `10 kg * 3` | `30 kg` | Scaling a quantity by a number |
| `10 kg * 5 kg` | **error** | "Square kilograms" isn't a real unit |
| `10 kg / 5 kg` | `2` | Same kind divides to a plain ratio |
| `1 km / 250 m` | `4` | Units are converted first |
| `2 hours / 30 minutes` | `4` | Durations too |
| `10 km / 5 kg` | **error** | Different kinds have no ratio |
| `1 km > 500 m` | `true` | Same-kind amounts compare after converting |
| `max(2 hours, 90 minutes)` | `2 hours` | `min` and `max` compare the same way |

**To get a percentage**, use `as % of`:

```
profit_margin = operating_income as % of total_revenue
```

This returns a `Percentage` type (e.g., `41.01%`). Both values must be
the same type — you can't compute `$100 as % of 50 kg`.

For a raw number ratio, divide the two amounts: `operating_income / total_revenue` is a plain number when both are in the same currency. `number()` strips the type from one value when you need to mix kinds:

```
ratio = operating_income / total_revenue
```

**Which side you wrap matters.** `number()` strips the unit or currency, returning a plain number. The arithmetic rules then determine the result type:

| Expression | Result | Why |
|-----------|--------|-----|
| `$100 / number($50)` | `$2.00` | currency / number = currency |
| `number($100) / number($50)` | `2` | number / number = plain number |
| `number($100) / $50` | error | number / currency is not defined |

**Don't over-wrap.** If a value is already a plain number (from a previous `number()` call, or because it was never typed), wrapping it again is harmless but noisy. Only wrap typed values (currency, quantity) that need their type stripped.

**Wrapping in the web editor.** In the CalcMark web editor at [calcmark.app](https://calcmark.app), put the cursor just before an existing value and type `number(`, or pick `number` from the suggestions. The editor wraps the value that follows, so `time = distance / speed` becomes `time = number(distance) / speed`. Only the next value is wrapped, together with its unit (`number(100 km)`), never the rest of the expression. Press Esc straight away to get the `number(10 kg)` placeholder instead. Other functions that take a single value, such as `sqrt`, work the same way.

The same rule applies to fractions with units:

| Expression | Result | Why |
|-----------|--------|-----|
| `2/3 cup + 1/4 cup` | `11/12 cup` | Adding quantities |
| `2/3 cup * 3` | `2 cup` | Scaling by a number |
| `2/3 cup * 1/3 cup` | **error** | Square cups isn't real |
| `2/3 cup / 1/3 cup` | `2` | Same unit divides to a ratio |
| `1/3 * $200` | `$66.67` | Dimensionless fraction scales currency |

#### Fractions vs Division

CalcMark uses whitespace to disambiguate fractions from division:

- `1/3` — fraction (no spaces around `/`)
- `1 / 3` — division (spaces around `/`)
- `a/b` where `a` and `b` are variables — always division

Only literal integers without spaces produce fractions.

---

## Reserved Keywords

These words **cannot** be used as variable names.

### Logical Operators

```
and, or, not
```

Case-insensitive: `AND`, `and`, `And` all work.

### Control Flow (Reserved for Future)

```
if, then, else, elif, end
for, while
return, break, continue
let, const
```

### Function Names

All built-in function names are reserved:

```
avg, sum, min, max, count, sqrt, number, round, ceil, floor, abs,
accumulate, convert_rate, capacity, downtime, rtt, throughput,
transfer_time, read, seek, compress, compound, grow, depreciate
```

### Language Keywords

```
in, as, of, per, over, at, from, with, napkin, precise
```

### Contextual Keywords

These words have special meaning in specific syntactic positions but are not reserved as variable names:

```
by, compounded, to, monthly, quarterly, weekly, daily, yearly
```

```calcmark
compound $1000 by 5% monthly over 10 years
compound $1000 by 5% compounded monthly over 10
depreciate $50000 by 15% over 5 to $5000
```

Bare frequency adverbs (`monthly`, `quarterly`, `weekly`, `daily`, `yearly`) are shorthand for `compounded monthly`, `compounded quarterly`, etc.

---

## Functions {#functions}

{{< feature-table category="function" >}}

For detailed examples of every function, including natural language syntax forms, see the [User Guide: Function Reference](/docs/user-guide/functions/#function-reference).

### Unit Handling in Functions

**Same units are preserved:**

```calcmark
avg($100, $200, $300)
sum($100, $200, $300)
```

**Mixed units are dropped:**

```calcmark
avg($100, €200)
average of $50, €100, £150
```

---

## Natural Language Syntax {#natural-language-syntax}

CalcMark supports natural language forms for many functions. These are equivalent to the function-call syntax. Arguments can be literal values (`100 MB`) or variable references (`data`).

| Pattern | Equivalent |
|---------|------------|
| `average of X, Y, Z` | `avg(X, Y, Z)` |
| `sum of X, Y, Z` | `sum(X, Y, Z)` |
| `square root of X` | `sqrt(X)` |
| `X over Y` | `accumulate(X, Y)` |
| `X at Y per Z` | `capacity(X, Y, Z)` |
| `X at Y per Z with W% buffer` | `capacity(X, Y, Z, W%)` |
| `read X from Y` | `read(X, Y)` |
| `compress X using Y` | `compress(X, Y)` |
| `transfer X across Y Z` | `transfer_time(X, Y, Z)` |
| `compound X by Y% over Z` | `compound(X, Y%, Z)` |
| `compound X by Y% monthly over Z` | `compound(X, Y%, Z, monthly)` |
| `compound X by Y% per P over Z` | `compound(X, Y%, Z, P)` |
| `compound X by Y% compounded F over Z` | `compound(X, Y%, Z, compounded F)` |
| `grow X by Y over Z` | `grow(X, Y, Z)` |
| `depreciate X by Y% over Z` | `depreciate(X, Y%, Z)` |
| `depreciate X by Y% over Z to W` | `depreciate(X, Y%, Z, W)` |

See the [User Guide: Natural Language Syntax](/docs/user-guide/functions/#natural-language-syntax) for the complete reference table with examples.

---

## Napkin Math {#as-napkin}

The `as napkin` modifier keeps exactly **2 significant figures** of a value, whatever its size (`1234567` → `~1.2M`, `8734` → `~8.7K`, `0.012345` → `~0.012`), picks a friendlier unit for quantities, and marks numbers, quantities and currencies with a leading `~`. Unlike `round`, `ceil` and `floor`, which round to a fixed number of decimal places, napkin's precision scales with the value. See the [User Guide: Napkin Math](/docs/user-guide/formatting/#napkin-math) for examples.

**Syntax:**

- `expression as napkin` rounds the **result** of the whole calculation before it.
- `~value` rounds **only the value it touches**, before the rest of the calculation uses it.

### `~` versus `as napkin` {#tilde-vs-napkin}

The two round the same way but at different points, so the position of `~` changes the answer:

| You write | You see | What gets rounded |
|---|---|---|
| `$1234 * 128` | `$157,952.00` | Nothing |
| `$1234 * 128 as napkin` | `~$160K` | The result, after multiplying |
| `~($1234 * 128)` | `~$160K` | The result, because the parentheses hold the whole calculation |
| `~$1234 * 128` | `$153,600.00` | The price, before multiplying: `$1,200 * 128` |
| `$1234 * ~128` | `$160,420.00` | The quantity, before multiplying: `$1,234 * 130` |

- `~x` means `(x as napkin)`, parentheses included. `~price * qty` is `(price as napkin) * qty`, not `price * qty as napkin`.
- `~` binds like a unary minus: tighter than `*`, `/`, `+`, `-` and unit conversion, looser than `^`. `~1234 ^ 2` rounds the square.
- A result shows a leading `~` only when the result itself was rounded. A result built from a `~` value is shown as an ordinary number.
- `~` must touch its value (`~1200`, `~$5K`, `~daily_posts`, `~(a * b)`, `~avg(a, b)`). `~ 1200` with a space and `~~` (markdown strikethrough) are not calculations.

**Works with:** Number, Quantity, Currency, Duration, Rate

**The rounded value is the stored value**: later lines that use an estimate calculate with the rounded figure. With `rough = 1234567 as napkin`, `rough * 2` is `2.4M`, not `2.469M`.

---

## Precise Display {#as-precise}

The `as precise` modifier shows full float precision, skipping all display rounding. This is the opposite of `as napkin` and is useful when you need exact values from unit conversions.

**Syntax:** `expression as precise`

Can be chained after a unit conversion: `10 meters as feet as precise`

**Works with:** Number, Quantity, Currency, Duration, Rate

---

## Rates {#rates}

Rates are defined using slash syntax (e.g., `100 MB/s`, `$50/hour`). See the [User Guide: Rates](/docs/user-guide/formatting/#rates) for rate accumulation with `over` and rate conversion.

### Rate Arithmetic

Multiplication with a rate is **commutative**: the rate stays a rate whichever side it is on, and a duration or quantity cancels against the rate's denominator whichever side it is on.

| Expression | Left | Right | Result | Why |
|---|---|---|---|---|
| `rate * 3` | Rate | Number | **Rate** | Scaling |
| `3 * rate` | Number | Rate | **Rate** | Scaling (same as above) |
| `rate * 3 days` | Rate | Duration | **Currency / Quantity** | Time unit cancels (days convert to the rate's unit) |
| `3 days * rate` | Duration | Rate | **Currency / Quantity** | Same as above |
| `rate / 2` | Rate | Number | **Rate** | Scaling |
| `rate / rate` | Rate | Rate | **Number** | Same-unit ratio |
| `$1,000 / rate` | Currency / Quantity | Rate | **Duration** | How long the amount lasts at that rate |
| `100 / rate` | Number | Rate | **Number** | Widened: the rate's amount is used, its time unit dropped |

```text
rate = $20/hour
scaled  = 8 * rate                -> $160.00/h   (Rate — same as rate * 8)
earned  = 3 days * rate           -> $1,440.00   (3 days = 72 hours, times $20/hour)
per_day = rate * 8 hours/day      -> $160.00/day
hours   = $1,000 / rate           -> 50 hours
```

An amount of the same kind divided by a rate per unit of time is a duration in the rate's time unit. A speed counts as a rate:

```text
cash = $420k
burn = $31k/month
runway = cash / burn              -> 13.55 months
drive  = 635 miles / 65 mph       -> 9.77 hours
```

An amount of a different kind (`5 kg / ($10/hour)`) is an error.

When a duration is converted to the rate's time unit during cancellation (days into hours, a year into weeks), the result carries an informational note stating the conversion, e.g. `3 days = 72 hours (rate is per hour)`. If you meant a working day rather than a 24-hour day, write the hours explicitly: `rate * 8 hours/day * 3 days`.

**Widening** — dropping the rate's time denominator and using only its amount — now applies only when a rate is the **right** operand of `/`: `100 / (10/second)` reads as "100 divided by 10". Widening does not affect `accumulate()`, `over`, or `per`.


---

## Date Arithmetic {#dates}

CalcMark supports date literals (`Jan 15 2025`, `today`), duration arithmetic, and the `from` keyword.

{{< feature-table category="date" >}}

See the [User Guide: Date Arithmetic](/docs/user-guide/formatting/#date-arithmetic) for details.

---

## Network Functions {#network}

CalcMark provides functions for network planning — latency estimation, throughput lookup, and transfer time calculation.

{{< feature-table category="network" >}}

See the [User Guide: Network Functions](/docs/user-guide/functions/#network-functions) for scope tables and examples.

---

## Storage Functions {#storage}

CalcMark provides functions for storage planning — read throughput, seek latency, and compression estimation.

{{< feature-table category="storage" >}}

See the [User Guide: Storage Functions](/docs/user-guide/functions/#storage-functions) for device type tables and examples.

---

## Compression {#compression}

{{< feature-table category="compression" >}}

---

## Growth Functions {#growth}

CalcMark provides `compound`, `grow`, and `depreciate` for modeling growth and depreciation over time.

{{< feature-table category="function" subcategory="Growth" >}}

### Compound Growth

**Simple compound growth** -- `A = P(1+r)^t`, compounding once per year. The 3rd argument is years:

```calcmark
compound($1000, 5%, 10)
compound(500 customers, 20%, 12)
```

**Financial compounding** -- `A = P(1+r/n)^(nt)`, compounding multiple times per year. Triggered by a frequency adverb (`monthly`, `quarterly`, `weekly`, `daily`, `yearly`):

```calcmark
compound($1000, 5%, 10, monthly)
compound($1000, 5%, 10, quarterly)
compound($1000, 5%, 24 months, monthly)
```

**Natural language forms:**

```calcmark
compound $1000 by 5% over 10
compound $1000 by 5% monthly over 10 years
compound $1000 by 5% per month over 12
```

**Period count.** Periods run from 0 to 10,000. Compounding zero times gives back the principal:

```calcmark
compound($1000, 5%, 0)
```

A negative count is an error: `compound($100, 5%, -5)` gives `compound periods must be non-negative, got -5`. To work out what a future amount is worth today, divide by the growth instead:

```calcmark
worth_today = $1000 / (1 + 5%) ^ 10
```

The frequency adverb controls how many times per year the rate is applied. Without it, the rate compounds once per year. With `monthly`, the annual rate is split into 12 applications per year.

### Linear Growth

```calcmark
grow($500, $100, 36)
grow 100 by 20 over 5
```

### Depreciation

```calcmark
depreciate($50000, 15%, 5)
depreciate($50000, 15%, 20, $5000)
depreciate $50000 by 15% over 5
depreciate $50000 by 15% over 5 to $5000
```

See the [User Guide: Growth Functions](/docs/user-guide/functions/#growth-functions) for the full argument reference.

---

## Validation & Diagnostics {#diagnostics}

### Diagnostic Levels

| Severity | Meaning |
|----------|---------|
| **Error** | Prevents evaluation, line becomes MARKDOWN |
| **Warning** | Line evaluates but issue is noted |
| **Hint** | Suggestion or style recommendation |

### One bad line {#one-bad-line}

An error on one line of a calc block costs only that line. If a calculation line fails to parse, for example `100 /` while you are still typing, it gets a `parse_error` diagnostic and no value. The other lines in the block keep their values, later blocks can still use the variables they define, and `scale` and `convert_to` still apply to them.

```text
100 /        -> parse_error, no value
a = 22       -> 22
f = a * 2    -> 44
```

The same goes for a line that parses but can't be calculated, such as a sum of unlike units. Here `a` and `b` keep their results, `s` says "can't add kg and meters: they measure different things", and `t` says that it depends on `s`:

```calcmark {expect="error"}
a = 2
s = 10 kg + 5 meters
b = a * 3
t = s * 2
```

A line that does not parse is Markdown, even when it looks like an assignment: `cm` and the interpreter classify `time = number(distance / speed` as text and add a `LIKELY_CALCULATION` warning on that line. Editors can ask for one exception while you type. The language server accepts a `calcmark/activeLine` notification with the caret's line, and while the caret is on a half-typed assignment that is still incomplete at the end of the line, that line stays in its calc block with a `parse_error`, so it does not flip between calculation and Markdown on every keystroke. Once the caret leaves, a line that still does not parse is Markdown again. Assignment-shaped prose such as `x = the thing we want` breaks the grammar in the middle of the line and stays Markdown either way.

Fenced code blocks in other languages are never checked. A line such as `x = 5 thanks for this` inside a ` ```go ` block, or a block with no language, gets no warning. A `cm` block that isn't closed yet still gets them, because it is CalcMark being typed.

An incomplete line that does not look like a calculation at all, such as `x *`, is classified as Markdown instead (see [Edge Cases](#edge-cases)).

### Diagnostic Codes

| Code | Severity | Description |
|------|----------|-------------|
| `parse_error` | Error | Line inside a calc block does not parse; only that line loses its value |
| `type_mismatch` | Error | Incompatible types in operation |
| `division_by_zero` | Error | Division or modulus by zero |
| `invalid_currency_code` | Error | Unsupported currency symbol |
| `incompatible_currencies` | Error | Mixed currency codes without exchange rate |
| `incompatible_units` | Error | A sum or difference of units that measure different things, such as `10 kg + 5 meters`; only that line loses its value |
| `unsupported_unit` | Error | Unit not recognized for conversion |
| `invalid_date` | Error | Invalid date literal |
| `invalid_month` | Error | Month name or number out of range |
| `invalid_day` | Error | Day out of range for the given month |
| `invalid_year` | Error | Invalid year value |
| `invalid_leap_year` | Error | Feb 29 in a non-leap year |
| `invalid_date_operation` | Error | Invalid operation on date types |
| `invalid_directive` | Error | Invalid `@` directive reference |
| `undefined_global` | Error, or Hint on a text line | `@name` or `@globals.name` references undefined global |
| `missing_frontmatter` | Warning | Directive requires frontmatter section |
| `undefined_variable` | Warning | Variable used before definition |
| `variable_redefinition` | Warning | Variable assigned more than once |
| `mixed_base_units` | Hint | Mixing binary (KiB) and decimal (KB) data units |
