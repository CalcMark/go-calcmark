---
title: "Test how work grows with the document, not how long it takes"
date: 2026-12-25
problem_type: performance
module: impl/document, cmd/calcmark/tui/editor
tags:
  - performance
  - quadratic
  - allocations
  - soak-test
---

## Problem

The evaluator copied every variable defined so far into the checker for each
block, so the work grew with the square of the document. Nobody noticed at 50
lines. At 8,000 lines an evaluation took 317 ms; it now takes 62 ms. A
benchmark in milliseconds would have missed it, since each run looks fast at
the size someone happened to choose.

## What works

Run the same operation at two sizes and compare allocations, which don't
depend on the machine:

```go
small, large := allocsToEvaluate(t, 100), allocsToEvaluate(t, 400)
if ratio := large / small; ratio > 4.5 { // 4x the document, about 4x the work
```

| Test | What it catches |
|---|---|
| `TestEvaluateWorkGrowsWithTheDocument` | quadratic evaluation |
| `TestCursorKeyCostBarelyGrowsWithTheDocument` | drawing lines that didn't change |
| `TestLongProseIsNotRenderedEveryFrame` | rendering the same text again |
| `TestUndoHistoryMemoryIsBounded` | history that never lets go |

The last one matters as much as speed: 400 whole-document edits of a 0.5 MB
document held 387 MB. A count of undo steps is not a limit on memory, so the
history is now capped in bytes.

## Checking a speed-up

Compare output before and after over all of `testdata/` and `site/content/`,
as JSON and HTML. A faster evaluator that changes one result is a regression.
