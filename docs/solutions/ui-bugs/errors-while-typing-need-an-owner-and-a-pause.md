---
title: "Show an error once its line is finished, and name the line that caused it"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/tui/editor
tags:
  - tui
  - diagnostics
  - typing
  - ux
---

## Problem

An evaluator that runs on every key reports an error at each letter of
`total = price`, and one bad line makes every line below it that uses the name
report one too. All of it is true, and it buries the one thing to fix.

## What works

`line_errors.go` applies three rules:

1. **Hold the line being typed.** Its error appears after a pause, on Esc, or
   when the cursor leaves. An open call or a visible completion list also
   holds it, and lines that only wait for a held line are held with it.
2. **Blocked lines name their cause.** They say `needs food`, and "Fix line 6
   first" in the panel, not "undefined variable".
3. **Count only root causes.** The status bar's number is how many things there
   are to fix, and F8 visits those.

## Where it belongs

In the editor. The engine's diagnostics don't change, so `cm eval` and CI
report everything at once. The engine's part is to say which failed name a
line depends on. calcmark.app applies the first rule in its own code
(undefined names wait until the caret leaves the line).

Tests: `error_hints_test.go`; `scripts/tui-checks/errors.tape` records it.
