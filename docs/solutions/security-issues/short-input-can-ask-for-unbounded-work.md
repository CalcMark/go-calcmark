---
title: "A few characters of source can ask for unbounded work"
date: 2026-12-25
problem_type: security-issues
module: impl/interpreter
tags:
  - limits
  - denial-of-service
  - powers
  - cancellation
---

## Problem

CalcMark runs on servers and inside editors, on text from anyone. Some short
lines ask for a result of any size: `2 ^ 10000000`, `compound` over a huge
number of periods, or a number literal thousands of digits long. A limit on
document size doesn't help, because the input is tiny (#257).

## Solution

| Input | Limit | Where |
|---|---|---|
| `^` exponent | -1000 to 1000 | `boundedExponent` |
| Size of a power | 10,000 digits before the decimal point | `boundedPow` |
| `compound` periods | not negative, and capped | `validatePeriods`, `requireNonNegativePeriods` |
| Number literal | 100 characters, an error on its own line | `spec/lexer/limits.go` |
| Total time | the caller's context | `EvaluateContext`, `EvalContext` |

`boundedPow` estimates the size of the result from logarithms before it
computes anything. Checking afterwards is too late.

## Prevention

- For a new function or operator, ask how large the result or the loop can get
  for a 20-character line, and bound it before doing the work.
- Check negative input too. A negative period count used to pass the upper
  limit because only `n > max` was tested.
- Return an error that states the limit. Clamping silently gives a wrong answer.
- A host that evaluates other people's text uses the `Context` variants with a
  deadline.

Tests: `limits_test.go` at the root.
