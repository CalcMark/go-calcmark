---
title: "Formatting & Display"
weight: 5
---

CalcMark offers several formatting and display features for rates, dates, napkin-math estimates, precise values, capacity planning, multiplier suffixes, and percentages.

### Rates and the `over` keyword {#rates}

#### Rate Literals

Create rates using the slash syntax:

```calcmark
net_bandwidth = 100 MB/s
salary = $120000/year
load = 1000 req/s
```

#### Rate Accumulation with `over`

Use `over` to calculate the total from a rate over time:

```calcmark
link_speed = 100 MB/s
daily_transfer = link_speed over 1 day

hourly_rate = $75/hour
daily_earnings = hourly_rate over 8 hours
```

#### Rate Conversion

Convert rates to different time units using `convert_rate()`:

```calcmark
convert_rate(1000 req/s, minute)
convert_rate($120000/year, month)
```

#### Rate Arithmetic Widening

When you multiply or divide **by** a rate (rate on the right), CalcMark drops the time denominator and uses the rate's amount. This is called **widening** -- the rate widens into a plain quantity.

When the rate is on the **left** side, it stays a rate. This lets you scale rates naturally with `rate * number`.

```text
posts_rate = 2 posts/week
scaled = posts_rate * 3           -> 6 posts/week  (rate * number → rate)
total  = 3 * posts_rate           -> 6 posts       (number * rate → quantity)
```

The rule is simple: **left operand wins**. If you start with a rate, you get a rate. If you start with a number or quantity and multiply by a rate, you get a number or quantity.

See the [Language Reference: Rate Arithmetic Widening](/docs/language-reference/#rate-arithmetic-widening) for the full type dispatch table.

### Date Arithmetic {#date-arithmetic}

#### Date Literals

```calcmark
project_start = Jan 15 2025
christmas = Dec 25 2025
today_date = today
```

CalcMark recognizes `today`, `tomorrow`, and `yesterday` as date keywords.

#### Duration Arithmetic

```calcmark
project_start = Jan 15 2025
duration = 12 weeks
project_end = project_start + duration

deadline = Jun 1 2025
launch = deadline - 2 weeks
```

#### The `from` Keyword

```calcmark
7 days from Jan 1 2025
2 weeks from today
```

### How Results Are Displayed {#result-display}

Results show the digits you need to check them:

- **Numbers below a million** are shown in full with thousands separators, to at least two decimal places and four significant figures: `5,024.97`, `16.47`, `3.142`, `0.001234`.
- **A million and up** use a compact suffix with up to three decimals: `2.35M`, `1.235M`, `23.3T`.
- **Very small or very large numbers** use e-notation you can type back in: `1.6e-19`, `6.022e23`.
- **Money** is shown in full with the currency's decimal places (`$2,500,000.00`). A price below one cent keeps two significant figures: `$0.008`.
- **Percentages** keep up to two decimals (`8.25%`, `33.33%`).

`as napkin` asks for a rough figure instead, as described next.

### Napkin Math {#napkin-math}

`as napkin` turns a value into a rough estimate. It does three things:

1. **It keeps exactly 2 significant figures**, however big or small the value is. The first two digits that aren't zero survive and everything after them is rounded away.
2. **It changes the stored value, not only the display.** A later line that uses the estimate calculates with the rounded figure.
3. **It picks a friendlier unit** for quantities, and shows a leading `~` on numbers, quantities and currencies to say the result is approximate.

**Syntax:** `expression as napkin`, or `~value`

**Works with:** Number, Quantity, Currency, Duration, Rate. Durations and rates are rounded the same way but show no `~`.

| You write | You see | Why |
|---|---|---|
| `1234567 as napkin` | `~1.2M` | 2 significant figures: 1,200,000 |
| `8734 as napkin` | `~8.7K` | 8,700 |
| `1250 as napkin` | `~1.3K` | halves round away from zero |
| `47.6 as napkin` | `~48` | |
| `0.012345 as napkin` | `~0.012` | leading zeros don't count as figures |
| `432000 MB as napkin` | `~430 GB` | rounded, then a friendlier unit |
| `$1234567 as napkin` | `~$1.2M` | |

```calcmark
432000 MB as napkin
100 MB/s over 30 days as napkin
$1234567 as napkin
```

Because the rounded value is stored, an estimate stays an estimate downstream:

```calcmark
exact = 1234567
rough = exact as napkin
twice_exact = exact * 2
twice_rough = rough * 2
```

`twice_exact` is 2.469M and `twice_rough` is 2.4M, because `rough` holds 1,200,000. Keep the exact value in its own name, as `exact` is here, and estimate only the lines you show.

#### Napkin versus `round`, `ceil` and `floor` {#napkin-vs-round}

`round`, `ceil` and `floor` round to a fixed number of decimal places that you choose (or to tens, hundreds and so on with a negative number), so how many figures survive depends on the size of the value. Napkin always keeps 2 significant figures, so it scales: `round(8734, -2)` is `8,700`, but the same call turns `123` into `100`, while `123 as napkin` is `~120`. The rounding functions also never mark a result as approximate and never change its unit. Use them when the rule is fixed (whole cents, whole boxes). Use napkin for a quick sense of scale.

This is useful for quick back-of-the-envelope calculations where exact precision is not needed.

#### The `~` shorthand {#napkin-tilde}

Write `~` right before a value as a shorthand for `as napkin` on that value. `~1234567` is `1234567 as napkin`, and `~daily_posts` is `daily_posts as napkin`.

```calcmark
daily_posts = 1143000
estimate = ~daily_posts
budget = ~$1234567
```

The `~` must touch the value: `~ 1200` with a space is not a calculation. Like a minus sign, it applies only to the value right after it, so `~1000 * 3` estimates the 1000 and then multiplies. Wrap a whole expression in parentheses to estimate the result: `~(1000 * 3)`. A `~~` pair is markdown strikethrough, never a double estimate.

`~` rounds exactly like `as napkin`: 2 significant figures, and the rounded value is what later lines use.

### Precise Display {#precise-display}

The `as precise` modifier is the opposite of `as napkin`. It shows full float precision, skipping all display rounding. This is useful when you need exact values from unit conversions.

**Syntax:** `expression as precise`

```calcmark
10 meters as feet
10 meters as feet as precise
```

Explicit unit conversions are rounded by default for readability. Use `as precise` when you need the exact value.

### Capacity Planning {#capacity-planning}

Use the `at...per` syntax to calculate how many units you need:

```calcmark
disks = 10 TB at 2 TB per disk
servers = 10000 req/s at 450 req/s per server
servers_buffered = 10000 req/s at 450 req/s per server with 20% buffer
```

### Multiplier Suffixes {#multiplier-suffixes}

Use K, M, B for large numbers:

```calcmark
users = 10M
revenue = $5B
requests = 100K
```

### Percentages {#percentages}

Percentages work naturally in calculations:

```calcmark
price = $100
discount = 20%
sale_price = price * (1 - discount)

tax_rate = 8.25%
tax = price * tax_rate
```
