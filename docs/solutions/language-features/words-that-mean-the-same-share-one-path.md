---
title: "Words that mean the same thing must share one parse path"
date: 2026-12-25
problem_type: language-features
module: spec/parser
tags:
  - conversion
  - precedence
  - in
  - as
  - to
---

## Symptom

`in` and `as` both convert, but `1 km + 500 m in m` gave 1.5 km,
`$100 + €50 as USD` was an error, and `10 km/hour as m/s` failed while `in`
worked (#245).

## Root cause

Each word had been added at a different level of the grammar with its own list
of targets. `in` attached to the last term, so the sum ignored it. Every new
target had to be added twice and usually wasn't.

## Solution

`parseAdditive` handles all three words after the whole sum before them, and
they share `parseConversionTarget`. A sum of different currencies converts
each amount to the target and then adds.

## Prevention

- A synonym calls the existing parse function. It doesn't get its own.
- Run one table of examples through every word, as
  `impl/document/conversion_sum_test.go` does with
  `for _, word := range []string{"in", "to", "as"}`. A gap in one word then
  fails a test.
- A word that is also ordinary English needs a guard. `to` converts only when
  a known unit or currency follows, so `5 miles to go` stays text.
- Changing precedence changes results in existing documents. Compare the old
  and new engines over `testdata/` and `site/content/`, and list what changed
  in the changelog.
