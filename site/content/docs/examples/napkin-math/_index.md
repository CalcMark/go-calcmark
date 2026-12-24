---
title: "Napkin Math"
summary: "Quick estimation with human-readable rounding using 'as napkin'."
weight: 40
calcmark_build: progressive
---

From {{< repo-file path="testdata/eval/success/features/napkin.cm" >}}.

## Basic Numbers

`as napkin` rounds to 2 significant figures and adds human-readable suffixes.

```calcmark
small_num = 47 as napkin
medium_num = 8734 as napkin
```

## Thousands

```calcmark
thousands = 347234 as napkin
twelve_k = 12500 as napkin
```

## Millions

```calcmark
million = 1234567 as napkin
two_million = 2347000 as napkin
```

## Billions

```calcmark
billion = 1500000000 as napkin
five_b = 5000000000 as napkin
```

## Trillions

```calcmark
trillion = 1234000000000 as napkin
```

## Negative Numbers

```calcmark
neg_million = -1234567 as napkin
neg_thousand = -8734 as napkin
```

## With Quantities

```calcmark
bandwidth = (100 MB/s * 3600) as napkin
storage = (10 TB + 5 TB) as napkin
```

## In Calculations

```calcmark
load = 10000 req/s as napkin
capacity = 450 req/s as napkin
```

## One Value or the Whole Result

`as napkin` rounds the result of the whole calculation. `~` in front of a value rounds only that value, before the calculation uses it:

| You write | You see | What gets rounded |
|---|---|---|
| `$1234 * 128` | `$157,952.00` | Nothing |
| `$1234 * 128 as napkin` | `~$160K` | The result, after multiplying |
| `~($1234 * 128)` | `~$160K` | The result, because the parentheses hold the whole calculation |
| `~$1234 * 128` | `$153,600.00` | The price, before multiplying: `$1,200 * 128` |
| `$1234 * ~128` | `$160,420.00` | The quantity, before multiplying: `$1,234 * 130` |

```calcmark
price = $1234
quantity = 128
rough_total = price * quantity as napkin
from_rough_price = ~price * quantity
from_rough_quantity = price * ~quantity
```

See [`~` versus `as napkin`](/docs/user-guide/formatting/#napkin-tilde) for when to use each.

### What This Demonstrates

- `as napkin` rounds the result to 2 significant figures
- `~value` rounds one input to 2 significant figures
- Human-readable suffixes: K, M, B, T
- Works with negative numbers
- Works with unit quantities and rates
- Useful for quick estimation and back-of-envelope calculations
