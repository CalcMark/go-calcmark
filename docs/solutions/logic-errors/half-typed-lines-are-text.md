---
title: "A line that does not parse is text, and only the line being edited is held"
date: 2026-12-25
problem_type: logic-errors
module: spec/document
tags:
  - detector
  - classification
  - editing
  - lsp
---

## Problem

While someone types `time = number(distance`, the line doesn't parse. The
detector called it text, which split its block in two, so the lines around it
jumped at almost every key.

## The tempting fix, and why it is wrong

Making the detector lenient would keep the line in its block. It would also
turn unfinished or ordinary prose into failed calculations in `cm`, in HTML
output and on shared pages, where nobody is typing.

## Solution

The interpreter never treats a line that doesn't parse as a calculation.
Holding a line steady is the editor's concern, so it is opt-in and covers one
line:

- `Detector.WithEditingLine(line)` and `NewDocumentEditing(source, line)` keep
  an unfinished assignment on that line in its block.
- An editor sends `calcmark/activeLine` as the caret moves. The server
  evaluates again when the caret leaves a held line.
- `NewDocument` holds nothing.

Only a line that ends unfinished is held. `total = see below /` fails in the
middle and stays text.

## Prevention

When an editor needs different behaviour from the CLI, pass in what the editor
knows (here, the caret's line). Don't loosen the language for everyone.

Tests: `lsp/caret_hold_test.go`, `spec/document/detector_calc_typing_test.go`.
