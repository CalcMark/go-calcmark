---
title: "Lexer token positions count characters, not bytes"
date: 2026-12-25
problem_type: ui-bugs
module: lsp
tags:
  - lsp
  - unicode
  - semantic-tokens
  - positions
---

## Symptom

In `café = €5 in USD`, `in` was colored two characters early. After `€100 in US`
the editor offered general suggestions instead of units (#264).

## Root cause

The lexer counts characters (runes). Two helpers in the language server took
those positions for byte offsets and "converted" them. On a line of plain
ASCII the two are the same, so every existing test passed.

## Solution

Use the positions as they are, and slice `[]rune(line)`, not the string. The
helpers are gone.

## Prevention

- Any test about a position on a line gets a second case with `é` or `€` before
  the position. Currency symbols make this ordinary input for CalcMark.
- State the unit in the comment of any field or function that holds a position.
- LSP columns are UTF-16 units by default. They match rune counts except for
  characters outside the Basic Multilingual Plane, such as emoji, which this
  server does not handle separately.

Test: `TestEncodeSemanticTokens_NonASCIIKeepsPositions`.
