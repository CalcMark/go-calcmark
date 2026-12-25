---
title: "A checker error without a range takes away every result in its block"
date: 2026-12-25
problem_type: logic-errors
module: spec/semantic
tags:
  - diagnostics
  - ranges
  - evaluator
  - units
---

## Symptom

`s = 10 kg + 5 meters` removed the results of every line in its calculation
block, and nothing said which line was wrong (#272).

## Root cause

The evaluator skips the statements the checker rejected, and it finds them by
the diagnostic's range. An error without a range could be about any statement,
so `semanticErrors.unattributable` makes it skip them all. That fallback is
right. The bug was the unit check in `spec/semantic/units.go`, which received
only the two operands and built its diagnostic without a range.

## Solution

Pass the whole `*ast.BinaryOp` to the check and set `Range: b.Range`. Lines
that don't use the failed name keep their results, and lines that do name it.

## Prevention

- Every error-severity diagnostic in `spec/semantic` sets `Range`. If the
  helper doing the check has no node to take one from, change its parameters.
- Test a new diagnostic in a block with an unrelated good line, and assert that
  the good line still has its result. A one-line test can't show this bug.
- Name what is wrong in the message (`can't add kg and meters`), because a
  reader may see it away from the line.

Tests: `TestUnitCompatibility_SaysWhatAndWhere` and
`testdata/eval/errors/features/unit_mismatch_one_line.cm`.

Related: [nl-function-missing-ast-range](nl-function-missing-ast-range.md), the
same gap in AST nodes.
