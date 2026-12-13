---
title: "Bare global name reports a plain 'undefined variable' with no hint"
date: 2026-12-12
problem_type: ui-bugs
module: spec/semantic
tags:
  - frontmatter
  - globals
  - diagnostics
---

## Symptom

A user added `goal: $432` under `globals:` (via the calcmark.app globals panel) and
typed `b = goal`. The error was `undefined variable "goal"`, which read as if
`goal` were a reserved word.

## Root cause

`goal` is not a keyword. Frontmatter globals live in the `@globals` namespace and
are only reachable as `@globals.goal`; a bare identifier is looked up in the
ordinary variable environment, where the global is not bound. The semantic
checker (`spec/semantic/checker.go`, `checkIdentifier`) did not consult the
frontmatter before reporting, so the message gave no clue about the prefix.

## Reproduce

```text
---
globals:
  goal: $432
---
b = goal
```

Before the fix: `undefined variable "goal"`.
After: `undefined variable "goal" — did you mean "@globals.goal"?`, with the
diagnostic's detail explaining the `@globals.` prefix. The LSP quick fix
(`lsp/code_actions.go`) picks the suggestion up and offers "Replace with
'@globals.goal'" with no extra code.

Tests: `TestBareGlobalNameErrorNamesDirective` (public `Eval` API, exact
report), `TestCheckIdentifier_BareGlobalNameSuggestsDirective`,
`TestCheckIdentifier_LocalShadowsGlobalNoHint`,
`TestCheckIdentifier_UnrelatedNameNoGlobalHint`, and the `extractSuggestions`
case in `lsp/code_actions_test.go`.

## Notes

- A document variable with the same name as a global shadows nothing and gets no hint; `goal = 1` then `b = goal` is valid.
- Any editor that lists globals should show them as `@globals.<name>` so users copy the right form.
