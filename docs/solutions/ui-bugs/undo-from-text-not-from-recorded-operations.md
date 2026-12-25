---
title: "Undo that replays recorded edits drifts from the text"
date: 2026-12-25
problem_type: ui-bugs
module: cmd/calcmark/tui/editor
tags:
  - tui
  - undo
  - frontmatter
---

## Symptom

Undo after pasting several lines, or after Ctrl+K on the first line, mixed up
the text. Nothing failed: the document just came back wrong.

## Root cause

Each command recorded its own inverse (insert, delete line, replace) with line
and column numbers. An inverse is only right if the command described every
line it touched and nothing moved since. Commands that edit several lines, or
that change how the frontmatter splits from the body, got one of those wrong.

## Solution

The undo manager keeps the text as it last saw it. At a boundary it compares
that with the current text and stores the smallest change between the two
(`CommitText` and `changedText` in `undo.go`). Undo puts the old piece of text
back at its offset. What a command records now only says where the cursor was
and where the edit began; it no longer decides what undo restores.

## Prevention

- A new command records that it edited, with the cursor from before, and calls
  `m.undoBoundary()`. It doesn't need to describe its change exactly.
- Setting the text goes through `m.setContent()`, which also copes with
  frontmatter that lost its closing `---`.
- `TestAnyKeysThenUndoGivesTheDocumentBack` covers the new command once its key
  is in the list there.
