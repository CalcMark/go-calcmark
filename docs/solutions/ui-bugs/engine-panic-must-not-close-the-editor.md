---
title: "An engine panic must not take unsaved text with it"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/tui/editor
tags:
  - tui
  - panic
  - half-typed-input
---

## Symptom

Typing `each = 10 kg / 0.5` with a short pause after the `0` closed the editor
with a Go stack trace.

## Root cause

The editor calculates half-typed lines, so it meets inputs nobody means to
write. `10 kg / 0` made the engine panic (`decimal division by 0`). The
language server, the WASM bridge and `cm mcp` already recovered from that. The
terminal editor, the one holding unsaved text, did not.

## Solution

Every calculation in the editor goes through `evaluate()` in `editing.go`,
which turns a panic into an error shown in the status bar.

## Prevention

- Any host that runs the engine recovers at its own boundary: one call, one
  document or one request.
- Recovering is a safety net. The input that panicked still needs its own
  engine fix (issue 278).
