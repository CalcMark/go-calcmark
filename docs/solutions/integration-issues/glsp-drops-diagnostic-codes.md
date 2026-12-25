---
title: "Quick fixes never reached an editor because glsp drops diagnostic codes"
date: 2026-12-25
problem_type: integration-issues
module: lsp
tags:
  - lsp
  - glsp
  - quick-fix
  - code-actions
  - wire-format
---

## Symptom

"Did you mean" quick fixes passed their unit tests and never appeared in any
editor.

## Root cause

The server recognises its own diagnostics by `Code` when an editor sends them
back in a `textDocument/codeAction` request. glsp loses `Code` when it decodes
that request. The unit tests built the Go structs directly, so they never
went through JSON and still had the code.

## Solution

Repeat the code in the diagnostic's `Data`, which survives the round trip
(`quickFixData` in `lsp/code_actions.go`). `diagnosticCode` reads `Code` first
and falls back to `Data`.

## Prevention

- Test LSP features through JSON. `localAnswer` in `lsp/quick_fix_wire_test.go`
  opens a document with `lsp.NewLocal` and sends a request as an editor does.
- A new diagnostic with a fix needs its code in `quickFixCodes`, a range
  covering exactly the text to replace, and a message ending in
  `did you mean "X"?`.
- That wording is an interface. calcmark.app builds its fix button from the
  message text, so rewording it can remove the button there.
