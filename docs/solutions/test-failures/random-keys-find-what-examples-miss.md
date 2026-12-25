---
title: "Random keys and one property find the editor bugs that examples miss"
date: 2026-12-25
problem_type: test-failures
module: cmd/calcmark/tui/editor
tags:
  - testing
  - tui
  - fuzzing
  - undo
---

## Symptom

The editor had hundreds of passing tests. A test that pressed 60 random keys,
then undid them all, found three crashes, two undo bugs and a cursor left past
the end of its line.

## Root cause

Example tests cover the sequences somebody thought of. These bugs needed two or
three ordinary actions in an order nobody had: a selection that starts in the
frontmatter, a delete on the first line, a pause after `/ 0`.

## Solution

`random_keys_test.go` holds the editor to properties that are true for any
input: it never crashes, the cursor is always on a character that exists,
undoing everything gives the first text back, and redoing everything gives the
edited text back. Each seed is its own subtest, so a failure repeats with
`go test -run 'AnyKeys/^45$'`.

## Prevention

- Add each new key, click or paste to the list in that test.
- When a seed fails, write the short example it boils down to as its own named
  test, then fix that.
- Run several hundred seeds while changing the editor, and keep the committed
  number small enough for the suite (60 runs take about three seconds).
- Compare the new test with the old code too. If it passes there, it doesn't
  test what you think.
