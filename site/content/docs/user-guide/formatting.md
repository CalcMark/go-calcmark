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

**Syntax:** `expression as napkin` rounds the result of the whole calculation. `~value` rounds only that value, before the calculation uses it. [See how they differ](#napkin-tilde).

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

#### `~` rounds one value, `as napkin` rounds the result {#napkin-tilde}

Both keep 2 significant figures. They differ in what they round, so they can give different answers on the same line:

- **`~` marks one value as approximate.** It works like writing "about" in front of a number: `~$1234` is "about $1,200". The value is rounded first, and the rest of the calculation uses the rounded value. Its position matters.
- **`as napkin` applies to the whole calculation before it.** Everything is worked out with exact values, and only the result is rounded. It goes at the end of the line.

| You write | You see | What gets rounded |
|---|---|---|
| `$1234 * 128` | `$157,952.00` | Nothing |
| `$1234 * 128 as napkin` | `~$160K` | The result, after multiplying |
| `~($1234 * 128)` | `~$160K` | The result, because the parentheses hold the whole calculation |
| `~$1234 * 128` | `$153,600.00` | The price, before multiplying: `$1,200 * 128` |
| `$1234 * ~128` | `$160,420.00` | The quantity, before multiplying: `$1,234 * 130` |

The same thing with named values:

```calcmark
price = $1234
quantity = 128
rough_total = price * quantity as napkin
from_rough_price = ~price * quantity
from_rough_quantity = price * ~quantity
```

**Which one to use:** put `~` on an input you are unsure of, such as a guessed price. Put `as napkin` at the end when the inputs are right and you only want a rough answer.

**A result shows `~` only when the result itself was rounded.** `~$1234 * 128` shows `$153,600.00` with no `~`, even though it was built from an estimated price. To mark that result as approximate too, add `as napkin` to the end of the line.

**How far `~` reaches:** like a minus sign, it applies to the value right after it.

| You write | You see | What `~` covers |
|---|---|---|
| `~1234 + 5678` | `6,878` | `1234` |
| `~(1234 + 5678)` | `~6.9K` | The sum in parentheses |
| `~avg(1234, 5678)` | `~3.5K` | The function's result |
| `avg(~1234, 5678)` | `3,439` | The first input only |
| `~1234 km in miles` | `745.65 miles` | `1234 km`, before converting |

On a single value there is nothing else to round, so `~1234567` and `1234567 as napkin` are the same.

The `~` must touch the value: `~ 1200` with a space is not a calculation. A `~~` pair is markdown strikethrough, never a double estimate.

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
