---
title: "Currency & Exchange Rates"
weight: 2
---

CalcMark supports currency values and conversion between currencies using exchange rates defined in YAML frontmatter.

### Currency Conversion {#currency-conversion}

Convert between currencies using `in`, `to` or `as` with exchange rates defined in YAML frontmatter:

```calcmark
---
exchange:
  USD_EUR: 0.92
  EUR_GBP: 0.86
---

price_usd = $100
price_eur = price_usd in EUR

salary = 50000 EUR
salary_gbp = salary in GBP
```

Exchange rates use the format `FROM_TO: rate` where 1 unit of FROM equals `rate` units of TO.

### One rate, both directions {#both-directions}

A single rate converts both ways. Here USD to GBP divides by the `GBP_USD` rate:

```calcmark
---
calcmark:
  exchange:
    GBP_USD: 1.25
---

hotel_usd = 32 GBP in USD
lunch_gbp = 32 USD to GBP
```

`hotel_usd` is $40.00 and `lunch_gbp` is £25.60.

Set both directions when they differ, for example to include what a bank charges. Each rate is then used exactly as written, and neither is worked out from the other:

```calcmark
---
calcmark:
  exchange:
    GBP_USD: 1.25
    USD_GBP: 0.79
---

100 GBP in USD
100 USD in GBP
```

The results are $125.00 and £79.00. CalcMark does not go through a third currency: with `GBP_USD` and `USD_EUR`, converting GBP to EUR still needs its own rate.

### Adding different currencies {#adding-currencies}

Say which currency you want at the end of the sum. Each amount is converted, then they are added:

```calcmark
---
calcmark:
  exchange:
    EUR_USD: 1.10
---

trip = $100 + €50 in USD
```

`trip` is $155.00. `to USD` and `as USD` give the same result. Without a currency at the end, `$100 + €50` is an error.

### Currency codes are written in capitals {#capitals}

`GBP` is pounds, but `gbp` is a unit you made up. When capitals would fix a line, the error shows the fixed line, and editors offer it as a one-click fix for every code or for one at a time:

```text
32 gbp in usd    -> error: Currency codes are written in capitals: did you mean "32 GBP in USD"?
32 gbp           -> hint, if the document has a GBP rate: did you mean "32 GBP"?
```

### Adding rates in the web editor {#web-editor-rates}

In the CalcMark web editor at [calcmark.app](https://calcmark.app), the frontmatter panel has a form for adding an exchange rate, with From, To, and Rate on separate rows. Once you pick both currencies, the editor looks up a suggested rate from [Frankfurter](https://frankfurter.dev), a free exchange-rate service, and fills it in with a note naming the source and the rate's date. Change it if you need a different rate. A rate you have already typed is never replaced, and if no suggestion is available you type the rate yourself.

The rate is saved in the frontmatter as a plain number, like any other `exchange:` entry, so your results do not change when market rates move.

---

**Related guide:** [Business Planning](/guides/business-planning/) — currency arithmetic, ratios, and financial modeling
