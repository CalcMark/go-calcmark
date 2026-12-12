---
title: "Currency & Exchange Rates"
weight: 2
---

CalcMark supports currency values and conversion between currencies using exchange rates defined in YAML frontmatter.

### Currency Conversion {#currency-conversion}

Convert between currencies using `in` with exchange rates defined in YAML frontmatter:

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

### Adding rates in the web editor {#web-editor-rates}

In the CalcMark web editor at [calcmark.app](https://calcmark.app), the frontmatter panel has a form for adding an exchange rate, with From, To, and Rate on separate rows. Once you pick both currencies, the editor looks up a suggested rate from [Frankfurter](https://frankfurter.dev), a free exchange-rate service, and fills it in with a note naming the source and the rate's date. Change it if you need a different rate. A rate you have already typed is never replaced, and if no suggestion is available you type the rate yourself.

The rate is saved in the frontmatter as a plain number, like any other `exchange:` entry, so your results do not change when market rates move.

---

**Related guide:** [Business Planning](/guides/business-planning/) — currency arithmetic, ratios, and financial modeling
