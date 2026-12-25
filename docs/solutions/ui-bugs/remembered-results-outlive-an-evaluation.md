---
title: "Results remembered between frames must be forgotten after every evaluation"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/tui/editor
tags:
  - tui
  - cache
  - performance
  - scale
  - convert_to
---

## Context

The TUI remembers formatted results between frames (`memo.go`), because
formatting every line for every key press was most of its cost on long
documents.

## The trap

The memo's key is the value itself (`types.Type`). That looks safe, since a new
result should be a new value. But `scale` and `convert_to` change values in
place, so the same key can stand for a different number after an evaluation,
and the screen would show the old one.

## Rule

Any code path that evaluates the open document calls `m.memo.evaluated()`
afterwards. Today those are `fullReEvaluate` and `reEvaluate`. Opening another
document clears the memo instead.

## More generally

- Before using a pointer or interface value as a cache key, search for code
  that changes it in place.
- Prefer a key made of everything the output depends on, such as
  `calcLineKey`. That kind never needs clearing.
- The memo is shared between copies of `Model`. That is safe only because
  Bubble Tea runs `Update` and `View` on one goroutine, so don't use it from a
  `tea.Cmd`.
