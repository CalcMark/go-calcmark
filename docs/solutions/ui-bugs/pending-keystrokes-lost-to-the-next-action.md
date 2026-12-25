---
title: "Keystrokes still in the edit buffer are lost when another action runs first"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/tui/editor
tags:
  - tui
  - debounce
  - editbuf
  - catwalk
  - flaky-test
---

## Symptom

A TUI test failed now and then in CI: `TestEditorCatwalkShiftSelection`. The
same cause lost text in use: deleting a selection made right after typing, or
saving within 100 ms of a key, dropped the last characters.

## Root cause

Typing goes to `editBuf` and reaches the document after a 100 ms debounce. Any
action that reads the document in between works on the old line. The test was
flaky because the runner's speed decided which side of 100 ms it fell on.

## Solution

Anything that reads the document, such as a save, first calls `flushTyping()`.
Starting a selection while editing calls `transitionToProcessing()`. Both
commit the buffer.

## Prevention

- Before adding a key or command that touches document lines, ask what happens
  if it arrives 10 ms after a letter. Commit first.
- Write that test: type, then act, with no wait in between. See
  `select_before_debounce_test.go`.
- Don't fix a timing flake by waiting longer or running it again. This one had
  been put down to a slow runner, and it was reporting lost text.
- Check a changed golden file by reading it. Two of them had recorded the
  corruption as expected output.
